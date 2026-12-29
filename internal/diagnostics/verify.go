package diagnostics

import (
	"bytes"
	"context"
	"errors"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/EnzoCaetano015/Archbase/internal/workspace"
	"github.com/bmatcuk/doublestar/v4"
)

func Verify(ctx context.Context, root, version string, options VerifyOptions) (result Verification) {
	result = newVerification(version)
	defer result.finish()
	if root == "" {
		root = "."
	}
	if options.Open == nil {
		options.Open = OpenRoot
	}
	if options.Limits.Files <= 0 {
		options.Limits = DefaultLimits
	}
	files := slices.Clone(options.Files)
	if options.File != "" {
		files = append(files, options.File)
	}
	slices.Sort(files)
	files = slices.Compact(files)
	for _, name := range files {
		if !safeName(name) || name == "." {
			result.fail("invalid-file", ".", "Select a project-relative file without traversal")
			return
		}
	}
	if options.Target != "" {
		if strings.HasPrefix(options.Target, "//") || strings.HasPrefix(options.Target, "\\\\") {
			result.fail("invalid-target", ".", "Select a local architecture root")
			return
		}
		for _, component := range strings.FieldsFunc(options.Target, func(r rune) bool { return r == '/' || r == '\\' }) {
			if component == ".." {
				result.fail("invalid-target", ".", "Select a local architecture root without traversal")
				return
			}
		}
	}
	options.Include = slices.Clone(options.Include)
	options.Ignore = slices.Clone(options.Ignore)
	for _, patterns := range [][]string{options.Include, options.Ignore} {
		for _, glob := range patterns {
			if !safeName(glob) || !doublestar.ValidatePattern(glob) {
				result.fail("invalid-filter", ".", "Use normalized project-relative glob filters")
				return
			}
		}
		slices.Sort(patterns)
	}
	reader, err := options.Open(ctx, root, options.Limits)
	if err != nil {
		result.fail(reason(err), ".", "Could not safely open the project root")
		return
	}
	defer reader.Close()
	target := reader
	if options.Target != "" {
		target, err = options.Open(ctx, options.Target, options.Limits)
		if err != nil {
			result.fail(reason(err), ".", "Could not safely open the target architecture")
			return
		}
		defer target.Close()
	}
	config := result.loadArchitecture(ctx, target, options)
	if result.State == "error" || len(result.Unassessed) > 0 {
		return
	}
	scan := scanner{ctx: ctx, reader: reader, config: config, options: options, result: &result}
	if len(files) > 0 {
		for _, name := range files {
			info, e := reader.Lstat(name)
			if e != nil || !info.Mode().IsRegular() {
				if e == nil {
					e = ErrBoundary
				}
				result.fail(reason(e), name, "Select a regular project file")
				return
			}
		}
		for _, name := range files {
			scan.file(name)
		}
	} else {
		scan.walk(".")
	}
	if options.Target != "" {
		if err = target.Verify(); err != nil {
			result.skip(".", "target-snapshot", reason(err))
		}
	}
	if err = reader.Verify(); err != nil {
		result.skip(".", "snapshot", reason(err))
	}
	return
}

type scanner struct {
	ctx     context.Context
	reader  Reader
	config  architecture
	options VerifyOptions
	result  *Verification
}

// ProjectPath restricts agent-supplied source paths to the auditor's boundary.
func ProjectPath(name string) bool {
	return safeName(name) && name != "." && !ignoredPath(name)
}

func ignoredPath(name string) bool {
	if excluded(name) {
		return true
	}
	for _, part := range strings.Split(strings.ToLower(name), "/") {
		switch part {
		case ".archbase", ".archbase.lock", ".git", ".hg", ".svn", "node_modules", "vendor", ".venv", "__pycache__", ".next", "dist", "build", "coverage", "bin", "obj":
			return true
		}
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".exe", ".dll", ".so", ".dylib", ".a", ".o", ".class", ".jar", ".zip", ".gz", ".tar", ".7z", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico", ".pdf", ".woff", ".woff2", ".wasm", ".pyc", ".db", ".sqlite", ".mp3", ".mp4":
		return true
	}
	return false
}

func matches(patterns []string, name string) bool {
	for _, glob := range patterns {
		if doublestar.MatchUnvalidated(glob, name) {
			return true
		}
	}
	return false
}

