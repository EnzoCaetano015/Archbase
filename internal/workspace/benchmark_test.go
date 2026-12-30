package workspace

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/EnzoCaetano015/Archbase/internal/registry"
)

func BenchmarkResolveLocalScope(b *testing.B) {
	source, err := registry.NewEmbeddedSource()
	if err != nil {
		b.Fatal(err)
	}
	resolver, err := registry.NewResolver(source)
	if err != nil {
		b.Fatal(err)
	}
	service, err := NewService(OSFileSystem{}, resolver)
	if err != nil {
		b.Fatal(err)
	}
	root := b.TempDir()
	service = service.WithProjectRoot(root)
	scope := filepath.Join(root, "src", "pages")
	if _, err := service.Add(context.Background(), "next/page@1234", scope); err != nil {
		b.Fatal(err)
	}
	target := filepath.Join(scope, "future.tsx")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := service.Resolve(context.Background(), target); err != nil {
			b.Fatal(err)
		}
	}
}
