package workspace

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
	archfs "github.com/EnzoCaetano015/Archbase/internal/filesystem"
)

func safeLocalRoot(value string) (string, error) {
	if value == "" || strings.ContainsAny(value, "\\:") || strings.HasPrefix(value, "/") || path.Clean(value) != value || value == ".." || strings.HasPrefix(value, "../") || value == "." {
		return "", fmt.Errorf("%q escapes or is not normalized", value)
	}
	return value, nil
}
func (s *Service) checkPath(p string) error {
	absolute, err := filepath.Abs(p)
	if err != nil {
		return err
	}
	boundary := s.projectRoot
	if boundary == "" {
		boundary, _ = os.Getwd()
	}
	boundary, _ = filepath.Abs(boundary)
	for current := absolute; ; current = filepath.Dir(current) {
		info, err := s.fs.Lstat(current)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("inspect path %q: %w", current, err)
		}
		if err == nil && info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("symbolic links are not allowed at %q", current)
		}
		if err == nil && current != absolute && !info.IsDir() {
			return fmt.Errorf("path component %q must be a directory", current)
		}
		if current == boundary || current == filepath.Dir(current) {
			break
		}
	}
	return nil
}
func relative(root, target string) (string, error) {
	p, err := filepath.Rel(root, target)
	if err != nil || p == ".." || strings.HasPrefix(p, ".."+string(filepath.Separator)) || filepath.IsAbs(p) {
		return "", fmt.Errorf("path %q escapes project root %q", target, root)
	}
	return filepath.ToSlash(p), nil
}
func (s *Service) rootForWrite() (string, error) {
	root := s.projectRoot
	if root == "" {
		var err error
		root, err = os.Getwd()
		if err != nil {
			return "", err
		}
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if err = s.WithProjectRoot(root).checkPath(root); err != nil {
		return "", err
	}
	info, err := s.fs.Lstat(root)
	if err != nil {
		return "", fmt.Errorf("inspect project root %q: %w", root, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("project root %q must be a regular directory", root)
	}
	return root, nil
}
func (s *Service) load(root string) (contracts.Workspace, error) {
	s = s.WithProjectRoot(root)
	dir := filepath.Join(root, ".archbase")
	if err := s.checkPath(dir); err != nil {
		return contracts.Workspace{}, err
	}
	if err := s.checkPath(filepath.Join(dir, "scopes.yaml")); err != nil {
		return contracts.Workspace{}, err
	}
	value, err := contracts.LoadWorkspaceFS(s.fs.DirFS(dir), "scopes.yaml")
	if err != nil {
		return value, fmt.Errorf("%w at %q: %w", ErrInvalidScope, dir, err)
	}
	return value, nil
}
func (s *Service) lock(ctx context.Context, root string) (func(), error) {
	return archfs.AcquireWorkspaceLock(ctx, root, s.fs)
}
func rejectTraversal(value string) error {
	for _, part := range strings.Split(strings.ReplaceAll(value, "\\", "/"), "/") {
		if part == ".." {
			return fmt.Errorf("traversal is not allowed in path %q", value)
		}
	}
	return nil
}
