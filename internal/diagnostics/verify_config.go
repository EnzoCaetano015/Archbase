package diagnostics

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
	"github.com/EnzoCaetano015/Archbase/internal/patterns"
	"github.com/EnzoCaetano015/Archbase/internal/registry"
	"github.com/EnzoCaetano015/Archbase/internal/rules"
	"github.com/bmatcuk/doublestar/v4"
)

const indexPath = ".archbase/scopes.yaml"

type architecture struct {
	index   contracts.Workspace
	rules   []contracts.Rule
	origins map[string]string
}

func digest(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func (v *Verification) loadArchitecture(ctx context.Context, reader Reader, options VerifyOptions) architecture {
	config := architecture{origins: map[string]string{}}
	data, err := reader.ReadFile(indexPath)
	if errors.Is(err, fs.ErrNotExist) {
		return config
	}
	if err == nil {
		config.index, err = contracts.LoadWorkspaceBytes(indexPath, data)
	}
	if err != nil {
		v.configurationError(indexPath, err)
		return config
	}
	embedded, err := registry.NewEmbeddedSource()
	if err != nil {
		v.configurationError(indexPath, err)
		return config
	}
	adopted := map[string]bool{}
	for _, scope := range config.index.Scopes {
		if ctx.Err() != nil {
			v.skip(".", "scopes", reason(ctx.Err()))
			return config
		}
		v.ScopePaths = append(v.ScopePaths, scope.Scope.Path)
		if v.debug != nil {
			v.debug.Scopes = append(v.debug.Scopes, DebugScope{Path: scope.Scope.Path, Pattern: scope.Pattern.ID, Source: scope.Pattern.Source})
		}
		if !v.loadScope(ctx, reader, embedded, scope, config.origins, adopted) {
			return config
		}
	}
	byID, ok := v.managedRules(reader)
	if !ok {
		return config
	}
	if len(adopted) > 0 && !v.addEmbeddedRules(ctx, adopted, byID) {
		return config
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		rule := byID[id]
		mode := "managed-document"
		if rule.Entry.ID != "" {
			mode = "verified-scope-origin"
		}
		for _, binding := range rule.Definition.Scopes {
			if !doublestar.ValidatePattern(binding.Path) {
				v.fail("invalid-glob", ".archbase/rules", "Invalid rule scope glob")
				return config
			}
		}
		config.rules = append(config.rules, rule.Definition)
		if v.debug != nil {
			checks := make([]DebugCheck, 0, len(rule.Definition.Checks))
			for _, check := range rule.Definition.Checks {
				checks = append(checks, DebugCheck{ID: check.ID, Kind: check.Kind, Severity: check.Severity, Files: debugBoundText(check.Files), Value: debugBoundText(check.Value)})
			}
			v.debug.Rules = append(v.debug.Rules, DebugRule{ID: id, Checks: checks})
			v.debug.Summary.Rules++
			v.debug.Summary.Checks += len(checks)
		}
		source := rule.Source
		if mode == "managed-document" && source != "official-embedded" {
			source = "local"
		}
		v.Baseline = append(v.Baseline, Baseline{id, rule.Definition.Version, source, digest(rule.Content), mode})
	}
	criteria, err := json.Marshal(struct {
		Version         int
		Workspace       string
		Rules           []Baseline
		Include, Ignore []string
	}{1, digest(data), v.Baseline, options.Include, options.Ignore})
	if err != nil {
		v.configurationError(indexPath, err)
		return config
	}
	v.Fingerprint = digest(criteria)
	return config
}

func (v *Verification) loadScope(ctx context.Context, reader Reader, embedded registry.Source, scope contracts.Scope, origins map[string]string, adopted map[string]bool) bool {
	info, e := reader.Lstat(scope.Scope.Path)
	if e == nil && !info.IsDir() {
		e = ErrBoundary
	}
	if e != nil && !errors.Is(e, fs.ErrNotExist) {
		v.configurationError(indexPath, e)
		return false
	}
	if scope.Pattern.Source == "local" {
		if !v.checkLocalPattern(reader, scope.Pattern) {
			return false
		}
	} else {
		id, e := registry.ParsePatternID(scope.Pattern.ID)
		if e != nil {
			v.configurationError(indexPath, e)
			return false
		}
		_, e = embedded.Lookup(ctx, id)
		if e != nil {
			if errors.Is(e, registry.ErrPatternNotFound) {
				v.skip(indexPath, "scope-pattern", "pattern-unavailable-offline")
			} else {
				v.configurationError(indexPath, e)
			}
			return false
		}
		adopted[scope.Pattern.ID] = true
	}
	if origin := scope.Origin; origin != nil && origin.Registry == "official-embedded" {
		id, e := registry.ParsePatternID(origin.ID)
		if e != nil {
			v.configurationError(indexPath, e)
			return false
		}
		found, e := embedded.Lookup(ctx, id)
		if e != nil {
			v.configurationError(indexPath, e)
			return false
		}
		if found.Pattern.Bundle.Manifest.Version != origin.Version {
			v.skip(indexPath, "scope-origin", "version-unavailable-offline")
			return false
		}
		origins[scope.Scope.Path] = origin.ID
		adopted[origin.ID] = true
	}
	return true
}

func (v *Verification) checkLocalPattern(reader Reader, pattern contracts.ScopePattern) bool {
	local := path.Join(".archbase", pattern.Root)
	if excluded(local) || strings.HasPrefix(pattern.Root, ".verify/") || pattern.Root == ".verify" {
		v.fail("invalid-bundle-root", indexPath, "Invalid location for a local pattern")
		return false
	}
	bundle, e := patterns.Load(boundedFS{reader}, local)
	if e == nil && bundle.Manifest.ID != pattern.ID {
		e = errors.New("bundle identity mismatch")
	}
	if e != nil {
		location := path.Join(local, "manifest.yaml")
		var problem *patterns.Error
		if errors.As(e, &problem) && safeName(problem.Path) && problem.Path != local {
			location = path.Join(local, problem.Path)
		}
		v.configurationError(location, e)
		return false
	}
	return true
}

func (v *Verification) managedRules(reader Reader) (map[string]rules.Rule, bool) {
	installed, err := inspectRules(reader, func(_, status, name, _, why string) {
		if status == "error" {
			v.fail(why, name, "Invalid managed rule document")
		}
		if status == "not-run" {
			v.skip(name, "rule-documents", why)
		}
	})
	if err != nil {
		return nil, false
	}
	byID := map[string]rules.Rule{}
	names := make([]string, 0, len(installed))
	for name := range installed {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		content := installed[name]
		rule, e := rules.InstalledRule(name, content)
		if e != nil {
			v.configurationError(name, e)
			return nil, false
		}
		if _, ok := byID[rule.Definition.ID]; ok {
			v.fail("duplicate-rule", name, "Duplicate managed rule ID")
			return nil, false
		}
		byID[rule.Definition.ID] = rule
	}
	return byID, true
}

func (v *Verification) addEmbeddedRules(ctx context.Context, adopted map[string]bool, byID map[string]rules.Rule) bool {
	catalog, e := rules.NewEmbeddedSource()
	if e != nil {
		v.configurationError(indexPath, e)
		return false
	}
	entries, e := catalog.List(ctx)
	if e != nil {
		v.configurationError(indexPath, e)
		return false
	}
	for _, entry := range entries.Entries {
		if _, ok := byID[entry.ID.String()]; ok {
			continue
		}
		found, e := catalog.Lookup(ctx, entry.ID)
		if e != nil {
			v.configurationError(indexPath, e)
			return false
		}
		for _, binding := range found.Rule.Definition.Scopes {
			if adopted[binding.Pattern] {
				byID[entry.ID.String()] = found.Rule
				break
			}
		}
	}
	return true
}

func (v *Verification) configurationError(name string, err error) {
	if failureStatus(err) == "not-run" {
		v.skip(name, "configuration", reason(err))
		return
	}
	v.fail(reason(err), name, "Could not validate the architecture configuration")
}

func (a architecture) applies(scope *contracts.Scope, binding contracts.RuleScope, name string) bool {
	if binding.Pattern != scope.Pattern.ID && binding.Pattern != a.origins[scope.Scope.Path] {
		return false
	}
	return doublestar.MatchUnvalidated(binding.Path, name)
}
