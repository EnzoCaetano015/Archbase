package cursor

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
	"github.com/EnzoCaetano015/Archbase/internal/diagnostics"
	"github.com/EnzoCaetano015/Archbase/internal/rules"
)

const indexFile = ".archbase/scopes.yaml"

func (p *Project) manage(ctx context.Context, root string, op operation) error {
	service, err := p.workspace(root)
	if err != nil {
		return err
	}
	if op.Scope == "" {
		op.Scope = "."
	}
	target := filepath.Join(root, filepath.FromSlash(op.Scope))
	exporter, err := rules.NewExporter(rules.OSExportFileSystem{})
	if err != nil {
		return err
	}
	switch op.Action {
	case "setup", "install_pattern", "create_pattern", "edit_pattern":
		if op.Action == "setup" && op.Rule == "" {
			return errors.New("choose a catalog rule for setup")
		}
		if op.Action == "edit_pattern" {
			existing, err := service.Resolve(ctx, target)
			if err != nil {
				return err
			}
			if existing.Scope.Pattern.ID != op.Pattern {
				return errors.New("active pattern differs from the requested ID")
			}
			_, err = service.Customize(ctx, target, op.Name, op.File, []byte(op.After))
			return err
		}
		if op.Action == "create_pattern" || op.Name != "" {
			_, err = service.Create(ctx, op.Name, target, op.Pattern)
		} else {
			_, err = service.Add(ctx, op.Pattern, target)
		}
		if err != nil || op.Action != "setup" {
			return err
		}
		rule, err := p.rules.Resolve(ctx, op.Rule)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(rule.Rule.Definition.Scopes, func(b contracts.RuleScope) bool { return b.Pattern == op.Pattern }) {
			return errors.New("rule does not reference the selected pattern")
		}
		_, err = exporter.ExportContext(ctx, rule.Rule, rules.FormatCursor, rules.ExportOptions{Destination: root})
		return err
	case "install_rule", "edit_rule", "create_rule":
		var rule rules.Rule
		if op.Action == "install_rule" {
			resolved, e := p.rules.Resolve(ctx, op.Rule)
			if e != nil {
				return e
			}
			rule = resolved.Rule
		} else {
			definition, e := contracts.LoadRuleFS(fstest.MapFS{"rule.yaml": {Data: []byte(op.YAML)}}, "rule.yaml")
			if e != nil {
				return e
			}
			if definition.ID != op.Rule {
				return errors.New("rule ID must match the YAML")
			}
			rule = rules.Rule{Definition: definition, Source: "local"}
			if op.Action == "edit_rule" {
				installed, e := installedRules(ctx, root)
				if e != nil {
					return e
				}
				if !slices.ContainsFunc(installed, func(r rules.Rule) bool { return r.Definition.ID == op.Rule }) {
					return errors.New("select an installed rule to edit")
				}
			}
		}
		_, err = exporter.ExportContext(ctx, rule, rules.FormatCursor, rules.ExportOptions{Destination: root, Overwrite: op.Action == "edit_rule"})
		return err
	case "remove_rule":
		_, err = exporter.RemoveContext(ctx, op.Rule, rules.RemoveOptions{Destination: root})
		return err
	case "set_scope", "remove_scope", "remove_pattern":
		return p.changeScope(ctx, root, op)
	default:
		return errors.New("unsupported operation")
	}
}

