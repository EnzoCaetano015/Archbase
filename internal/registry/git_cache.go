package registry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	archfs "github.com/EnzoCaetano015/Archbase/internal/filesystem"
)

const (
	cacheLockPollInterval = 25 * time.Millisecond
	cacheLockMaxAge       = 30 * time.Minute
)

var errCacheLockHeld = errors.New("registry cache lock is held")

type gitCacheState struct {
	LastFetch time.Time `json:"lastFetch"`
	Reference string    `json:"reference"`
}

func (s *GitSource) statePath() string {
	return filepath.Join(filepath.Dir(s.config.checkoutPath()), "state.json")
}

func (s *GitSource) readState() (gitCacheState, error) {
	var state gitCacheState
	data, err := os.ReadFile(s.statePath())
	if err != nil {
		return state, err
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return state, err
	}
	return state, nil
}

func (s *GitSource) writeState(state gitCacheState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if err := archfs.WriteFileAtomic(s.statePath(), data, true); err != nil {
		return fmt.Errorf("write registry cache state: %w", err)
	}
	return nil
}

func (s *GitSource) lockPath() string {
	return filepath.Join(s.config.CacheRoot, s.config.cacheKey()+".lock")
}

func (s *GitSource) acquireLock(ctx context.Context) (func(), error) {
	if err := os.MkdirAll(s.config.CacheRoot, 0o700); err != nil {
		return nil, fmt.Errorf("create registry cache root: %w", err)
	}
	lockPath := s.lockPath()
	for {
		lock, err := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			_, _ = fmt.Fprintf(lock, "%d\n", time.Now().UnixNano())
			_ = lock.Close()
			return func() { _ = os.Remove(lockPath) }, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("acquire registry cache lock: %w", err)
		}
		if info, statErr := os.Stat(lockPath); statErr == nil && time.Since(info.ModTime()) > cacheLockMaxAge {
			if removeErr := os.Remove(lockPath); removeErr == nil || errors.Is(removeErr, os.ErrNotExist) {
				continue
			}
		}
		timer := time.NewTimer(cacheLockPollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, fmt.Errorf("%w: %w", errCacheLockHeld, ctx.Err())
		case <-timer.C:
		}
	}
}