func (s *scanner) walk(dir string) {
	entries, err := s.reader.ReadDir(dir)
	if err != nil {
		s.result.skip(dir, "enumeration", reason(err))
		return
	}
	for _, entry := range entries {
		if err := s.ctx.Err(); err != nil {
			s.result.skip(dir, "enumeration", reason(err))
			return
		}
		name := path.Join(dir, entry.Name())
		if !safeName(entry.Name()) || !safeName(name) {
			s.result.skip(dir, "enumeration", "invalid-name")
			continue
		}
		if ignoredPath(name) || matches(s.options.Ignore, name) || (!entry.IsDir() && len(s.options.Include) > 0 && !matches(s.options.Include, name)) {
			if !entry.IsDir() {
				s.result.Files = append(s.result.Files, FileResult{name, "ignored"})
			}
			continue
		}
		if entry.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			s.result.skip(name, "enumeration", "unsafe-path-or-link")
			s.result.Files = append(s.result.Files, FileResult{name, "unevaluated"})
			continue
		}
		if entry.IsDir() {
			s.walk(name)
			continue
		}
		if !entry.Type().IsRegular() {
			s.result.skip(name, "enumeration", "non-regular-file")
			s.result.Files = append(s.result.Files, FileResult{name, "unevaluated"})
			continue
		}
		s.file(name)
	}
}

func (s *scanner) file(name string) {
	state := "ignored"
	if !ignoredPath(name) && !matches(s.options.Ignore, name) && (len(s.options.Include) == 0 || matches(s.options.Include, name)) {
		state = s.evaluate(name)
	}
	s.result.Files = append(s.result.Files, FileResult{name, state})
}

func (s *scanner) evaluate(name string) string {
	scope := workspace.NearestScope(s.config.index, name)
	if scope == nil {
		return "no-checks"
	}
	before, skipped := len(s.result.Findings), len(s.result.Unassessed)
	var data []byte
	var hash string
	var imports []goImport
	var importErr error
	parsed := false
	for _, rule := range s.config.rules {
		applicable := false
		for _, binding := range rule.Scopes {
			if s.config.applies(scope, binding, name) {
				applicable = true
				break
			}
		}
		if !applicable {
			continue
		}
		for _, check := range rule.Checks {
			if err := s.ctx.Err(); err != nil {
				s.result.skip(name, "evaluation", reason(err))
				return "unevaluated"
			}
			if !doublestar.MatchUnvalidated(check.Files, name) {
				continue
			}
			if hash == "" {
				var err error
				data, err = s.reader.ReadFile(name)
				if err != nil {
					s.result.skip(name, "read", reason(err))
					return "unevaluated"
				}
				if bytes.IndexByte(data, 0) >= 0 {
					return "ignored"
				}
				if !utf8.Valid(data) {
					s.result.skip(name, "read", "unsupported-encoding")
					return "unevaluated"
				}
				hash = digest(data)
			}
			if check.Kind == "go-import" && !parsed {
				imports, importErr = readImports(name, data)
				parsed = true
			}
			evidence := Evidence{Path: name, SHA256: hash, Expected: check.Value}
			switch check.Kind {
			case "name", "path":
				actual := name
				if check.Kind == "name" {
					actual = path.Base(name)
				}
				if !doublestar.MatchUnvalidated(check.Value, actual) {
					evidence.Actual = actual
					s.result.violation(rule.ID, check, evidence)
				}
			case "required-file":
				if ignoredPath(check.Value) || matches(s.options.Ignore, check.Value) {
					s.unassessed(rule.ID, check.ID, name, "required-path-excluded")
					continue
				}
				info, e := s.reader.Lstat(check.Value)
				if errors.Is(e, fs.ErrNotExist) || (e == nil && !info.Mode().IsRegular()) {
					evidence.Actual = "missing-regular-file"
					s.result.violation(rule.ID, check, evidence)
				} else if e != nil {
					s.unassessed(rule.ID, check.ID, name, reason(e))
				}
			case "go-import":
				if importErr != nil {
					s.unassessed(rule.ID, check.ID, name, importErr.Error())
					continue
				}
				for _, imp := range imports {
					if imp.path == check.Value || strings.HasPrefix(imp.path, check.Value+"/") {
						evidence.Line = imp.line
						evidence.Actual = imp.path
						s.result.violation(rule.ID, check, evidence)
					}
				}
			}
		}
	}
	if len(s.result.Unassessed) > skipped {
		return "unevaluated"
	}
	if len(s.result.Findings) > before {
		return "nonconforming"
	}
	if hash != "" {
		return "conforming"
	}
	return "no-checks"
}

func (s *scanner) unassessed(rule, check, name, why string) {
	s.result.Unassessed = append(s.result.Unassessed, Unassessed{rule, check, name, why})
}

type goImport struct {
	path string
	line int
}

func readImports(name string, data []byte) ([]goImport, error) {
	if path.Ext(name) != ".go" {
		return nil, errors.New("unsupported-language")
	}
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, name, data, parser.SkipObjectResolution)
	if err != nil {
		return nil, errors.New("invalid-go-syntax")
	}
	imports := make([]goImport, 0, len(file.Imports))
	for _, spec := range file.Imports {
		value, err := strconv.Unquote(spec.Path.Value)
		if err != nil || !safeName(value) || value == "." || strings.ContainsAny(value, " \t") {
			return nil, errors.New("unresolved-go-import")
		}
		imports = append(imports, goImport{value, set.PositionFor(spec.Path.Pos(), false).Line})
	}
	return imports, nil
}
