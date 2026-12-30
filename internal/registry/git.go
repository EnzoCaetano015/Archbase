package registry

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

type GitSource struct {
	config GitSourceConfig
	name   string
	now    func() time.Time
}

func NewGitSource(config GitSourceConfig) (*GitSource, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return &GitSource{
		config: config,
		name:   "git:" + config.cacheKey()[:12],
		now:    time.Now,
	}, nil
}

func (s *GitSource) Name() string { return s.name }

// CheckoutSnapshot is a validated filesystem view of the configured Git
// registry checkout. Catalog-specific validation remains the caller's job.
type CheckoutSnapshot struct {
	FS      fs.FS
	Stale   bool
	Warning error
}

// CheckoutProvider exposes the shared Git checkout/cache lifecycle to other
// registry catalogs, such as architecture rules.
type CheckoutProvider interface {
	Name() string
	Snapshot(context.Context) (CheckoutSnapshot, error)
}

// Snapshot refreshes the checkout when needed and returns a confined view of
// the configured registry root. A refresh failure may return a stale snapshot;
// callers must fully validate their own catalog before using it.
func (s *GitSource) Snapshot(ctx context.Context) (CheckoutSnapshot, error) {
	refreshErr := s.refresh(ctx)
	if refreshErr != nil && (errors.Is(refreshErr, context.Canceled) || errors.Is(refreshErr, context.DeadlineExceeded)) {
		return CheckoutSnapshot{}, refreshErr
	}
	root := s.config.registryPath()
	info, cacheErr := os.Lstat(root)
	if cacheErr != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		if cacheErr == nil {
			cacheErr = errors.New("cached registry root is not a regular directory")
		}
		if refreshErr != nil {
			return CheckoutSnapshot{}, fmt.Errorf("refresh registry and open cache: %w", errors.Join(refreshErr, cacheErr))
		}
		return CheckoutSnapshot{}, fmt.Errorf("open registry cache %q: %w", root, cacheErr)
	}
	snapshot := CheckoutSnapshot{FS: os.DirFS(root)}
	if refreshErr != nil {
		snapshot.Stale = true
		snapshot.Warning = fmt.Errorf("registry update failed; using validated stale cache: %w", refreshErr)
	}
	return snapshot, nil
}

func (s *GitSource) Lookup(ctx context.Context, id PatternID) (LookupResult, error) {
	catalog, stale, warning, err := s.catalog(ctx)
	if err != nil {
		return LookupResult{}, err
	}
	result, err := catalog.Lookup(ctx, id)
	if err != nil {
		return LookupResult{Stale: stale, Warning: warning}, err
	}
	result.Pattern.Source = s.name
	result.Stale = stale
	result.Warning = warning
	return result, nil
}

func (s *GitSource) List(ctx context.Context) (ListResult, error) {
	catalog, stale, warning, err := s.catalog(ctx)
	if err != nil {
		return ListResult{}, err
	}
	result, err := catalog.List(ctx)
	if err != nil {
		return ListResult{}, err
	}
	result.Stale = stale
	result.Warning = warning
	return result, nil
}

func (s *GitSource) catalog(ctx context.Context) (*catalogSource, bool, error, error) {
	snapshot, err := s.Snapshot(ctx)
	if err != nil {
		return nil, false, nil, err
	}
	catalog, err := newCatalogSource(s.name, snapshot.FS, false)
	if err != nil {
		if snapshot.Stale {
			return nil, false, nil, fmt.Errorf("validate stale registry cache: %w", err)
		}
		return nil, false, nil, err
	}
	return catalog, snapshot.Stale, snapshot.Warning, nil
}
