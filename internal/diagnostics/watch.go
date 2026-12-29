package diagnostics

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// WatchStamp checks metadata only. The auditor reads file contents only after
// a change, with its usual byte budgets and confinement checks.
func WatchStamp(ctx context.Context, root string) (string, error) {
	reader, err := OpenRoot(ctx, root, DefaultLimits)
	if err != nil {
		return "", err
	}
	defer reader.Close()
	hash := sha256.New()
	var visit func(string) error
	visit = func(dir string) error {
		entries, err := reader.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return err
			}
			name := path.Join(dir, entry.Name())
			config := name == ".archbase" || strings.HasPrefix(name, ".archbase/")
			if config {
				if name == ".archbase/.verify" || excluded(name) {
					continue
				}
			} else if ignoredPath(name) {
				continue
			}
			if entry.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
				continue
			}
			if entry.IsDir() {
				if err = visit(name); err != nil {
					return err
				}
				continue
			}
			info, err := reader.Lstat(name)
			if err != nil {
				return err
			}
			fmt.Fprintf(hash, "%q %d %d\n", name, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	}
	if err := visit("."); err != nil {
		return "", err
	}
	if err := reader.Verify(); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
