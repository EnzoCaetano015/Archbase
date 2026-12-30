package registry

import (
	"context"
	"testing"

	registrydata "github.com/EnzoCaetano015/Archbase/registry"
)

func BenchmarkEmbeddedCatalogCold(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := newCatalogSource("official-embedded", registrydata.FS, true); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGitCacheHit(b *testing.B) {
	root, _, _ := createGitRegistry(b, "example")
	source := newTestGitSource(b, root, "main", b.TempDir())
	ctx := context.Background()
	if _, err := source.List(ctx); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := source.List(ctx); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewEmbeddedSource(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := NewEmbeddedSource(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEmbeddedSourceList(b *testing.B) {
	source, err := NewEmbeddedSource()
	if err != nil {
		b.Fatal(err)
	}
	if _, err := source.List(context.Background()); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := source.List(context.Background()); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEmbeddedSourceLookup(b *testing.B) {
	source, err := NewEmbeddedSource()
	if err != nil {
		b.Fatal(err)
	}
	id, err := ParsePatternID("next/page@1234")
	if err != nil {
		b.Fatal(err)
	}
	if _, err := source.Lookup(context.Background(), id); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := source.Lookup(context.Background(), id); err != nil {
			b.Fatal(err)
		}
	}
}
