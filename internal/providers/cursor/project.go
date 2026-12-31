// Package cursor implements the local, explicitly authorized Cursor adapter.
package cursor

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/EnzoCaetano015/Archbase/internal/diagnostics"
	"github.com/EnzoCaetano015/Archbase/internal/registry"
	"github.com/EnzoCaetano015/Archbase/internal/rules"
	"github.com/EnzoCaetano015/Archbase/internal/workspace"
)

type Project struct {
	root     string
	patterns *registry.Resolver
	rules    *rules.Resolver
	version  string
	plugin   bool
	reviews  reviews
	mu       sync.RWMutex
	latest   *diagnostics.Verification
}

func New(ctx context.Context, root, version string) (*Project, error) {
	project, err := newProject(version)
	if err != nil {
		return nil, err
	}
	return project.bind(ctx, root)
}

func (p *Project) bind(ctx context.Context, root string) (*Project, error) {
	if root == "" || strings.HasPrefix(root, "\\\\") || strings.HasPrefix(root, "//") {
		return nil, errors.New("select a single local workspace root")
	}
	for _, part := range strings.Split(filepath.ToSlash(root), "/") {
		if part == ".." {
			return nil, diagnostics.ErrBoundary
		}
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	reader, err := diagnostics.OpenRoot(ctx, root, diagnostics.DefaultLimits)
	if err != nil {
		return nil, err
	}
	reader.Close()
	return &Project{root: root, patterns: p.patterns, rules: p.rules, version: p.version, plugin: p.plugin}, nil
}

func newProject(version string) (*Project, error) {
	catalog, err := registry.NewEmbeddedSource()
	if err != nil {
		return nil, err
	}
	patterns, err := registry.NewResolver(catalog)
	if err != nil {
		return nil, err
	}
	ruleCatalog, err := rules.NewEmbeddedSource()
	if err != nil {
		return nil, err
	}
	resolver, err := rules.NewResolver(patterns, ruleCatalog)
	if err != nil {
		return nil, err
	}
	return &Project{patterns: patterns, rules: resolver, version: version}, nil
}

func (p *Project) workspace(root string) (*workspace.Service, error) {
	service, err := workspace.NewService(workspace.OSFileSystem{}, p.patterns)
	if err != nil {
		return nil, err
	}
	return service.WithProjectRoot(root), nil
}

type operation struct {
	Action  string `json:"action" jsonschema:"setup, install_pattern, create_pattern, edit_pattern, remove_pattern, set_scope, remove_scope, install_rule, create_rule, edit_rule, remove_rule, correct, migrate, install_guard, remove_guard"`
	Scope   string `json:"scope,omitempty" jsonschema:"project-relative directory, or . for the root"`
	Pattern string `json:"pattern,omitempty" jsonschema:"catalog pattern ID or active local pattern ID"`
	Name    string `json:"name,omitempty" jsonschema:"new local pattern name"`
	Rule    string `json:"rule,omitempty" jsonschema:"catalog or installed rule ID"`
	YAML    string `json:"yaml,omitempty" jsonschema:"complete canonical rule YAML for create_rule or edit_rule"`
	File    string `json:"file,omitempty" jsonschema:"source file relative to project or pattern source for edit_pattern"`
	Before  string `json:"before,omitempty" jsonschema:"exact unique text to replace in a source file"`
	After   string `json:"after,omitempty" jsonschema:"replacement text or complete typed Markdown for edit_pattern"`
}

type change struct {
	Path   string `json:"path"`
	Action string `json:"action"`
	Diff   string `json:"diff"`
}

type plan struct {
	files   []rules.ReviewedFile
	changes []change
	digest  string
}

type snapshot map[string][]byte

// macOS exposes its temporary directory through /var, a link to /private/var.
// Resolve only the system scratch parent before creating a private directory.
// Project paths still go through the strict no-link component walk.
func scratchDir(pattern string) (string, error) {
	parent, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return "", err
	}
	return os.MkdirTemp(parent, pattern)
}

// Copy only managed inputs into a private scratch workspace. Never copy the
// project tree, credentials, dependencies, Git data or verification history.
func capture(ctx context.Context, root string) (snapshot, error) {
	reader, err := diagnostics.OpenRoot(ctx, root, diagnostics.DefaultLimits)
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	files := snapshot{}
	var walk func(string) error
	walk = func(dir string) error {
		entries, err := reader.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return err
			}
			name := path.Join(dir, entry.Name())
			managed := name == ".archbase" || strings.HasPrefix(name, ".archbase/")
			if managed {
				if !managedPath(name) {
					continue
				}
			} else if !diagnostics.ProjectPath(name) {
				continue
			}
			if entry.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
				if managed || rules.ManagedCandidate(name) {
					return diagnostics.ErrBoundary
				}
				continue
			}
			if entry.IsDir() {
				if !managed {
					if _, e := reader.Lstat(path.Join(name, ".git")); e == nil {
						continue
					} else if !errors.Is(e, fs.ErrNotExist) {
						return e
					}
				}
				if err := walk(name); err != nil {
					return err
				}
				continue
			}
			if !managed && !rules.ManagedCandidate(name) {
				continue
			}
			if managed && name != indexFile && !strings.HasSuffix(name, ".md") && !strings.HasSuffix(name, "/manifest.yaml") {
				continue
			}
			data, err := reader.ReadFile(name)
			if err != nil {
				return err
			}
			files[name] = data
		}
		return nil
	}
	if err = walk("."); err != nil {
		return nil, err
	}
	if err = reader.Verify(); err != nil {
		return nil, err
	}
	return files, nil
}

