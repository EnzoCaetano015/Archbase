package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
	"github.com/EnzoCaetano015/Archbase/internal/registry"
	"github.com/EnzoCaetano015/Archbase/internal/rules"
	"github.com/EnzoCaetano015/Archbase/internal/workspace"
)

// Both presentations consume these typed results directly.
func TestOperationsWorkspaceFlow(t *testing.T) {
	patternSource, err := registry.NewEmbeddedSource()
	if err != nil {
		t.Fatal(err)
	}
	patterns, err := registry.NewResolver(patternSource)
	if err != nil {
		t.Fatal(err)
	}
	ruleSource, err := rules.NewEmbeddedSource()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	options := Options{ProjectRoot: root}
	operations := New(Dependencies{
		FileSystem:     workspace.OSFileSystem{},
		RuleFileSystem: rules.OSExportFileSystem{},
		ResolverFactory: func(_ context.Context, got Options) (*registry.Resolver, error) {
			if got != options {
				return nil, fmt.Errorf("pattern resolver options = %+v, want %+v", got, options)
			}
			return patterns, nil
		},
		RuleResolverFactory: func(_ context.Context, got Options, resolver *registry.Resolver) (*rules.Resolver, error) {
			if got != options || resolver != patterns {
				return nil, errors.New("rule resolver received different options or pattern resolver")
			}
			return rules.NewResolver(resolver, ruleSource)
		},
	}, Options{}).WithOptions(options).WithProjectRoot(root)
	if operations.Options() != options {
		t.Fatalf("options = %+v, want %+v", operations.Options(), options)
	}

	const patternID = "next/page@1234"
	const localID = "local/pages@1"
	const ruleID = "architecture/next-modular@1"
	scope := filepath.Join(root, "src", "pages")
	target := filepath.Join(scope, "future.tsx")
	cases := []struct {
		name    string
		request Request
		writes  bool
		check   func(Result) bool
	}{
		{"list patterns", Request{Action: ListPatterns, WithNames: true}, false, func(r Result) bool {
			return len(r.Patterns) > 0 && r.Names[patternID] != ""
		}},
		{"inspect pattern", Request{Action: InspectPattern, ID: patternID}, false, func(r Result) bool {
			return r.Pattern != nil && r.Pattern.Bundle.Manifest.ID == patternID
		}},
		{"add pattern", Request{Action: AddPattern, ID: patternID, Path: root}, true, func(r Result) bool {
			return r.Installed != nil
		}},
		{"create pattern", Request{Action: CreatePattern, ID: "pages", Path: scope, From: patternID}, true, func(r Result) bool {
			return r.Installed != nil
		}},
		{"resolve path", Request{Action: ResolvePath, Path: target}, false, func(r Result) bool {
			return r.Resolution != nil && r.Resolution.Pattern.Bundle.Manifest.ID == localID
		}},
		{"inspect local pattern", Request{Action: InspectPattern, ID: target}, false, func(r Result) bool {
			return r.Resolution != nil && r.Pattern != nil && r.Pattern.Bundle.Manifest.ID == localID
		}},
		{"list rules", Request{Action: ListRules, WithNames: true}, false, func(r Result) bool {
			return len(r.Rules) > 0 && r.Names[ruleID] != ""
		}},
		{"inspect rule", Request{Action: InspectRule, ID: ruleID}, false, func(r Result) bool {
			return r.Rule != nil && r.Rule.Definition.ID == ruleID
		}},
		{"export rule", Request{Action: ExportRule, ID: ruleID, Path: root, Format: "agents"}, true, func(r Result) bool {
			return r.Rule != nil && r.Exported != nil
		}},
		{"remove rule", Request{Action: RemoveRule, ID: ruleID, Path: root}, true, func(r Result) bool {
			return r.Removed != nil
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := operations.Run(context.Background(), tc.request)
			if err != nil {
				t.Fatal(err)
			}
			if result.Action != tc.request.Action || result.ID != tc.request.ID || !tc.check(result) {
				t.Fatalf("unexpected result for %s: %+v", tc.request.Action, result)
			}
			if tc.request.Writes() != tc.writes {
				t.Fatalf("Writes() = %t, want %t", tc.request.Writes(), tc.writes)
			}
		})
	}
}

type listingSource struct {
	lookups []registry.PatternID
	warning error
	fail    error
	cancel  context.CancelFunc
}

func (s *listingSource) Name() string { return "fixture" }

func (s *listingSource) List(context.Context) (registry.ListResult, error) {
	return registry.ListResult{Entries: []registry.Entry{{ID: "test/b@1"}, {ID: "test/a@1"}}, Warning: s.warning, Stale: true}, nil
}

func (s *listingSource) Lookup(_ context.Context, id registry.PatternID) (registry.LookupResult, error) {
	s.lookups = append(s.lookups, id)
	if id == "test/b@1" {
		return registry.LookupResult{}, s.fail
	}
	if s.cancel != nil {
		s.cancel()
	}
	var result registry.LookupResult
	result.Pattern.Bundle.Manifest = contracts.Manifest{Name: "First"}
	result.Warning = errors.New("lookup warning")
	return result, nil
}

func TestListPatternNamesPreservesPartialResults(t *testing.T) {
	for _, mode := range []string{"error", "cancel", "without names"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			source := &listingSource{warning: errors.New("list warning")}
			var wantErr error
			var wantIDs []registry.PatternID
			switch mode {
			case "error":
				wantErr = errors.New("lookup failed")
				source.fail = wantErr
				wantIDs = []registry.PatternID{"test/a@1", "test/b@1"}
			case "cancel":
				source.cancel = cancel
				wantErr = context.Canceled
				wantIDs = []registry.PatternID{"test/a@1"}
			}
			ops := New(Dependencies{
				FileSystem: workspace.OSFileSystem{},
				ResolverFactory: func(context.Context, Options) (*registry.Resolver, error) {
					return registry.NewResolver(source)
				},
			}, Options{})
			result, err := ops.Run(ctx, Request{Action: ListPatterns, WithNames: mode != "without names"})
			if !errors.Is(err, wantErr) || !slices.Equal(source.lookups, wantIDs) {
				t.Fatalf("lookups %v, error %v", source.lookups, err)
			}
			if len(result.Patterns) != 2 || result.Patterns[0].ID != "test/a@1" || !slices.Equal(result.Warnings, []error{source.warning}) {
				t.Fatalf("list changed: %+v", result)
			}
			if wantErr != nil && (len(result.Names) != 1 || result.Names["test/a@1"] != "First") {
				t.Fatalf("partial names: %v", result.Names)
			}
			if wantErr == nil && result.Names != nil {
				t.Fatal("unexpected name resolution")
			}
		})
	}
}

func TestOperationsRejectsCancellationAndInvalidFormatBeforeOpeningWorkspace(t *testing.T) {
	operations := New(Dependencies{}, Options{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := operations.Run(ctx, Request{Action: ListPatterns}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run with canceled context = %v", err)
	}
	if _, err := operations.Run(context.Background(), Request{Action: ExportRule, Format: "invalid"}); err == nil {
		t.Fatal("expected invalid export format to fail")
	}
}
