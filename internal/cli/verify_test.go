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
	if output := run(1, "migrate", "plan"); !strings.Contains(output, "domain/ação.go:2") || !strings.Contains(output, "target current") {
		t.Fatal("missing default current migration plan", output)
	}
	debugJSON := run(1, "verify", "--debug", "--no-history", "--json")
	var debugResult diagnostics.Verification
	if json.Unmarshal([]byte(debugJSON), &debugResult) != nil || debugResult.Debug == nil || debugResult.Debug.Summary.Checks != 1 || len(debugResult.Debug.Rules) != 2 {
		t.Fatal(debugJSON)
	}
	debugHuman := run(1, "verify", "--debug", "--plain", "--no-history")
	if !strings.Contains(debugHuman, "Debug diagnostics:") || !strings.Contains(debugHuman, "Budget:") || !strings.Contains(debugHuman, "Scope:") {
		t.Fatal(debugHuman)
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
	if output := run(1, "migrate", "plan", "--json"); !strings.Contains(output, `"target":"current"`) {
		t.Fatal(output)
	}
	write("domain/invalid.go", []byte("package"))
	if !strings.Contains(run(3, "verify", "--json"), "invalid-go-syntax") {
		t.Fatal("missing partial state")
	}
}

func runDiagnosticCLI(t *testing.T, root string, want int, args ...string) string {
	t.Helper()
	var out, stderr bytes.Buffer
	deps := Dependencies{ResolverFactory: func(context.Context, RegistryOptions) (*registry.Resolver, error) {
		t.Fatal("unexpected registry initialization")
		return nil, nil
	}}
	code := Execute(append([]string{"--project-root", root, "--registry-url", "https://invalid.example"}, args...), &out, &stderr, "dev", deps)
	if code != want || stderr.Len() != 0 || strings.ContainsAny(out.String(), "\x1b\r") {
		t.Fatalf("%v: code=%d want=%d out=%s err=%s", args, code, want, out.String(), stderr.String())
	}
	return out.String()
}

func TestVerifyCLIDebugZeroAndMigrateMissingWorkspace(t *testing.T) {
	t.Setenv("TERM", "dumb")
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
		Pattern:  contracts.ScopePattern{Source: "registry", ID: "next-feature/page@1846"},
		Behavior: contracts.ScopeBehavior{NearestScopeWins: true, AllowLocalCustomization: true},
	}}}
	data, err := contracts.EncodeWorkspace(workspace)
	if err != nil {
		t.Fatal(err)
	}
	write(".archbase/scopes.yaml", data)
	write("app/dashboard/page.tsx", []byte("export default function Page() { return null }\n"))
	human := runDiagnosticCLI(t, root, 0, "verify", "--plain", "--no-history")
	if !strings.Contains(human, "no executable checks") || !strings.Contains(human, "arc verify --debug") {
		t.Fatal(human)
	}
	debugHuman := runDiagnosticCLI(t, root, 0, "verify", "--plain", "--debug", "--no-history")
	if !strings.Contains(debugHuman, "Debug diagnostics:") || !strings.Contains(debugHuman, "(no executable checks)") || !strings.Contains(debugHuman, "Budget:") {
		t.Fatal(debugHuman)
	}
	debugJSON := runDiagnosticCLI(t, root, 0, "verify", "--json", "--debug", "--no-history")
	var verified diagnostics.Verification
	if json.Unmarshal([]byte(debugJSON), &verified) != nil || verified.Debug == nil || verified.Debug.Summary.Checks != 0 || verified.Debug.Zero == nil || verified.Debug.Zero.Reason != "no-executable-checks" {
		t.Fatal(debugJSON)
	}
	planJSON := runDiagnosticCLI(t, root, 0, "migrate", "plan", "--json")
	var plan diagnostics.Migration
	if json.Unmarshal([]byte(planJSON), &plan) != nil || plan.State != "not-applicable" || plan.Target != "current" || len(plan.Steps) != 0 || !strings.Contains(plan.Guidance, "arc verify --debug") {
		t.Fatal(planJSON)
	}
	empty := doctorTempDir(t)
	missingJSON := runDiagnosticCLI(t, empty, 2, "migrate", "plan", "--json")
	var missing diagnostics.Migration
	if json.Unmarshal([]byte(missingJSON), &missing) != nil || missing.State != "error" || missing.Target != "current" || len(missing.Steps) != 0 || len(missing.Errors) != 1 || missing.Errors[0].Code != "missing-workspace" || !strings.Contains(missing.Errors[0].Message, "local project root") {
		t.Fatal(missingJSON)
	}
}
