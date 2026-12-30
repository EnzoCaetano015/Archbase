package contracts

import (
	"testing"
	"testing/fstest"
)

func BenchmarkLoadManifestFS(b *testing.B) {
	fsys := fstest.MapFS{"manifest.yaml": &fstest.MapFile{Data: []byte(validManifest)}}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := LoadManifestFS(fsys, "manifest.yaml"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLoadManifestFSParallel(b *testing.B) {
	fsys := fstest.MapFS{"manifest.yaml": &fstest.MapFile{Data: []byte(validManifest)}}
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := LoadManifestFS(fsys, "manifest.yaml"); err != nil {
				b.Error(err)
				return
			}
		}
	})
}
