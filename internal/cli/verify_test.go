package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
	"github.com/EnzoCaetano015/Archbase/internal/diagnostics"
	"github.com/EnzoCaetano015/Archbase/internal/registry"
	"github.com/EnzoCaetano015/Archbase/internal/rules"
)

func TestVerifyCLI(t *testing.T) {
	root := doctorTempDir(t)
	write := func(name string, data []byte) {
		t.Helper()
		full := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	workspace := contracts.Workspace{SchemaVersion: 1, Scopes: []contracts.Scope{{
		SchemaVersion: 1, Scope: contracts.ScopeSelector{Path: "."},
		Pattern:  contracts.ScopePattern{Source: "registry", ID: "next/page@1234"},
		Behavior: contracts.ScopeBehavior{NearestScopeWins: true, AllowLocalCustomization: true},
	}}}
	data, err := contracts.EncodeWorkspace(workspace)
	if err != nil {
		t.Fatal(err)
	}
	write(".archbase/scopes.yaml", data)
	rule := contracts.Rule{SchemaVersion: 1, ID: "test/cli@1", Version: "1.0.0", Name: "CLI",
		Scopes: []contracts.RuleScope{{Path: "**", Pattern: "next/page@1234"}}, Rules: []string{"Keep the domain independent."},
		Checks: []contracts.RuleCheck{{ID: "storage", Kind: "go-import", Severity: "high", Files: "**/*.go", Value: "example.com/storage"}}}
	artifacts, err := rules.Render(rules.Rule{Definition: rule}, rules.FormatAgents)
	if err != nil {
		t.Fatal(err)
	}
	write(artifacts[0].RelativePath, artifacts[0].Content)
	write("domain/ação.go", []byte("package domain\nimport _ \"example.com/storage\"\n"))
	run := func(want int, args ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		deps := Dependencies{ResolverFactory: func(context.Context, RegistryOptions) (*registry.Resolver, error) {
			t.Fatal("unexpected registry initialization")
			return nil, nil
		}}
		code := Execute(append([]string{"--project-root", root, "--registry-url", "https://invalid.example"}, args...), &out, &stderr, "dev", deps)
		if code != want || stderr.Len() != 0 || strings.ContainsAny(out.String(), "\x1b\r") {
			t.Fatalf("%v code=%d out=%s err=%s", args, code, out.String(), stderr.String())
		}
		return out.String()
	}
	t.Setenv("TERM", "dumb")
	first := run(1, "verify", "--no-history", "--json")
	var result diagnostics.Verification
	if json.Unmarshal([]byte(first), &result) != nil || len(result.Findings) != 1 || strings.Contains(first, root) {
		t.Fatal(first)
	}
	if !strings.Contains(run(1, "verify", "--list", "--no-history"), "domain/ação.go:2") {
		t.Fatal("missing evidence")
	}
	if !strings.Contains(run(1, "verify", "--file", "domain/ação.go"), "domain/ação.go:2") {
		t.Fatal("missing file evidence")
	}
	if !strings.Contains(run(1, "migrate", "plan", "--target", "current"), "domain/ação.go:2") {
		t.Fatal("missing migration evidence")
	}
	if _, err = os.Stat(filepath.Join(root, ".archbase", ".verify")); !os.IsNotExist(err) {
		t.Fatal("unexpected history")
	}
	if got := run(1, "verify", "--json"); got != first {
		t.Fatal(got)
	}
	if !strings.Contains(run(1, "verify", "--plain"), "0.00%") {
		t.Fatal("missing conformity")
	}
	var records []diagnostics.Snapshot
	if err = json.Unmarshal([]byte(run(0, "verify", "--history", "--json")), &records); err != nil || len(records) != 2 {
		t.Fatal(err, records)
	}
	run(2, "verify", "--file", "../other.go", "--json")
	run(2, "migrate", "plan", "--json")
	write("domain/invalid.go", []byte("package"))
	if !strings.Contains(run(3, "verify", "--json"), "invalid-go-syntax") {
		t.Fatal("missing partial state")
	}
}
