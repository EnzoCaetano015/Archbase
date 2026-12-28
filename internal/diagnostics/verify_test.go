package diagnostics

import (
	"context"
	"encoding/json"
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

func verifyFixture(t *testing.T, checks ...contracts.RuleCheck) string {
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
	if code != 1 || len(plan.Steps) != 1 || plan.Steps[0].Category != "review" {
		t.Fatal(plan)
	}
	if plan, code = Plan(ctx, root, "dev", ""); code != 2 || len(plan.Steps) != 0 {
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
