package mcp

import (
	"context"
	"testing"
)

func BenchmarkSearchPatterns(b *testing.B) {
	service, _ := newTestService(b, b.TempDir())
	if _, err := service.SearchPatterns(context.Background(), SearchPatternsInput{}); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := service.SearchPatterns(context.Background(), SearchPatternsInput{}); err != nil {
			b.Fatal(err)
		}
	}
}
