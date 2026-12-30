package workspace

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
	"github.com/EnzoCaetano015/Archbase/internal/patterns"
	"github.com/EnzoCaetano015/Archbase/internal/registry"
)

func (s *Service) Resolve(ctx context.Context, target string) (Resolution, error) {
	if err := rejectTraversal(target); err != nil {
		return Resolution{}, err
	}
	if err := ctx.Err(); err != nil {
		return Resolution{}, err
	}
	absolute, err := filepath.Abs(target)
	if err != nil {
		return Resolution{}, err
	}
	start := absolute
	if info, e := s.fs.Lstat(start); e == nil {
		if info.Mode().IsRegular() {
			start = filepath.Dir(start)
		} else if !info.IsDir() {
			return Resolution{}, fmt.Errorf("target %q is not a regular file or directory", start)
		}
	} else if !errors.Is(e, fs.ErrNotExist) {
		return Resolution{}, e
	}
	root := s.projectRoot
	if root != "" {
		root, err = filepath.Abs(root)
		if err != nil {
			return Resolution{}, err
		}
		if _, err = relative(root, absolute); err != nil {
			return Resolution{}, err
		}
	} else {
		for candidate := start; ; candidate = filepath.Dir(candidate) {
			exists, e := s.fs.Exists(filepath.Join(candidate, ".archbase"))
			if e != nil {
				return Resolution{}, e
			}
			if exists {
				root = candidate
				break
			}
			if candidate == filepath.Dir(candidate) {
				break
			}
		}
	}
	if root == "" {
		return Resolution{}, fmt.Errorf("%w for %q", ErrScopeNotFound, target)
	}
	s = s.WithProjectRoot(root)
	if err = s.checkPath(absolute); err != nil {
		return Resolution{}, err
	}
	index, err := s.load(root)
	if err != nil {
		return Resolution{}, err
	}
	rel, err := relative(root, absolute)
	if err != nil {
		return Resolution{}, err
	}
	chosen := NearestScope(index, rel)
	if chosen == nil {
		return Resolution{}, fmt.Errorf("%w for %q", ErrScopeNotFound, target)
	}
	return s.resolveScope(ctx, root, *chosen)
}

// NearestScope selects a scope from an already validated workspace index.
func NearestScope(index contracts.Workspace, rel string) *contracts.Scope {
	var chosen *contracts.Scope
	for i := range index.Scopes {
		scope := &index.Scopes[i]
		p := scope.Scope.Path
		if (p == "." || rel == p || strings.HasPrefix(rel, p+"/")) && (chosen == nil || len(p) > len(chosen.Scope.Path)) {
			chosen = scope
		}
	}
	return chosen
}
func (s *Service) resolveScope(ctx context.Context, root string, scope contracts.Scope) (Resolution, error) {
	s = s.WithProjectRoot(root)
	if err := ctx.Err(); err != nil {
		return Resolution{}, err
	}
	dir := filepath.Join(root, ".archbase")
	result := Resolution{ScopeDirectory: filepath.Join(root, filepath.FromSlash(scope.Scope.Path)), ArchbaseDirectory: dir, Scope: scope}
	if err := s.checkPath(result.ScopeDirectory); err != nil {
		return Resolution{}, err
	}
	if info, err := s.fs.Lstat(result.ScopeDirectory); err == nil && !info.IsDir() {
		return Resolution{}, fmt.Errorf("scope %q must be a directory", result.ScopeDirectory)
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Resolution{}, err
	}
	if scope.Pattern.Source == "registry" {
		r, err := s.registry.Resolve(ctx, scope.Pattern.ID)
		result.Pattern, result.Stale, result.Warnings = r.Pattern, r.Stale, r.Warnings
		return result, err
	}
	local, err := safeLocalRoot(scope.Pattern.Root)
	if err != nil {
		return Resolution{}, fmt.Errorf("%w at %q: %w", ErrInvalidLocalRoot, filepath.Join(dir, "scopes.yaml"), err)
	}
	result.PatternRoot = filepath.Join(dir, filepath.FromSlash(local))
	if err = s.checkPath(result.PatternRoot); err != nil {
		return Resolution{}, err
	}
	bundle, err := patterns.Load(s.fs.DirFS(dir), local)
	if err != nil {
		return Resolution{}, fmt.Errorf("load local pattern %q: %w", result.PatternRoot, err)
	}
	if bundle.Manifest.ID != scope.Pattern.ID {
		return Resolution{}, fmt.Errorf("scope pattern ID %q does not match local manifest ID %q at %q", scope.Pattern.ID, bundle.Manifest.ID, result.PatternRoot)
	}
	id, err := registry.ParsePatternID(bundle.Manifest.ID)
	if err != nil {
		return Resolution{}, err
	}
	result.Pattern = registry.Pattern{Entry: registry.Entry{ID: id, Version: bundle.Manifest.Version, Path: local, Description: bundle.Manifest.Description}, Bundle: bundle, Source: "local"}
	return result, nil
}

func (s *Service) List(ctx context.Context, root string) ([]Resolution, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	index, err := s.load(root)
	if err != nil {
		return nil, err
	}
	result := make([]Resolution, 0, len(index.Scopes))
	for _, scope := range index.Scopes {
		r, err := s.resolveScope(ctx, root, scope)
		if err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, nil
}
