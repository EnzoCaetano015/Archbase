package rules

import (
	"context"
	"io/fs"
	"testing"

	registrydata "github.com/EnzoCaetano015/Archbase/registry"
)

func TestEmbeddedLookupOwnsRule(t *testing.T) {
	source, err := NewEmbeddedSource()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	const id RuleID = "architecture/next-modular@1"
	first, err := source.Lookup(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	first.Rule.Content[0] ^= 1
	first.Rule.Definition.Scopes[0].Path = "changed"
	second, err := source.Lookup(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if first.Rule.Content[0] == second.Rule.Content[0] || second.Rule.Definition.Scopes[0].Path == "changed" {
		t.Fatal("lookup modified cached rule")
	}
}

func BenchmarkEmbeddedCatalogCold(b *testing.B) {
	rulesFS, err := fs.Sub(registrydata.FS, "rules")
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := newCatalogSource("official-embedded", rulesFS, true); err != nil {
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
	id, err := ParseRuleID("architecture/next-modular@1")
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := source.Lookup(context.Background(), id); err != nil {
			b.Fatal(err)
		}
	}
}
