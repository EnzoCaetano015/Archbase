package registry

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"sort"

	archfs "github.com/EnzoCaetano015/Archbase/internal/filesystem"
	"github.com/EnzoCaetano015/Archbase/internal/patterns"
	"github.com/goccy/go-yaml"
)

var ErrPatternNotFound = errors.New("pattern not found")

type Entry struct {
	ID          PatternID
	Version     string
	Path        string
	Description string
	Source      string
}

type Pattern struct {
	Entry  Entry
	Bundle patterns.Bundle
	Source string
}

type LookupResult struct {
	Pattern Pattern
	Stale   bool
	Warning error
}

type ListResult struct {
	Entries []Entry
	Stale   bool
	Warning error
}

type Source interface {
	Name() string
	Lookup(context.Context, PatternID) (LookupResult, error)
	List(context.Context) (ListResult, error)
}

type indexDocument struct {
	SchemaVersion int          `yaml:"schemaVersion"`
	Patterns      []indexEntry `yaml:"patterns"`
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
	entries map[PatternID]Entry
	bundles map[PatternID]patterns.Bundle
}

func newCatalogSource(name string, fsys fs.FS, embedded bool) (*catalogSource, error) {
	data, err := fs.ReadFile(fsys, "index.yaml")
	if err != nil {
		return nil, fmt.Errorf("registry %s: read index.yaml: %w", name, err)
	}
	var index indexDocument
	if err := yaml.Unmarshal(data, &index); err != nil {
		return nil, fmt.Errorf("registry %s: parse index.yaml: %w", name, err)
	}
	if index.SchemaVersion != 1 {
		return nil, fmt.Errorf("registry %s: unsupported schemaVersion %d", name, index.SchemaVersion)
	}
	entries := make(map[PatternID]Entry, len(index.Patterns))
	var bundles map[PatternID]patterns.Bundle
	if embedded {
		bundles = make(map[PatternID]patterns.Bundle, len(index.Patterns))
	}
	previousID := PatternID("")
	for position, raw := range index.Patterns {
		id, err := ParsePatternID(raw.ID)
		if err != nil {
			return nil, fmt.Errorf("registry %s: patterns[%d]: %w", name, position, err)
		}
		if _, exists := entries[id]; exists {
			return nil, fmt.Errorf("registry %s: duplicate pattern ID %q", name, id)
		}
		if previousID != "" && id < previousID {
			return nil, fmt.Errorf("registry %s: pattern index must be sorted by ID: %q appears after %q", name, id, previousID)
		}
		previousID = id
		if err := archfs.ValidateCatalogPath("registry", raw.Path); err != nil {
			return nil, fmt.Errorf("registry %s: pattern %q: %w", name, id, err)
		}
		bundle, err := patterns.Load(fsys, raw.Path)
		if err != nil {
			return nil, fmt.Errorf("registry %s: pattern %q: %w", name, id, err)
		}
		if bundle.Manifest.ID != id.String() || bundle.Manifest.Version != raw.Version {
			return nil, fmt.Errorf("registry %s: pattern %q metadata does not match its manifest", name, id)
		}
		entries[id] = Entry{ID: id, Version: raw.Version, Path: raw.Path, Description: raw.Description}
		if embedded {
			bundles[id] = bundle
		}
	}
	return &catalogSource{name: name, fsys: fsys, entries: entries, bundles: bundles}, nil
}

func (s *catalogSource) Name() string { return s.name }

func (s *catalogSource) Lookup(ctx context.Context, id PatternID) (LookupResult, error) {
	return s.lookup(ctx, id, false)
}

func (s *catalogSource) lookup(ctx context.Context, id PatternID, manifestOnly bool) (LookupResult, error) {
	if err := ctx.Err(); err != nil {
		return LookupResult{}, err
	}
	entry, ok := s.entries[id]
	if !ok {
		return LookupResult{}, fmt.Errorf("registry %s: %w: %s", s.name, ErrPatternNotFound, id)
	}
	bundle, cached := s.bundles[id]
	if !cached {
		var err error
		bundle, err = patterns.Load(s.fsys, entry.Path)
		if err != nil {
			return LookupResult{}, fmt.Errorf("registry %s: load %s: %w", s.name, id, err)
		}
	} else {
		// Each lookup owns its data, including slices nested in the bundle.
		bundle.Manifest.Structure.Files = slices.Clone(bundle.Manifest.Structure.Files)
		bundle.Manifest.AllowedChanges = slices.Clone(bundle.Manifest.AllowedChanges)
		bundle.Manifest.Preserve = slices.Clone(bundle.Manifest.Preserve)
		bundle.Manifest.Metadata = bundle.Manifest.Metadata.Clone()
		if manifestOnly {
			bundle = patterns.Bundle{Manifest: bundle.Manifest}
		} else {
			bundle.ManifestContent = bytes.Clone(bundle.ManifestContent)
			bundle.Files = slices.Clone(bundle.Files)
			for i := range bundle.Files {
				bundle.Files[i].Content = bytes.Clone(bundle.Files[i].Content)
				bundle.Files[i].DocumentContent = bytes.Clone(bundle.Files[i].DocumentContent)
			}
		}
	}
	return LookupResult{Pattern: Pattern{Entry: entry, Bundle: bundle, Source: s.name}}, nil
}

func (s *catalogSource) List(ctx context.Context) (ListResult, error) {
	if err := ctx.Err(); err != nil {
		return ListResult{}, err
	}
	result := make([]Entry, 0, len(s.entries))
	for _, entry := range s.entries {
		result = append(result, entry)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return ListResult{Entries: result}, nil
}