func (p *Project) changeScope(ctx context.Context, root string, op operation) error {
	index, err := contracts.LoadWorkspaceFS(os.DirFS(root), indexFile)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(index.Scopes, func(s contracts.Scope) bool { return s.Scope.Path == op.Scope })
	if op.Action == "set_scope" {
		source := slices.IndexFunc(index.Scopes, func(s contracts.Scope) bool { return s.Pattern.ID == op.Pattern && s.Pattern.Source == "local" })
		if source < 0 {
			return errors.New("select an installed local pattern")
		}
		for _, scope := range index.Scopes {
			if scope.Pattern.ID == op.Pattern && scope.Pattern.Root != index.Scopes[source].Pattern.Root {
				return errors.New("ambiguous local pattern ID; select a unique pattern")
			}
		}
		next := index.Scopes[source]
		next.Scope.Path = op.Scope
		next.Metadata = nil
		if at < 0 {
			index.Scopes = append(index.Scopes, next)
		} else {
			next.Metadata = index.Scopes[at].Metadata
			index.Scopes[at] = next
		}
		slices.SortFunc(index.Scopes, func(a, b contracts.Scope) int { return strings.Compare(a.Scope.Path, b.Scope.Path) })
	} else {
		if at < 0 {
			return errors.New("scope does not exist")
		}
		scope := index.Scopes[at]
		index.Scopes = slices.Delete(index.Scopes, at, at+1)
		if op.Action == "remove_pattern" {
			if scope.Pattern.Source != "local" || op.Pattern != scope.Pattern.ID || !strings.HasPrefix(scope.Pattern.Root, "patterns/") {
				return errors.New("select the exact active local pattern")
			}
			if slices.ContainsFunc(index.Scopes, func(s contracts.Scope) bool { return s.Pattern.Root == scope.Pattern.Root }) {
				return errors.New("pattern still used by another scope")
			}
			installed, err := installedRules(ctx, root)
			if err != nil {
				return err
			}
			for _, rule := range installed {
				if slices.ContainsFunc(rule.Definition.Scopes, func(b contracts.RuleScope) bool { return b.Pattern == op.Pattern }) {
					return errors.New("pattern still referenced by an installed rule")
				}
			}
			service, err := p.workspace(root)
			if err != nil {
				return err
			}
			current, err := service.Resolve(ctx, filepath.Join(root, filepath.FromSlash(op.Scope)))
			if err != nil {
				return err
			}
			for _, file := range current.Pattern.Bundle.Files {
				if file.Present {
					if err = os.Remove(filepath.Join(current.PatternRoot, filepath.FromSlash(file.Spec.Source))); err != nil {
						return err
					}
				}
			}
			if err = os.Remove(filepath.Join(current.PatternRoot, "manifest.yaml")); err != nil {
				return err
			}
		}
	}
	content, err := contracts.EncodeWorkspace(index)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, indexFile), content, 0600)
}

func installedRules(ctx context.Context, root string) ([]rules.Rule, error) {
	reader, err := diagnostics.OpenRoot(ctx, root, diagnostics.DefaultLimits)
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	const dir = ".archbase/rules"
	entries, err := reader.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []rules.Rule{}, nil
	}
	if err != nil {
		return nil, err
	}
	result := []rules.Rule{}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		name := path.Join(dir, entry.Name())
		content, e := reader.ReadFile(name)
		if e != nil {
			return nil, e
		}
		_, owned, e := rules.InspectDocument(name, content)
		if e != nil {
			return nil, e
		}
		if !owned {
			continue
		}
		rule, e := rules.InstalledRule(name, content)
		if e != nil {
			return nil, e
		}
		result = append(result, rule)
	}
	return result, reader.Verify()
}

func (p *Project) sourcePlan(ctx context.Context, op operation) (plan, error) {
	if !diagnostics.ProjectPath(op.File) || rules.ManagedCandidate(op.File) || op.Before == "" || strings.HasPrefix(op.File, ".cursor/") || strings.HasPrefix(op.File, ".github/") || path.Base(op.File) == "pre-push" {
		return plan{}, errors.New("select an existing source file and exact text")
	}
	reader, err := diagnostics.OpenRoot(ctx, p.root, diagnostics.DefaultLimits)
	if err != nil {
		return plan{}, err
	}
	defer reader.Close()
	old, err := reader.ReadFile(op.File)
	if err != nil {
		return plan{}, err
	}
	if strings.Count(string(old), op.Before) != 1 {
		return plan{}, errors.New("the selected text must occur exactly once")
	}
	newText := strings.Replace(string(old), op.Before, op.After, 1)
	if len(newText) > int(diagnostics.DefaultLimits.FileBytes) {
		return plan{}, diagnostics.ErrBudget
	}
	if err = reader.Verify(); err != nil {
		return plan{}, err
	}
	config, err := capture(ctx, p.root)
	if err != nil {
		return plan{}, err
	}
	config[op.File] = old
	next := maps.Clone(config)
	next[op.File] = []byte(newText)
	return compare(config, next)
}
