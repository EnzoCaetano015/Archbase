package cli

import (
	"io"
	"testing"
)

func BenchmarkNewRootCommand(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = NewRootCommand("bench")
	}
}

func BenchmarkExecuteVersion(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if code := Execute([]string{"version"}, io.Discard, io.Discard, "bench"); code != 0 {
			b.Fatalf("exit code %d", code)
		}
	}
}

func BenchmarkExecuteRulesList(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if code := Execute([]string{"rules", "list", "--plain"}, io.Discard, io.Discard, "bench"); code != 0 {
			b.Fatalf("exit code %d", code)
		}
	}
}

func BenchmarkUITopView(b *testing.B) {
	m := testUI(b)
	m.resize(120, 32)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.View().Content
	}
}
