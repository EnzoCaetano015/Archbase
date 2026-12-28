package diagnostics

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/EnzoCaetano015/Archbase/internal/filesystem"
)

const historyDir = ".archbase/.verify"
const historyLimit = 100
const historyPrefix = "verify-v1-"

type Snapshot struct {
	SchemaVersion int          `json:"schemaVersion"`
	Timestamp     time.Time    `json:"timestamp"`
	Fingerprint   string       `json:"fingerprint"`
	Files         []FileResult `json:"files"`
	Violations    int          `json:"violations"`
}

type Evolution struct {
	Previous    time.Time `json:"previous"`
	Delta       *float64  `json:"conformityDeltaPP"`
	Fixed       []string  `json:"fixed"`
	Regressions []string  `json:"regressions"`
	Added       []string  `json:"added"`
	Removed     []string  `json:"removed"`
}

func compareSnapshot(previous Snapshot, v *Verification) *Evolution {
	change := &Evolution{Previous: previous.Timestamp, Fixed: []string{}, Regressions: []string{}, Added: []string{}, Removed: []string{}}
	before := measure(previous.Files, nil)
	if before.Conformity != nil && v.Metrics.Conformity != nil {
		delta := *v.Metrics.Conformity - *before.Conformity
		change.Delta = &delta
	}
	old := map[string]string{}
	for _, f := range previous.Files {
		if f.State != "ignored" {
			old[f.Path] = f.State
		}
	}
	for _, f := range v.Files {
		if f.State == "ignored" {
			continue
		}
		state, ok := old[f.Path]
		switch {
		case !ok:
			change.Added = append(change.Added, f.Path)
		case state == "nonconforming" && f.State == "conforming":
			change.Fixed = append(change.Fixed, f.Path)
		case state != "nonconforming" && f.State == "nonconforming":
			change.Regressions = append(change.Regressions, f.Path)
		}
		delete(old, f.Path)
	}
	for name := range old {
		change.Removed = append(change.Removed, name)
	}
	slices.Sort(change.Removed)
	return change
}

func (s Snapshot) valid() bool {
	if s.SchemaVersion != 1 || s.Timestamp.IsZero() || len(s.Fingerprint) != 64 || s.Files == nil || s.Violations < 0 {
		return false
	}
	if _, err := hex.DecodeString(s.Fingerprint); err != nil {
		return false
	}
	last := ""
	for _, f := range s.Files {
		if !safeName(f.Path) || f.Path == "." || f.Path <= last {
			return false
		}
		last = f.Path
		switch f.State {
		case "ignored", "no-checks", "conforming", "nonconforming":
		default:
			return false
		}
	}
	return true
}

// The history lock lives inside the dedicated directory. All paths are relative
// to its open handle, including the temporary file and the retention cleanup.
type historyFS struct{ *os.Root }

func (h historyFS) CreateExclusive(name string) error {
	f, err := h.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		_ = h.Remove(name)
		return err
	}
	return nil
}

func (h historyFS) save(ctx context.Context, s Snapshot) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	name := snapshotName(s.Timestamp, data)
	tmp := name + ".tmp"
	f, err := h.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer h.Remove(tmp)
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	// Link publishes a complete record without replacing a colliding file.
	return h.Link(tmp, name)
}

func snapshotName(timestamp time.Time, data []byte) string {
	return fmt.Sprintf("%s%s-%s.json", historyPrefix, timestamp.UTC().Format("20060102T150405.000000000Z"), digest(data))
}

// History reads without creating a directory or a lock. A non-nil result
// requests comparison and persistence for a completed full scan.
func History(ctx context.Context, root string, v *Verification) ([]Snapshot, []string, error) {
	if root == "" {
		root = "."
	}
	r, err := OpenRoot(ctx, root, DefaultLimits)
	if err != nil {
		return nil, nil, err
	}
	defer r.Close()
	project := r.(*rootReader)
	if _, err = r.Lstat(historyDir); errors.Is(err, fs.ErrNotExist) {
		if v == nil {
			return []Snapshot{}, nil, nil
		}
		if _, err = r.Lstat(".archbase"); err != nil {
			return nil, nil, err
		}
		if err = project.root.Mkdir(historyDir, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, nil, err
		}
	}
	info, err := r.Lstat(historyDir)
	if err != nil || !info.IsDir() {
		return nil, nil, ErrBoundary
	}
	dir, err := project.root.OpenRoot(historyDir)
	if err != nil {
		return nil, nil, err
	}
	defer dir.Close()
	opened, err := dir.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		return nil, nil, ErrChanged
	}
	h := historyFS{dir}
	if v != nil {
		// A full history can require revalidating 100 records on a slow disk.
		// Keep the wait bounded even if an interrupted writer left a lock.
		lockCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		unlock, e := filesystem.AcquireWorkspaceLock(lockCtx, ".", h)
		if e != nil {
			return nil, nil, e
		}
		defer unlock()
	}
	entries, err := r.ReadDir(historyDir)
	if err != nil {
		return nil, nil, err
	}
	records := []Snapshot{}
	names := []string{}
	warnings := []string{}
	for _, entry := range entries {
		if err = ctx.Err(); err != nil {
			return nil, nil, err
		}
		name := entry.Name()
		if !strings.HasPrefix(name, historyPrefix) || !strings.HasSuffix(name, ".json") {
			continue
		}
		data, e := r.ReadFile(historyDir + "/" + name)
		var record Snapshot
		if e != nil || json.Unmarshal(data, &record) != nil || !record.valid() || name != snapshotName(record.Timestamp, data) {
			warnings = append(warnings, "Skipped unreadable or invalid history record "+name)
			continue
		}
		records = append(records, record)
		names = append(names, name)
	}
	if v == nil {
		return records, warnings, nil
	}
	if v.State != "complete" || v.Fingerprint == "" {
		return records, warnings, errors.New("history requires a complete verification")
	}
	for i := len(records) - 1; i >= 0; i-- {
		if records[i].Fingerprint == v.Fingerprint {
			v.Evolution = compareSnapshot(records[i], v)
			break
		}
	}
	if len(records) > 0 && records[len(records)-1].Fingerprint != v.Fingerprint {
		warnings = append(warnings, "Verification criteria changed. Only compatible scans can be compared.")
	}
	files := make([]FileResult, 0, len(v.Files))
	for _, file := range v.Files {
		if file.State != "ignored" {
			files = append(files, file)
		}
	}
	snapshot := Snapshot{1, time.Now().UTC(), v.Fingerprint, files, v.Metrics.Violations}
	if !snapshot.valid() {
		return records, warnings, errors.New("history requires a valid complete verification")
	}
	if err = h.save(ctx, snapshot); err != nil {
		return records, warnings, err
	}
	for _, name := range names[:max(0, len(names)+1-historyLimit)] {
		if err = ctx.Err(); err != nil {
			return records, warnings, err
		}
		if err = h.Remove(name); err != nil {
			return records, warnings, err
		}
	}
	return records, warnings, nil
}
