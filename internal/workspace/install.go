package workspace

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
	"github.com/EnzoCaetano015/Archbase/internal/patterns"
)

func (s *Service) install(ctx context.Context, target string, bundle patterns.Bundle, origin *contracts.Origin, warnings []error) (Installed, error) {
	if err := rejectTraversal(target); err != nil {
		return Installed{}, err
	}
	root, err := s.rootForWrite()
	if err != nil {
		return Installed{}, err
	}
	s = s.WithProjectRoot(root)
	absolute, scopePath, err := s.installTarget(root, target)
	if err != nil {
		return Installed{}, err
	}
	bundle, err = patterns.DocumentBundle(bundle)
	if err != nil {
		return Installed{}, err
	}
	unlock, err := s.lock(ctx, root)
	if err != nil {
		return Installed{}, err
	}
	defer unlock()
	dir := filepath.Join(root, ".archbase")
	if err = s.checkPath(dir); err != nil {
		return Installed{}, err
	}
	existed, err := s.fs.Exists(dir)
	if err != nil {
		return Installed{}, err
	}
	index := contracts.Workspace{SchemaVersion: 1, Scopes: []contracts.Scope{}}
	if existed {
		index, err = s.load(root)
		if err != nil {
			return Installed{}, err
		}
	}
	if err = s.fs.EnsureDir(absolute); err != nil {
		return Installed{}, err
	}
	key := patternStorageRoot(scopePath, bundle.Manifest.ID)
	if err = validatePatternSlots(index, dir, scopePath, bundle.Manifest.ID); err != nil {
		return Installed{}, err
	}
	// Protect inactive hashed bundles too; reading still follows the indexed root.
	oldKey := fmt.Sprintf("patterns/%x/%x", sha256.Sum256([]byte(scopePath)), sha256.Sum256([]byte(bundle.Manifest.ID)))
	oldRoot := filepath.Join(dir, filepath.FromSlash(oldKey))
	if err = s.checkPath(oldRoot); err != nil {
		return Installed{}, err
	}
	if exists, e := s.fs.Exists(oldRoot); e != nil {
		return Installed{}, e
	} else if exists {
		return Installed{}, fmt.Errorf("%w: %s", ErrPatternExists, oldRoot)
	}
	final := filepath.Join(dir, filepath.FromSlash(key))
	if err = s.checkPath(final); err != nil {
		return Installed{}, err
	}
	if exists, e := s.fs.Exists(final); e != nil {
		return Installed{}, e
	} else if exists {
		return Installed{}, fmt.Errorf("%w: %s", ErrPatternExists, final)
	}
	stage, err := s.fs.MkdirTemp(root, ".archbase-stage-*")
	if err != nil {
		return Installed{}, err
	}
	defer s.fs.RemoveAll(stage)
	stageBundle := filepath.Join(stage, filepath.FromSlash(key))
	if err = s.writeStageBundle(stageBundle, bundle); err != nil {
		return Installed{}, err
	}
	scope := contracts.Scope{SchemaVersion: 1, Scope: contracts.ScopeSelector{Path: scopePath}, Pattern: contracts.ScopePattern{ID: bundle.Manifest.ID, Source: "local", Root: key}, Origin: origin, Behavior: contracts.ScopeBehavior{NearestScopeWins: true, AllowLocalCustomization: true}}
	index = upsertScope(index, scope)
	sort.Slice(index.Scopes, func(i, j int) bool { return index.Scopes[i].Scope.Path < index.Scopes[j].Scope.Path })
	if err = s.commitInstall(ctx, dir, stage, stageBundle, final, existed, index); err != nil {
		return Installed{}, err
	}
	return Installed{ScopeDirectory: absolute, PatternDirectory: final, PatternID: bundle.Manifest.ID, Warnings: warnings}, nil
}

