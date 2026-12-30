package workspace

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
	archfs "github.com/EnzoCaetano015/Archbase/internal/filesystem"
	"github.com/EnzoCaetano015/Archbase/internal/patterns"
	"github.com/EnzoCaetano015/Archbase/internal/registry"
)

var (
	//lint:ignore ST1005 User-facing error preserved for compatibility.
	ErrScopeNotFound    = errors.New("Archbase scope not found")
	ErrInvalidScope     = errors.New("invalid Archbase scope")
	ErrPatternExists    = errors.New("local pattern already exists")
	ErrInvalidLocalRoot = errors.New("local pattern root must remain inside .archbase")
)

type FileSystem interface {
	Exists(string) (bool, error)
	EnsureDir(string) error
	WriteFileAtomic(string, []byte, bool) error
	Lstat(string) (fs.FileInfo, error)
	MkdirTemp(string, string) (string, error)
	Rename(string, string) error
	RemoveAll(string) error
	DirFS(string) fs.FS
	CreateExclusive(string) error
	Remove(string) error
}
type OSFileSystem struct{}

func (OSFileSystem) Exists(p string) (bool, error) { return archfs.Exists(p) }
func (OSFileSystem) EnsureDir(p string) error      { return archfs.EnsureDir(p) }
func (OSFileSystem) WriteFileAtomic(p string, b []byte, o bool) error {
	return archfs.WriteFileAtomic(p, b, o)
}
func (OSFileSystem) Lstat(p string) (fs.FileInfo, error)   { return os.Lstat(p) }
func (OSFileSystem) MkdirTemp(p, n string) (string, error) { return os.MkdirTemp(p, n) }
func (OSFileSystem) Rename(a, b string) error              { return os.Rename(a, b) }
func (OSFileSystem) RemoveAll(p string) error              { return os.RemoveAll(p) }
func (OSFileSystem) DirFS(p string) fs.FS                  { return os.DirFS(p) }
func (OSFileSystem) Remove(p string) error                 { return os.Remove(p) }
func (OSFileSystem) CreateExclusive(p string) error        { return archfs.CreateExclusive(p) }

type Service struct {
	fs          FileSystem
	registry    *registry.Resolver
	projectRoot string
}

func NewService(fsys FileSystem, resolver *registry.Resolver) (*Service, error) {
	if fsys == nil || resolver == nil {
		return nil, errors.New("workspace filesystem and registry resolver are required")
	}
	return &Service{fs: fsys, registry: resolver}, nil
}
func (s *Service) WithProjectRoot(root string) *Service { c := *s; c.projectRoot = root; return &c }

type Installed struct {
	ScopeDirectory, PatternDirectory, PatternID string
	Warnings                                    []error
}
type Resolution struct {
	ScopeDirectory, ArchbaseDirectory, PatternRoot string
	Scope                                          contracts.Scope
	Pattern                                        registry.Pattern
	Stale                                          bool
	Warnings                                       []error
}

func (s *Service) Add(ctx context.Context, id, target string) (Installed, error) {
	resolved, err := s.registry.Resolve(ctx, id)
	if err != nil {
		return Installed{}, err
	}
	origin := &contracts.Origin{Registry: resolved.Pattern.Source, ID: resolved.Pattern.Entry.ID.String(), Version: resolved.Pattern.Bundle.Manifest.Version}
	return s.install(ctx, target, resolved.Pattern.Bundle, origin, resolved.Warnings)
}
func (s *Service) Create(ctx context.Context, name, target, from string) (Installed, error) {
	id := "local/" + name + "@1"
	if _, err := registry.ParsePatternID(id); err != nil {
		return Installed{}, fmt.Errorf("invalid local pattern name %q: %w", name, err)
	}
	var bundle patterns.Bundle
	var origin *contracts.Origin
	var warnings []error
	if from != "" {
		resolved, err := s.registry.Resolve(ctx, from)
		if err != nil {
			return Installed{}, err
		}
		bundle = resolved.Pattern.Bundle
		origin = &contracts.Origin{Registry: resolved.Pattern.Source, ID: bundle.Manifest.ID, Version: bundle.Manifest.Version}
		warnings = resolved.Warnings
	} else {
		spec := contracts.PatternFile{Source: "Example.txt", Destination: "{{Name}}.txt", Required: true}
		bundle = patterns.Bundle{Manifest: contracts.Manifest{SchemaVersion: 1, Type: "pattern", Version: "1.0.0", Description: "Local customizable structural pattern.", Structure: contracts.PatternStructure{Root: "{{Name}}", Files: []contracts.PatternFile{spec}}, AllowedChanges: []string{"identifiers", "content"}, Preserve: []string{"file-responsibility"}}, Files: []patterns.File{{Spec: spec, Present: true, Content: []byte("Replace this example with the required structure.\n")}}}
	}
	bundle.Manifest.ID, bundle.Manifest.Name = id, name
	return s.install(ctx, target, bundle, origin, warnings)
}

// Customize creates a new local bundle from the active pattern. The existing
// bundle stays available and install enforces collision and scope checks.
func (s *Service) Customize(ctx context.Context, target, name, source string, code []byte) (Installed, error) {
	current, err := s.Resolve(ctx, target)
	if err != nil {
		return Installed{}, err
	}
	if current.ScopeDirectory != target || current.Scope.Pattern.Source != "local" {
		return Installed{}, errors.New("select an exact local scope")
	}
	bundle := current.Pattern.Bundle
	bundle.Manifest.ID = "local/" + name + "@1"
	bundle.Manifest.Name = name
	if _, err := registry.ParsePatternID(bundle.Manifest.ID); err != nil {
		return Installed{}, err
	}
	for i, file := range bundle.Files {
		if file.Spec.Source != source {
			continue
		}
		if file.Spec.Format != "markdown-code" {
			return Installed{}, errors.New("customize a typed Markdown source")
		}
		content, language, err := patterns.DecodeDocument(source, code)
		if err != nil {
			return Installed{}, err
		}
		file.Content, file.DocumentContent, file.Language, file.Present = content, code, language, true
		bundle.Files[i] = file
		return s.install(ctx, target, bundle, current.Scope.Origin, nil)
	}
	return Installed{}, errors.New("unknown pattern source")
}
