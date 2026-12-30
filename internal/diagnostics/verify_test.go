package diagnostics

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/EnzoCaetano015/Archbase/internal/contracts"
	"github.com/EnzoCaetano015/Archbase/internal/rules"
	"github.com/EnzoCaetano015/Archbase/schemas"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func verifyFixture(t testing.TB, checks ...contracts.RuleCheck) string {
	t.Helper()
	root, _ := fixture(t)
	rule := contracts.Rule{SchemaVersion: 1, ID: "test/domain@1", Name: "Domain", Version: "1.0.0",
		Scopes: []contracts.RuleScope{{Path: "internal/**", Pattern: "local/custom@1"}},
		Rules:  []string{"Keep storage outside the domain."}, Checks: checks}
	data, err := contracts.EncodeRule(rule)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := contracts.LoadRuleFS(fstest.MapFS{"rule.yaml": {Data: data}}, "rule.yaml")
	if err != nil || !reflect.DeepEqual(rule, loaded) {
		t.Fatalf("rule round trip: %v %+v", err, loaded)
	}
	artifacts, err := rules.Render(rules.Rule{Definition: loaded, Source: "local"}, rules.FormatAgents)
	if err != nil {
		t.Fatal(err)
	}
	put(t, root, artifacts[0].RelativePath, artifacts[0].Content)
	return root
}

func importCheck() contracts.RuleCheck {
	return contracts.RuleCheck{ID: "no-storage", Kind: "go-import", Severity: "high", Files: "internal/domain/**/*.go", Value: "example.com/app/storage"}
}