func (s *Service) installTarget(root, target string) (absolute, scopePath string, err error) {
	absolute, err = filepath.Abs(target)
	if err != nil {
		return "", "", err
	}
	scopePath, err = relative(root, absolute)
	if err != nil {
		return "", "", err
	}
	if scopePath == ".archbase" || strings.HasPrefix(scopePath, ".archbase/") {
		return "", "", fmt.Errorf("scope %q is inside workspace storage", target)
	}
	if err = s.checkPath(absolute); err != nil {
		return "", "", err
	}
	if info, e := s.fs.Lstat(absolute); e == nil && !info.IsDir() {
		return "", "", fmt.Errorf("scope %q must be a directory", absolute)
	} else if e != nil && !errors.Is(e, fs.ErrNotExist) {
		return "", "", e
	}
	return absolute, scopePath, nil
}

func validatePatternSlots(index contracts.Workspace, dir, scopePath, patternID string) error {
	for _, existing := range index.Scopes {
		if existing.Scope.Path != scopePath && scopeStorageLabel(existing.Scope.Path) == scopeStorageLabel(scopePath) {
			return fmt.Errorf("storage name collision between scopes %q and %q", existing.Scope.Path, scopePath)
		}
		if existing.Scope.Path == scopePath && existing.Pattern.Source == "local" && existing.Pattern.ID == patternID {
			return fmt.Errorf("%w: %s", ErrPatternExists, filepath.Join(dir, filepath.FromSlash(existing.Pattern.Root)))
		}
	}
	return nil
}

func (s *Service) writeStageBundle(stageBundle string, bundle patterns.Bundle) error {
	if err := s.fs.EnsureDir(stageBundle); err != nil {
		return err
	}
	if err := s.fs.WriteFileAtomic(filepath.Join(stageBundle, "manifest.yaml"), bundle.ManifestContent, false); err != nil {
		return err
	}
	for _, f := range bundle.Files {
		if !f.Present {
			continue
		}
		content := f.DocumentContent
		if content == nil {
			content = f.Content
		}
		if err := s.fs.WriteFileAtomic(filepath.Join(stageBundle, filepath.FromSlash(f.Spec.Source)), content, false); err != nil {
			return err
		}
	}
	_, err := patterns.Load(s.fs.DirFS(stageBundle), ".")
	return err
}

func upsertScope(index contracts.Workspace, scope contracts.Scope) contracts.Workspace {
	for i := range index.Scopes {
		if index.Scopes[i].Scope.Path == scope.Scope.Path {
			scope.Metadata = index.Scopes[i].Metadata
			index.Scopes[i] = scope
			return index
		}
	}
	index.Scopes = append(index.Scopes, scope)
	return index
}

func (s *Service) commitInstall(ctx context.Context, dir, stage, stageBundle, final string, existed bool, index contracts.Workspace) (returnedErr error) {
	data, err := contracts.EncodeWorkspace(index)
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if !existed {
		if err = s.fs.WriteFileAtomic(filepath.Join(stage, "scopes.yaml"), data, false); err != nil {
			return err
		}
		if err = s.fs.Rename(stage, dir); err != nil {
			return fmt.Errorf("promote workspace %q: %w", dir, err)
		}
		return nil
	}
	if err = s.fs.EnsureDir(filepath.Dir(final)); err != nil {
		return err
	}
	if err = s.fs.Rename(stageBundle, final); err != nil {
		return err
	}
	defer func() {
		if returnedErr != nil {
			if err := s.fs.RemoveAll(final); err != nil {
				returnedErr = errors.Join(returnedErr, fmt.Errorf("rollback pattern %q: %w", final, err))
			}
		}
	}()
	previous, readErr := fs.ReadFile(s.fs.DirFS(dir), "scopes.yaml")
	if readErr != nil {
		return readErr
	}
	if err = s.fs.WriteFileAtomic(filepath.Join(dir, "scopes.yaml"), data, true); err != nil {
		// Restore only if the writer actually changed the index before failing.
		current, readErr := fs.ReadFile(s.fs.DirFS(dir), "scopes.yaml")
		if readErr != nil || string(current) != string(previous) {
			err = errors.Join(err, s.fs.WriteFileAtomic(filepath.Join(dir, "scopes.yaml"), previous, true))
		}
		return err
	}
	return nil
}
