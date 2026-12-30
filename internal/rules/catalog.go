package rules

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
	archfs "github.com/EnzoCaetano015/Archbase/internal/filesystem"
	"github.com/goccy/go-yaml"
)

type indexDocument struct {
	SchemaVersion int          `yaml:"schemaVersion"`
	Rules         []indexEntry `yaml:"rules"`
}

type indexEntry struct {
	ID          string `yaml:"id"`
	Version     string `yaml:"version"`
	Path        string `yaml:"path"`
	Description string `yaml:"description"`
}

type catalogSource struct {
	name    string
	fsys    fs.FS
	entries map[RuleID]Entry
	rules   map[RuleID]Rule
}

func newCatalogSource(name string, fsys fs.FS) (*catalogSource, error) {
	return newCatalogSourceWithRules(name, fsys, false)
}

func newCachedCatalogSource(name string, fsys fs.FS) (*catalogSource, error) {
	return newCatalogSourceWithRules(name, fsys, true)
}

func newCatalogSourceWithRules(name string, fsys fs.FS, cacheRules bool) (*catalogSource, error) {
	if err := rejectSymlinkComponents(fsys, "index.yaml"); err != nil {
		return nil, fmt.Errorf("rule registry %s: inspect index.yaml: %w", name, err)
	}
	data, err := fs.ReadFile(fsys, "index.yaml")
	if err != nil {
		return nil, fmt.Errorf("rule registry %s: read index.yaml: %w", name, err)
	}
	var index indexDocument
	if err := yaml.Unmarshal(data, &index); err != nil {
		return nil, fmt.Errorf("rule registry %s: parse index.yaml: %w", name, err)
	}
	if index.SchemaVersion != 1 {
		return nil, fmt.Errorf("rule registry %s: unsupported schemaVersion %d", name, index.SchemaVersion)
	}
	entries := make(map[RuleID]Entry, len(index.Rules))
	var rules map[RuleID]Rule
	if cacheRules {
		rules = make(map[RuleID]Rule, len(index.Rules))
	}
	previousID := RuleID("")
	for position, raw := range index.Rules {
		id, err := ParseRuleID(raw.ID)
		if err != nil {
			return nil, fmt.Errorf("rule registry %s: rules[%d]: %w", name, position, err)
		}
		if _, exists := entries[id]; exists {
			return nil, fmt.Errorf("rule registry %s: duplicate rule ID %q", name, id)
		}
		if previousID != "" && id < previousID {
			return nil, fmt.Errorf("rule registry %s: index must be sorted by ID: %q appears after %q", name, id, previousID)
		}
		previousID = id
		cleanPath, err := safeCatalogPath(raw.Path)
		if err != nil {
			return nil, fmt.Errorf("rule registry %s: rule %q: %w", name, id, err)
		}
		rulePath := path.Join(cleanPath, "rule.yaml")
		if err := rejectSymlinkComponents(fsys, rulePath); err != nil {
			return nil, fmt.Errorf("rule registry %s: rule %q at %q: %w", name, id, rulePath, err)
		}
		info, err := fs.Stat(fsys, rulePath)
		if err != nil || !info.Mode().IsRegular() {
			if err == nil {
				err = errors.New("rule document is not a regular file")
			}
			return nil, fmt.Errorf("rule registry %s: rule %q at %q: %w", name, id, rulePath, err)
		}
		definition, err := contracts.LoadRuleFS(fsys, rulePath)
		if err != nil {
			return nil, fmt.Errorf("rule registry %s: rule %q: %w", name, id, err)
		}
		if definition.ID != id.String() || definition.Version != raw.Version {
			return nil, fmt.Errorf("rule registry %s: rule %q metadata does not match rule.yaml", name, id)
		}
		entry := Entry{ID: id, Version: raw.Version, Path: cleanPath, Description: raw.Description, Source: name}
		entries[id] = entry
		if cacheRules {
			content, readErr := fs.ReadFile(fsys, rulePath)
			if readErr != nil {
				return nil, fmt.Errorf("rule registry %s: rule %q: %w", name, id, readErr)
			}
			rules[id] = Rule{Entry: entry, Definition: definition, Content: content, Source: name}
		}
	}
	return &catalogSource{name: name, fsys: fsys, entries: entries, rules: rules}, nil
}

func (s *catalogSource) Name() string { return s.name }

func (s *catalogSource) Lookup(ctx context.Context, id RuleID) (LookupResult, error) {
	if err := ctx.Err(); err != nil {
		return LookupResult{}, err
	}
	entry, exists := s.entries[id]
	if !exists {
		return LookupResult{}, fmt.Errorf("rule registry %s: %w: %s", s.name, ErrRuleNotFound, id)
	}
	if rule, ok := s.rules[id]; ok {
		rule.Definition.Scopes = slices.Clone(rule.Definition.Scopes)
		rule.Definition.Rules = slices.Clone(rule.Definition.Rules)
		rule.Definition.Checks = slices.Clone(rule.Definition.Checks)
		rule.Definition.Metadata = rule.Definition.Metadata.Clone()
		rule.Content = bytes.Clone(rule.Content)
		return LookupResult{Rule: rule}, nil
	}
	rulePath := path.Join(entry.Path, "rule.yaml")
	if err := rejectSymlinkComponents(s.fsys, rulePath); err != nil {
		return LookupResult{}, fmt.Errorf("rule registry %s: inspect %s: %w", s.name, id, err)
	}
	info, err := fs.Stat(s.fsys, rulePath)
	if err != nil || !info.Mode().IsRegular() {
		if err == nil {
			err = errors.New("rule document is not a regular file")
		}
		return LookupResult{}, fmt.Errorf("rule registry %s: inspect %s: %w", s.name, id, err)
	}
	definition, err := contracts.LoadRuleFS(s.fsys, rulePath)
	if err != nil {
		return LookupResult{}, fmt.Errorf("rule registry %s: load %s: %w", s.name, id, err)
	}
	content, err := fs.ReadFile(s.fsys, rulePath)
	if err != nil {
		return LookupResult{}, fmt.Errorf("rule registry %s: read %s: %w", s.name, id, err)
	}
	if definition.ID != entry.ID.String() || definition.Version != entry.Version {
		return LookupResult{}, fmt.Errorf("rule registry %s: rule %q metadata does not match rule.yaml", s.name, id)
	}
	return LookupResult{Rule: Rule{Entry: entry, Definition: definition, Content: content, Source: s.name}}, nil
}

func (s *catalogSource) List(ctx context.Context) (SourceListResult, error) {
	if err := ctx.Err(); err != nil {
		return SourceListResult{}, err
	}
	entries := make([]Entry, 0, len(s.entries))
	for _, entry := range s.entries {
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	return SourceListResult{Entries: entries}, nil
}

func safeCatalogPath(value string) (string, error) {
	if value == "" || strings.Contains(value, "\\") || strings.HasPrefix(value, "/") {
		return "", fmt.Errorf("catalog path must be a non-empty slash-separated relative path: %q", value)
	}
	cleaned := path.Clean(value)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || cleaned != value {
		return "", fmt.Errorf("catalog path escapes or is not normalized: %q", value)
	}
	return cleaned, nil
}

func rejectSymlinkComponents(fsys fs.FS, filePath string) error {
	err := archfs.RejectSymlinkComponents(fsys, filePath)
	if errors.Is(err, archfs.ErrSymlink) {
		return errors.New("symbolic links are not allowed in rule catalogs")
	}
	return err
}