func TestVerifyContractAndEvidence(t *testing.T) {
	root := verifyFixture(t, importCheck())
	put(t, root, "internal/domain/bad.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	put(t, root, "internal/domain/ok.go", []byte("package domain\n// import \"example.com/app/storage\"\nimport \"example.com/app/storagekit\"\n"))
	put(t, root, "internal/domain/other.ts", []byte("export {}"))
	put(t, root, ".env", []byte("DO_NOT_READ"))
	put(t, root, "vendor/secret.go", []byte("DO_NOT_READ"))
	before := hashTree(t, root)
	ctx := context.Background()
	v := Verify(ctx, root, "dev", VerifyOptions{})
	if v.ExitCode() != 1 || len(v.Findings) != 1 || v.Metrics.Evaluated != 2 || *v.Metrics.Coverage != 200.0/3 || *v.Metrics.Conformity != 50 {
		t.Fatalf("%+v", v)
	}
	f := v.Findings[0]
	if f.Evidence.Line != 2 || f.RuleID != "test/domain@1" || f.Evidence.SHA256 != digest([]byte("package domain\nimport _ \"example.com/app/storage\"\n")) {
		t.Fatal(f)
	}
	one := Verify(ctx, root, "dev", VerifyOptions{File: "internal/domain/bad.go"})
	plan, code := Plan(ctx, root, "dev", "current")
	if code != 1 || len(plan.Steps) != 1 || plan.Steps[0].Finding != f || !reflect.DeepEqual(one.Findings, v.Findings) {
		t.Fatal(plan, one)
	}
	if !reflect.DeepEqual(before, hashTree(t, root)) || !reflect.DeepEqual(v, Verify(ctx, root, "dev", VerifyOptions{})) {
		t.Fatal("changed project or nondeterministic result")
	}
	checkVerifySchema(t, v, plan, one, Verify(ctx, root, "dev", VerifyOptions{File: "../escape"}), Verify(ctx, tempDir(t), "dev", VerifyOptions{}), []Snapshot{})
}

func TestVerifySchema(t *testing.T) {
	v := newVerification("dev")
	v.finish()
	plan, _ := Plan(context.Background(), ".", "dev", "")
	checkVerifySchema(t, v, plan, []Snapshot{})
}

func checkVerifySchema(t *testing.T, results ...any) {
	t.Helper()
	raw, err := schemas.FS.ReadFile("verify-result.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	var schema any
	if err = json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	if err = compiler.AddResource("verify.json", schema); err != nil {
		t.Fatal(err)
	}
	compiled, err := compiler.Compile("verify.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, result := range results {
		data, err := json.Marshal(result)
		if err != nil || strings.Contains(string(data), "DO_NOT_READ") {
			t.Fatal(string(data), err)
		}
		var doc any
		if err = json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		if err = compiled.Validate(doc); err != nil {
			t.Fatal(err)
		}
	}
}

func TestVerifyPartialAndStructuralChecks(t *testing.T) {
	check := importCheck()
	check.Files = "internal/**"
	root := verifyFixture(t, check,
		contracts.RuleCheck{ID: "name", Kind: "name", Severity: "medium", Files: "internal/**", Value: "*.go"},
		contracts.RuleCheck{ID: "location", Kind: "path", Severity: "low", Files: "internal/**", Value: "internal/domain/**"},
		contracts.RuleCheck{ID: "presence", Kind: "required-file", Severity: "low", Files: "internal/**", Value: "go.mod"})
	put(t, root, "internal/other.ts", []byte("export {}"))
	put(t, root, "internal/domain/error.go", []byte("package domain\nimport ("))
	v := Verify(context.Background(), root, "dev", VerifyOptions{})
	if v.ExitCode() != 3 || len(v.Findings) != 4 || len(v.Unassessed) != 2 || v.Metrics.Conformity != nil || v.Metrics.Unevaluated != 2 {
		t.Fatal(v)
	}
	checkVerifySchema(t, v)
	put(t, root, "go.mod", []byte("module example.com/app"))
	v = Verify(context.Background(), root, "dev", VerifyOptions{Ignore: []string{"**/*.ts"}})
	if len(v.Findings) != 0 || v.ExitCode() != 3 {
		t.Fatal(v)
	}
}

func TestVerifyBoundaries(t *testing.T) {
	ctx := context.Background()
	root := verifyFixture(t, importCheck())
	put(t, root, "internal/domain/demo.go", []byte("package demo"))
	put(t, root, "internal/domain/.env.go", []byte("private"))
	put(t, root, "internal/domain/blob.go", []byte{0, 1, 2})
	put(t, root, "internal/domain/file.exe", []byte("private"))
	v := Verify(ctx, root, "dev", VerifyOptions{Options: Options{Open: func(ctx context.Context, p string, l Limits) (Reader, error) {
		r, err := OpenRoot(ctx, p, l)
		if err != nil {
			return nil, err
		}
		r.(*rootReader).beforeOpen = func(name string) {
			if excluded(name) || strings.HasSuffix(name, ".exe") {
				t.Fatalf("opened excluded file %q", name)
			}
		}
		return r, nil
	}}})
	if v.ExitCode() != 0 || v.Metrics.Ignored != 3 {
		t.Fatal(v)
	}
	for _, opts := range []VerifyOptions{{File: "../demo.go"}, {File: "C:/demo.go"}, {Include: []string{"../**"}}, {File: "internal"}} {
		if result := Verify(ctx, root, "dev", opts); result.ExitCode() != 2 {
			t.Fatal(result)
		}
	}
	limited := Verify(ctx, root, "dev", VerifyOptions{Options: Options{Limits: Limits{Files: 1, FileBytes: 1024, TotalBytes: 1024}}})
	if limited.ExitCode() != 3 {
		t.Fatal(limited)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if result := Verify(cancelled, root, "dev", VerifyOptions{}); result.ExitCode() != 130 {
		t.Fatal(result)
	}
	if err := os.Remove(filepath.Join(root, ".archbase", "patterns", "custom", "Example", "Example.tsx.md")); err != nil {
		t.Fatal(err)
	}
	if result := Verify(ctx, root, "dev", VerifyOptions{}); result.ExitCode() != 2 {
		t.Fatal(result)
	}
}

func TestVerifyProseAndTarget(t *testing.T) {
	ctx := context.Background()
	root := verifyFixture(t)
	put(t, root, "internal/domain/file.go", []byte("package domain\nimport _ \"example.com/app/storage\""))
	if v := Verify(ctx, root, "dev", VerifyOptions{}); v.State != "not-applicable" || v.Metrics.Conformity != nil {
		t.Fatal(v)
	}
	target := verifyFixture(t, importCheck())
	plan, code := Plan(ctx, root, "dev", target)
	if code != 1 || plan.Target != "local" || len(plan.Steps) != 1 || plan.Steps[0].Category != "review" {
		t.Fatal(plan)
	}
	if plan, code = Plan(ctx, root, "dev", ""); code != 0 || plan.Target != "current" || len(plan.Steps) != 0 || !strings.Contains(plan.Guidance, "arc verify --debug") {
		t.Fatal(plan)
	}
}

func TestVerifyInvalidChildAndLocalPrecedence(t *testing.T) {
	root := verifyFixture(t, importCheck())
	put(t, root, "internal/domain/main.go", []byte("package domain\nimport _ \"example.com/app/storage\""))
	index, err := contracts.LoadWorkspaceFS(os.DirFS(root), ".archbase/scopes.yaml")
	if err != nil {
		t.Fatal(err)
	}
	child := index.Scopes[0]
	child.Scope.Path = "internal/domain"
	child.Pattern = contracts.ScopePattern{Source: "registry", ID: "next/page@1234"}
	child.Origin = nil
	index.Scopes = append(index.Scopes, child)
	save(t, root, index)
	v := Verify(context.Background(), root, "dev", VerifyOptions{})
	if v.State != "not-applicable" || len(v.Findings) != 0 {
		t.Fatal(v)
	}
	index.Scopes[1].Pattern = contracts.ScopePattern{Source: "local", ID: "local/custom@1", Root: "patterns/missing"}
	save(t, root, index)
	v = Verify(context.Background(), root, "dev", VerifyOptions{File: "internal/domain/main.go"})
	if v.ExitCode() != 2 || len(v.Findings) != 0 {
		t.Fatal(v)
	}
}

func TestVerifyPermissionFailure(t *testing.T) {
	root := verifyFixture(t, importCheck())
	put(t, root, "internal/domain/a.go", []byte("package domain"))
	result := Verify(context.Background(), root, "dev", VerifyOptions{Options: Options{Open: func(ctx context.Context, p string, l Limits) (Reader, error) {
		r, err := OpenRoot(ctx, p, l)
		return deniedReader{r, "internal/domain/a.go"}, err
	}}})
	if result.ExitCode() != 3 || len(result.Unassessed) != 1 || result.Unassessed[0].Reason != "permission-denied" {
		t.Fatal(result)
	}
	if zero := result.ZeroDiagnostic(); zero == nil || zero.Reason != "read-failures" || result.Debug != nil {
		t.Fatal(result.ZeroDiagnostic(), result.Debug)
	}
}

func TestNextFeatureNoExecutableChecks(t *testing.T) {
	ctx := context.Background()
	root := tempDir(t)
	workspace := contracts.Workspace{SchemaVersion: 1, Scopes: []contracts.Scope{{
		SchemaVersion: 1, Scope: contracts.ScopeSelector{Path: "."},
		Pattern:  contracts.ScopePattern{Source: "registry", ID: "next-feature/page@1846"},
		Behavior: contracts.ScopeBehavior{NearestScopeWins: true, AllowLocalCustomization: true},
	}}}
	save(t, root, workspace)
	put(t, root, "app/dashboard/page.tsx", []byte("export default function Page() { return null }\n"))
	put(t, root, "app/dashboard/route.ts", []byte("export function GET() {}\n"))
	v := Verify(ctx, root, "dev", VerifyOptions{Debug: true})
	if v.State != "not-applicable" || v.ExitCode() != 0 || v.Metrics.Evaluated != 0 || len(v.Findings) != 0 {
		t.Fatal(v)
	}
	zero := v.ZeroDiagnostic()
	if zero == nil || zero.Reason != "no-executable-checks" || !strings.Contains(zero.Message, "no executable checks") {
		t.Fatal(zero)
	}
	if v.Debug == nil || v.Debug.Summary.Rules != 1 || v.Debug.Summary.Checks != 0 || len(v.Debug.Rules) != 1 || len(v.Debug.Rules[0].Checks) != 0 || !strings.Contains(v.Debug.Rules[0].ID, "next-feature-app-router") {
		t.Fatal(v.Debug)
	}
	for _, file := range v.Files {
		if strings.ContainsAny(file.Path, "\\:") {
			t.Fatalf("unnormalized path %q", file.Path)
		}
	}
	plan, code := Plan(ctx, root, "dev", "")
	if code != 0 || plan.State != "not-applicable" || plan.Target != "current" || len(plan.Steps) != 0 || !strings.Contains(plan.Guidance, zero.Message) || !strings.Contains(plan.Guidance, "arc verify --debug") {
		t.Fatal(plan, code)
	}
	checkVerifySchema(t, v, plan)
}

func TestVerifyDebugDiagnostics(t *testing.T) {
	ctx := context.Background()
	root := verifyFixture(t, importCheck())
	put(t, root, "internal/domain/bad.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	put(t, root, "internal/domain/ok.go", []byte("package domain\n// SOURCE_SECRET\n"))
	put(t, root, "internal/domain/readme.txt", []byte("readme"))
	put(t, root, "other.txt", []byte("other"))
	put(t, root, ".env", []byte("DO_NOT_READ"))
	put(t, root, ".gitignore", []byte("internal/domain/generated.go\n"))
	put(t, root, "internal/domain/generated.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	v := Verify(ctx, root, "dev", VerifyOptions{Debug: true})
	if v.ExitCode() != 1 || v.Debug == nil || len(v.Findings) != 1 {
		t.Fatal(v)
	}
	d := v.Debug
	if d.Summary.Rules != 2 || d.Summary.Checks != 1 || d.Summary.ScopedFiles == 0 || d.Summary.RuleMatchedFiles == 0 || d.Summary.CheckMatchedFiles != 2 {
		t.Fatal(d.Summary)
	}
	var checked *DebugRule
	for i := range d.Rules {
		if d.Rules[i].ID == "test/domain@1" {
			checked = &d.Rules[i]
		}
	}
	if checked == nil || len(checked.Checks) != 1 || checked.Checks[0].Matched != 2 || checked.Checks[0].Files != importCheck().Files {
		t.Fatal(d.Rules)
	}
	if len(d.Scopes) != 1 || d.Scopes[0].Path != "." || d.Scopes[0].Files == 0 {
		t.Fatal(d.Scopes)
	}
	if len(d.Filters.GitIgnore) != 1 || d.Filters.GitIgnore[0] != "internal/domain/generated.go" || len(d.Filters.ProjectIgnore) != 0 {
		t.Fatal(d.Filters)
	}
	exclusions := map[string]DebugExclusion{}
	for _, exclusion := range d.Exclusions {
		exclusions[exclusion.Reason] = exclusion
	}
	if exclusions["gitignore"].Count != 1 || !reflect.DeepEqual(exclusions["gitignore"].Samples, []string{"internal/domain/generated.go"}) {
		t.Fatal(exclusions["gitignore"])
	}
	if exclusions["sensitive-path"].Count != 1 || len(exclusions["sensitive-path"].Samples) != 0 {
		t.Fatal(exclusions["sensitive-path"])
	}
	if exclusions["metadata-path"].Count == 0 {
		t.Fatal(exclusions)
	}
	reasons := map[string]DebugFile{}
	for _, file := range d.Files {
		reasons[file.Path] = file
	}
	for path, want := range map[string]struct{ state, reason string }{
		"internal/domain/bad.go":       {"nonconforming", "matched-check"},
		"internal/domain/ok.go":        {"conforming", "matched-check"},
		"internal/domain/readme.txt":   {"no-checks", "no-matching-check"},
		"other.txt":                    {"no-checks", "no-applicable-rule"},
		"internal/domain/generated.go": {"ignored", "gitignore"},
	} {
		if got := reasons[path]; got.State != want.state || got.Reason != want.reason {
			t.Fatalf("%s: got %+v want %v", path, got, want)
		}
	}
	if d.Budget.Limits.Entries != DefaultLimits.Entries || d.Budget.Limits.Files != DefaultLimits.Files || d.Budget.Used.Entries == 0 || d.Budget.Used.FilesRead == 0 || d.Budget.Exhausted {
		t.Fatal(d.Budget)
	}
	raw, err := json.Marshal(v)
	if err != nil || strings.Contains(string(raw), "SOURCE_SECRET") || strings.Contains(string(raw), "DO_NOT_READ") {
		t.Fatal(string(raw), err)
	}
	checkVerifySchema(t, v)

	for i := 0; i < 25; i++ {
		put(t, root, fmt.Sprintf("extra/f%02d.txt", i), []byte("extra"))
	}
	limited := Verify(ctx, root, "dev", VerifyOptions{Debug: true})
	if limited.Debug == nil || !limited.Debug.Truncated || len(limited.Debug.Files) > debugSampleLimit {
		t.Fatal(limited.Debug)
	}
	checkVerifySchema(t, limited)
}

func TestVerifyZeroDiagnostics(t *testing.T) {
	ctx := context.Background()
	t.Run("no-scopes", func(t *testing.T) {
		root := tempDir(t)
		put(t, root, "file.go", []byte("package example\n"))
		v := Verify(ctx, root, "dev", VerifyOptions{})
		if zero := v.ZeroDiagnostic(); zero == nil || zero.Reason != "no-scopes" {
			t.Fatal(zero)
		}
	})
	t.Run("no-files", func(t *testing.T) {
		root := verifyFixture(t, importCheck())
		v := Verify(ctx, root, "dev", VerifyOptions{})
		if zero := v.ZeroDiagnostic(); zero == nil || zero.Reason != "no-files" {
			t.Fatal(zero)
		}
	})
	t.Run("all-excluded", func(t *testing.T) {
		root := verifyFixture(t, importCheck())
		put(t, root, "internal/domain/ok.go", []byte("package domain\n"))
		v := Verify(ctx, root, "dev", VerifyOptions{Include: []string{"nothing/**"}})
		if zero := v.ZeroDiagnostic(); zero == nil || zero.Reason != "all-excluded" {
			t.Fatal(zero)
		}
	})
	t.Run("no-applicable-checks", func(t *testing.T) {
		root := verifyFixture(t, importCheck())
		put(t, root, "src/ok.go", []byte("package src\n"))
		v := Verify(ctx, root, "dev", VerifyOptions{})
		if zero := v.ZeroDiagnostic(); zero == nil || zero.Reason != "no-applicable-checks" {
			t.Fatal(zero)
		}
	})
	t.Run("no-matching-files", func(t *testing.T) {
		root := verifyFixture(t, importCheck())
		put(t, root, "internal/domain/ok.txt", []byte("text"))
		v := Verify(ctx, root, "dev", VerifyOptions{})
		if zero := v.ZeroDiagnostic(); zero == nil || zero.Reason != "no-matching-files" {
			t.Fatal(zero)
		}
	})
}

func TestVerifyIgnoreSourcesAndExplicitExceptions(t *testing.T) {
	ctx := context.Background()
	root := verifyFixture(t, importCheck())
	put(t, root, "internal/domain/ok.go", []byte("package domain\n"))
	put(t, root, ".gitignore", []byte("*.generated.go\n!internal/domain/keep.generated.go\ninternal/domain/nested-ignore/\n"))
	put(t, root, ".archbaseignore", []byte("internal/domain/project-skip.go\n"))
	put(t, root, "internal/domain/.gitignore", []byte("nested-skip.go\n"))
	put(t, root, "internal/domain/skip.generated.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	put(t, root, "internal/domain/keep.generated.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	put(t, root, "internal/domain/nested-skip.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	put(t, root, "internal/domain/project-skip.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	put(t, root, "internal/domain/nested-ignore/ignored.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	ignoredDirs := []string{".serena-local", "node_modules", "node_modules/pkg", ".next", ".turbo", ".venv", "dist", "build", "coverage", "playwright-report", "test-results", "internal/domain/node_modules/pkg"}
	for _, dir := range ignoredDirs {
		put(t, root, dir+"/ignored.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	}
	var opened []string
	v := Verify(ctx, root, "dev", VerifyOptions{Debug: true, Options: Options{Open: func(ctx context.Context, p string, l Limits) (Reader, error) {
		r, err := OpenRoot(ctx, p, l)
		if err != nil {
			return nil, err
		}
		r.(*rootReader).beforeOpen = func(name string) { opened = append(opened, name) }
		return r, nil
	}}})
	if v.ExitCode() != 1 || len(v.Findings) != 1 || v.Findings[0].Evidence.Path != "internal/domain/keep.generated.go" {
		t.Fatal(v.Findings, v)
	}
	for _, name := range opened {
		for _, excludedName := range []string{"skip.generated.go", "nested-skip.go", "project-skip.go", "nested-ignore", "node_modules", ".serena-local", ".next", ".turbo", ".venv", "/dist/", "/build/", "/coverage/", "playwright-report", "test-results"} {
			if strings.Contains(name, excludedName) {
				t.Fatalf("read excluded path %q via %q", name, excludedName)
			}
		}
	}
	if v.Debug == nil {
		t.Fatal("missing debug report")
	}
	exclusions := map[string]DebugExclusion{}
	for _, exclusion := range v.Debug.Exclusions {
		exclusions[exclusion.Reason] = exclusion
	}
	for _, reason := range []string{"gitignore", "project-ignore", "default-ignored"} {
		if exclusions[reason].Count == 0 || len(exclusions[reason].Samples) == 0 {
			t.Fatalf("missing exclusion %s: %+v", reason, exclusions)
		}
	}
	if v.Debug.Budget.Exhausted {
		t.Fatal(v.Debug.Budget)
	}
	checkVerifySchema(t, v)

	root2 := verifyFixture(t, importCheck())
	put(t, root2, "internal/domain/ok.go", []byte("package domain\n"))
	put(t, root2, "internal/domain/node_modules/pkg/keep.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	put(t, root2, "internal/domain/gitkeep.go", []byte("package domain\nimport _ \"example.com/app/storage\"\n"))
	put(t, root2, ".gitignore", []byte("internal/domain/gitkeep.go\n"))
	plain := Verify(ctx, root2, "dev", VerifyOptions{})
	if plain.ExitCode() != 0 || len(plain.Findings) != 0 {
		t.Fatal(plain)
	}
	explicit := Verify(ctx, root2, "dev", VerifyOptions{Include: []string{
		"internal/domain/ok.go", "internal/domain/node_modules/pkg/keep.go", "internal/domain/gitkeep.go",
	}})
	if explicit.ExitCode() != 1 || len(explicit.Findings) != 2 {
		t.Fatal(explicit)
	}
	found := map[string]bool{}
	for _, finding := range explicit.Findings {
		found[finding.Evidence.Path] = true
	}
	if !found["internal/domain/node_modules/pkg/keep.go"] || !found["internal/domain/gitkeep.go"] {
		t.Fatal(found)
	}
}

func TestVerifyPrunesBulkyIgnoredDirectories(t *testing.T) {
	ctx := context.Background()
	root := verifyFixture(t, importCheck())
	put(t, root, "internal/domain/ok.go", []byte("package domain\n"))
	for i := 0; i < 250; i++ {
		put(t, root, fmt.Sprintf(".venv/lib/pkg%03d/module.go", i), []byte("package module\nimport _ \"example.com/app/storage\"\n"))
	}
	limits := DefaultLimits
	limits.Files = 100
	limits.Entries = 150
	v := Verify(ctx, root, "dev", VerifyOptions{Debug: true, Options: Options{Limits: limits}})
	if v.ExitCode() != 0 || v.State != "complete" || len(v.Findings) != 0 || v.Debug == nil || v.Debug.Budget.Exhausted || v.Debug.Budget.Used.Entries >= limits.Entries {
		t.Fatal(v, v.Debug)
	}
	checkVerifySchema(t, v)
}

func TestVerifyDebugTruncation(t *testing.T) {
	ctx := context.Background()
	root := verifyFixture(t, importCheck())
	var ignore strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&ignore, "ignored-%02d.tmp\n", i)
	}
	put(t, root, ".gitignore", []byte(ignore.String()))
	for i := 0; i < 25; i++ {
		put(t, root, fmt.Sprintf("internal/domain/f%02d.go", i), []byte("package domain\n"))
	}
	v := Verify(ctx, root, "dev", VerifyOptions{Debug: true})
	if v.Debug == nil || !v.Debug.Truncated || len(v.Debug.Files) > debugSampleLimit || len(v.Debug.Filters.GitIgnore) > debugPatternLimit {
		t.Fatal(v.Debug)
	}
	checkVerifySchema(t, v)
}

func TestMigrateDefaultWorkspaceDiagnostics(t *testing.T) {
	root := tempDir(t)
	plan, code := Plan(context.Background(), root, "dev", "")
	if code != 2 || plan.State != "error" || plan.Target != "current" || len(plan.Steps) != 0 || len(plan.Errors) != 1 || plan.Errors[0].Code != "missing-workspace" || !strings.Contains(plan.Errors[0].Message, "local project root") {
		t.Fatal(plan, code)
	}
	checkVerifySchema(t, plan)
}

func TestVerifyMetrics(t *testing.T) {
	files := []FileResult{{"a", "conforming"}, {"b", "conforming"}, {"c", "conforming"}, {"d", "conforming"}, {"e", "nonconforming"}, {"f", "unevaluated"}, {"g", "no-checks"}, {"h", "no-checks"}, {"i", "no-checks"}, {"j", "no-checks"}, {"k", "ignored"}}
	m := measure(files, nil)
	if m.Eligible != 6 || m.Evaluated != 5 || *m.Coverage != 50 || *m.Conformity != 80 {
		t.Fatal(m)
	}
	if empty := measure(nil, nil); empty.Coverage != nil || empty.Conformity != nil {
		t.Fatal(empty)
	}
}

func TestVerifyChecksLocalBundleBeforeOriginAndRules(t *testing.T) {
	root, index := fixture(t)
	index.Scopes[0].Origin.Version = "99.0.0"
	save(t, root, index)
	put(t, root, ".archbase/rules/broken.md", []byte("invalid rule"))
	result := Verify(context.Background(), root, "dev", VerifyOptions{})
	if len(result.Unassessed) != 1 || result.Unassessed[0].Reason != "version-unavailable-offline" || len(result.Errors) != 0 {
		t.Fatalf("expected origin failure before managed rules: %+v", result)
	}
	if err := os.Remove(filepath.Join(root, ".archbase/patterns/custom/manifest.yaml")); err != nil {
		t.Fatal(err)
	}
	result = Verify(context.Background(), root, "dev", VerifyOptions{})
	if len(result.Errors) != 1 || result.Errors[0].Path != ".archbase/patterns/custom/manifest.yaml" || len(result.Unassessed) != 0 {
		t.Fatalf("expected local failure before origin lookup: %+v", result)
	}
}