func managedPath(name string) bool {
	switch name {
	case ".archbase", indexFile, ".archbase/rules", ".archbase/patterns":
		return true
	}
	return strings.HasPrefix(name, ".archbase/rules/") || strings.HasPrefix(name, ".archbase/patterns/")
}

func (files snapshot) stage(root string) error {
	for name, data := range files {
		target := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0600); err != nil {
			return err
		}
	}
	return nil
}

func (p *Project) prepare(ctx context.Context, op operation) (plan, error) {
	if len(op.YAML)+len(op.Before)+len(op.After) > 128<<10 {
		return plan{}, errors.New("split the request into smaller changes")
	}
	if op.Action == "install_guard" || op.Action == "remove_guard" {
		return p.guardPlan(ctx, op.Action)
	}
	if op.Scope != "" && op.Scope != "." && !diagnostics.ProjectPath(op.Scope) {
		return plan{}, diagnostics.ErrBoundary
	}
	if op.Scope != "" {
		reader, err := diagnostics.OpenRoot(ctx, p.root, diagnostics.DefaultLimits)
		if err != nil {
			return plan{}, err
		}
		info, err := reader.Lstat(op.Scope)
		reader.Close()
		if err == nil && !info.IsDir() {
			return plan{}, diagnostics.ErrBoundary
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return plan{}, err
		}
	}
	if op.File != "" && !diagnostics.ProjectPath(op.File) {
		return plan{}, diagnostics.ErrBoundary
	}
	if op.Action == "correct" || op.Action == "migrate" {
		return p.sourcePlan(ctx, op)
	}
	before, err := capture(ctx, p.root)
	if err != nil {
		return plan{}, err
	}
	dir, err := scratchDir("archbase-cursor-*")
	if err != nil {
		return plan{}, err
	}
	defer os.RemoveAll(dir)
	if err = before.stage(dir); err != nil {
		return plan{}, err
	}
	if err = p.manage(ctx, dir, op); err != nil {
		return plan{}, err
	}
	if _, err = os.Stat(filepath.Join(dir, indexFile)); err == nil {
		ws, e := p.workspace(dir)
		if e != nil {
			return plan{}, e
		}
		if _, e = ws.List(ctx, dir); e != nil {
			return plan{}, e
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return plan{}, err
	}
	after, err := capture(ctx, dir)
	if err != nil {
		return plan{}, err
	}
	result, err := compare(before, after)
	if err != nil {
		return plan{}, err
	}
	reader, err := diagnostics.OpenRoot(ctx, p.root, diagnostics.DefaultLimits)
	if err != nil {
		return plan{}, err
	}
	defer reader.Close()
	for _, file := range result.files {
		if file.Existed {
			continue
		}
		if _, err = reader.Lstat(file.Path); err == nil {
			return plan{}, fmt.Errorf("file already exists: %s", file.Path)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return plan{}, err
		}
	}
	return result, reader.Verify()
}

func compare(before, after snapshot) (plan, error) {
	names := make([]string, 0, len(before)+len(after))
	for name := range before {
		names = append(names, name)
	}
	for name := range after {
		if _, ok := before[name]; !ok {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	result := plan{}
	hash := sha256.New()
	size := 0
	for _, name := range names {
		old, exists := before[name]
		next, present := after[name]
		fmt.Fprintf(hash, "%q %t %x %t %x\n", name, exists, sha256.Sum256(old), present, sha256.Sum256(next))
		if exists == present && string(old) == string(next) {
			continue
		}
		if !utf8.Valid(old) || !utf8.Valid(next) || strings.ContainsRune(string(old)+string(next), 0) {
			return plan{}, errors.New("only text files can be reviewed")
		}
		action := "edit"
		if !exists {
			action = "create"
		} else if !present {
			action = "remove"
		}
		diff := textDiff(string(old), string(next))
		size += len(diff) + len(name)
		if size > 128<<10 || len(result.files) >= 100 {
			return plan{}, errors.New("split the change into smaller reviewable steps")
		}
		result.files = append(result.files, rules.ReviewedFile{Path: name, Before: old, After: next, Existed: exists, Remove: !present})
		result.changes = append(result.changes, change{name, action, diff})
	}
	if len(result.files) == 0 {
		return plan{}, errors.New("no changes to apply")
	}
	result.digest = fmt.Sprintf("%x", hash.Sum(nil))
	return result, nil
}

// Show every removed and added line, with the location of the changed range.
func textDiff(old, next string) string {
	a, b := strings.SplitAfter(old, "\n"), strings.SplitAfter(next, "\n")
	start := 0
	for start < len(a) && start < len(b) && a[start] == b[start] {
		start++
	}
	endA, endB := len(a), len(b)
	for endA > start && endB > start && a[endA-1] == b[endB-1] {
		endA--
		endB--
	}
	var out strings.Builder
	fmt.Fprintf(&out, "@@ -%d,%d +%d,%d @@\n", start+1, endA-start, start+1, endB-start)
	for _, lines := range []struct {
		prefix string
		text   []string
	}{{"-", a[start:endA]}, {"+", b[start:endB]}} {
		for _, line := range lines.text {
			if line == "" {
				continue
			}
			out.WriteString(lines.prefix)
			out.WriteString(line)
			if !strings.HasSuffix(line, "\n") {
				out.WriteString("\n\\ No newline at end of file\n")
			}
		}
	}
	return out.String()
}
