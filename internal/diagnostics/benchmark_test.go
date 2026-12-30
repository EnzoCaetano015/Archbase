package diagnostics

import (
	"context"
	"testing"
)

func BenchmarkVerify(b *testing.B) {
	root := verifyFixture(b, importCheck())
	put(b, root, "internal/domain/bad.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	if result := Verify(context.Background(), root, "bench", VerifyOptions{}); result.ExitCode() != 1 {
		b.Fatalf("unexpected verification: %+v", result)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := Verify(context.Background(), root, "bench", VerifyOptions{})
		if result.ExitCode() != 1 {
			b.Fatalf("unexpected verification: %+v", result)
		}
	}
}
