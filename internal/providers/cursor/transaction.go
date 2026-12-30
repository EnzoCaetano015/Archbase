package cursor

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/EnzoCaetano015/Archbase/internal/diagnostics"
	"github.com/EnzoCaetano015/Archbase/internal/filesystem"
	"github.com/EnzoCaetano015/Archbase/internal/rules"
)

// Keep every write and rollback anchored to the verified root handle.
type projectFS struct {
	rules.OSExportFileSystem
	root *os.Root
}

func (f projectFS) relative(name string) (string, error) {
	rel, err := filepath.Rel(f.root.Name(), name)
	if err != nil || !fs.ValidPath(filepath.ToSlash(rel)) {
		return "", diagnostics.ErrBoundary
	}
	return rel, nil
}

func (f projectFS) Lstat(name string) (fs.FileInfo, error) {
	rel, err := f.relative(name)
	if err != nil {
		return nil, err
	}
	info, err := f.root.Lstat(rel)
	if err == nil && info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
		return nil, diagnostics.ErrBoundary
	}
	return info, err
}

func (f projectFS) Exists(name string) (bool, error) {
	_, err := f.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (f projectFS) ReadFile(name string) ([]byte, error) {
	rel, err := f.relative(name)
	if err != nil {
		return nil, err
	}
	return f.root.ReadFile(rel)
}

func (f projectFS) EnsureDir(name string) error {
	rel, err := f.relative(name)
	if err != nil {
		return err
	}
	return f.root.Mkdir(rel, 0755)
}

func (f projectFS) CreateExclusive(name string) error {
	rel, err := f.relative(name)
	if err != nil {
		return err
	}
	file, err := f.root.OpenFile(rel, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		_ = f.root.Remove(rel)
	}
	return err
}

func (f projectFS) Remove(name string) error {
	rel, err := f.relative(name)
	if err != nil {
		return err
	}
	return f.root.Remove(rel)
}

func (f projectFS) WriteFileAtomic(name string, data []byte, overwrite bool) error {
	rel, err := f.relative(name)
	if err != nil {
		return err
	}
	mode := fs.FileMode(0644)
	if overwrite {
		info, err := f.Lstat(name)
		if err != nil {
			return err
		}
		mode = info.Mode().Perm()
	}
	if filepath.Base(name) == "pre-push" {
		mode |= 0100
	}
	tmp := filepath.Join(filepath.Dir(rel), ".archbase-write-"+rand.Text())
	file, err := f.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	defer f.root.Remove(tmp)
	if _, err = file.Write(data); err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if !overwrite {
		return f.root.Link(tmp, rel)
	}
	return f.root.Rename(tmp, rel)
}

func (p *Project) commit(ctx context.Context, op operation, expected string) ([]string, error) {
	root, err := diagnostics.ConfinedRoot(ctx, p.root)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	project := projectFS{root: root}
	lockCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	unlock, err := filesystem.AcquireWorkspaceLock(lockCtx, p.root, project)
	if err != nil {
		return nil, err
	}
	defer unlock()
	fresh, err := p.prepare(ctx, op)
	if err != nil {
		return nil, err
	}
	if fresh.digest != expected {
		return nil, errors.New("workspace changed since review; request a new preview")
	}
	exporter, err := rules.NewExporter(project)
	if err != nil {
		return nil, err
	}
	paths, err := exporter.ApplyReviewed(ctx, p.root, fresh.files)
	if err != nil {
		return nil, err
	}
	for i, name := range paths {
		relative, err := project.relative(name)
		if err != nil {
			return nil, fmt.Errorf("unexpected transaction path: %w", err)
		}
		paths[i] = strings.ReplaceAll(relative, "\\", "/")
	}
	return paths, nil
}
