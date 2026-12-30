package app

import (
	"context"
	"testing"

	"github.com/EnzoCaetano015/Archbase/internal/registry"
	"github.com/EnzoCaetano015/Archbase/internal/workspace"
)

func BenchmarkListPatternNames(b *testing.B) {
	source, err := registry.NewEmbeddedSource()
	if err != nil {
		b.Fatal(err)
	}
	resolver, err := registry.NewResolver(source)
	if err != nil {
		b.Fatal(err)
	}
	operations := New(Dependencies{
		FileSystem: workspace.OSFileSystem{},
		ResolverFactory: func(context.Context, Options) (*registry.Resolver, error) {
			return resolver, nil
		},
	}, Options{})
	request := Request{Action: ListPatterns, WithNames: true}
	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := operations.Run(ctx, request)
		if err != nil || len(result.Names) != len(result.Patterns) {
			b.Fatalf("incomplete catalog: %v", err)
		}
	}
}
