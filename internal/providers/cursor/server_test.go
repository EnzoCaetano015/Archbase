package cursor

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/EnzoCaetano015/Archbase/internal/diagnostics"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func project(t *testing.T) *Project {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p, err := New(t.Context(), root, "test")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func connect(t *testing.T, p *Project, options *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	server, err := p.Server(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a, b := mcp.NewInMemoryTransports()
	session, err := server.Connect(t.Context(), a, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "Cursor", Version: "test"}, options)
	connection, err := client.Connect(t.Context(), b, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	return connection
}

func call(t *testing.T, c *mcp.ClientSession, name string, input any, wantError bool) *mcp.CallToolResult {
	t.Helper()
	result, err := c.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: input})
	if err != nil || result.IsError != wantError {
		if result != nil && len(result.Content) > 0 {
			t.Logf("%+v", result.Content[0])
		}
		t.Fatalf("%s: result=%+v err=%v", name, result, err)
	}
	if wantError {
		if result.StructuredContent != nil || len(result.Content) != 1 {
			t.Fatalf("invalid error response: %+v", result)
		}
		message, ok := result.Content[0].(*mcp.TextContent)
		var diagnostic map[string]string
		if !ok || json.Unmarshal([]byte(message.Text), &diagnostic) != nil || diagnostic["code"] == "" || diagnostic["message"] == "" {
			t.Fatalf("missing diagnostic: %+v", result.Content)
		}
	}
	return result
}

func review(t *testing.T, c *mcp.ClientSession, op operation) applyInput {
	t.Helper()
	r := call(t, c, "preview_change", op, false)
	data, err := json.Marshal(r.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var value preview
	if err = json.Unmarshal(data, &value); err != nil || value.ID == "" || len(value.Changes) == 0 {
		t.Fatal(string(data), err)
	}
	return applyInput{value.ID}
}

func write(t *testing.T, root, name, value string) {
	t.Helper()
	file := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(value), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestPluginRejectsDifferentWorkspace(t *testing.T) {
	t.Setenv("ARCHBASE_WATCH", "0")
	p := project(t)
	p.plugin = true
	client := connect(t, p, nil)
	write(t, p.root, "source.go", "package old")
	args := map[string]any{"action": "correct", "file": "source.go", "before": "old", "after": "new"}
	call(t, client, "preview_change", args, true)
	args["_archbaseWorkspace"] = t.TempDir()
	call(t, client, "list_project_scopes", map[string]any{"_archbaseWorkspace": args["_archbaseWorkspace"]}, true)
	call(t, client, "preview_change", args, true)
	args["_archbaseWorkspace"] = p.root
	call(t, client, "preview_change", args, false)
}

func TestCursorInvalidCallKeepsSessionOpen(t *testing.T) {
	t.Setenv("ARCHBASE_WATCH", "0")
	client := connect(t, project(t), nil)
	_, err := client.CallTool(t.Context(), &mcp.CallToolParams{
		Name: "unknown_tool", Arguments: map[string]any{},
	})
	if err == nil {
		t.Fatal("unknown tool was accepted")
	}
	call(t, client, "architecture_catalog", map[string]any{}, false)
	selected := call(t, client, "architecture_catalog", map[string]any{"ruleId": "architecture/next-modular@1"}, false)
	if !strings.Contains(selected.Content[0].(*mcp.TextContent).Text, "schemaVersion: 1") {
		t.Fatal("expected readable YAML in the selected rule")
	}
}

func TestCursorApproval(t *testing.T) {
	t.Setenv("ARCHBASE_WATCH", "0")
	for _, mode := range []string{"unsupported", "decline", "cancel", "unexpected-fields", "stale", "approve"} {
		t.Run(mode, func(t *testing.T) {
			p := project(t)
			write(t, p.root, "source.go", "package old")
			var options *mcp.ClientOptions
			if mode != "unsupported" {
				options = &mcp.ClientOptions{ElicitationHandler: func(ctx context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
					if !strings.Contains(req.Params.Message, p.root) {
						t.Error("missing project root")
					}
					schema, _ := req.Params.RequestedSchema.(map[string]any)
					fields, ok := schema["properties"].(map[string]any)
					if !ok || len(fields) != 0 {
						t.Error("confirmation must have no input fields")
					}
					switch mode {
					case "unexpected-fields":
						return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"approve": true}}, nil
					case "decline", "cancel":
						return &mcp.ElicitResult{Action: mode}, nil
					case "stale":
						write(t, p.root, "source.go", "package newer")
					}
					return &mcp.ElicitResult{Action: "accept", Content: map[string]any{}}, nil
				}}
			}
			c := connect(t, p, options)
			id := review(t, c, operation{Action: "correct", File: "source.go", Before: "old", After: "new"})
			call(t, c, "apply_change", id, mode != "approve")
			call(t, c, "apply_change", id, true)
			data, err := os.ReadFile(filepath.Join(p.root, "source.go"))
			want := "package old"
			if mode == "approve" {
				want = "package new"
			} else if mode == "stale" {
				want = "package newer"
			}
			if err != nil || string(data) != want {
				t.Fatal(string(data), err)
			}
			if _, err = os.Stat(filepath.Join(p.root, ".archbase.lock")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
		})
	}
}

func TestExpiredReview(t *testing.T) {
	r := reviews{pending: map[string]pending{"expired": {expires: time.Now().Add(-time.Second)}}}
	if _, err := r.consume(nil, "expired"); err == nil {
		t.Fatal("expired review accepted")
	}
}

func apply(t *testing.T, p *Project, op operation) {
	t.Helper()
	plan, err := p.prepare(t.Context(), op)
	if err != nil {
		t.Fatal(op.Action, err)
	}
	if _, err = p.commit(t.Context(), op, plan.digest); err != nil {
		t.Fatal(op.Action, err)
	}
}

func TestCursorSetupAndManagement(t *testing.T) {
	p := project(t)
	write(t, p.root, "package.json", `{"dependencies":{"next":"1"}}`)
	write(t, p.root, ".cursor/rules/archbase.mdc", "---\nalwaysApply: true\n---\nExternal policy\n")
	apply(t, p, operation{Action: "setup", Pattern: "next/page@1234", Rule: "architecture/next-modular@1", Scope: "src/pages", Name: "pages"})
	p, err := New(t.Context(), p.root, "test")
	if err != nil {
		t.Fatal(err)
	}
	client := connect(t, p, nil)
	call(t, client, "architecture_catalog", map[string]any{"ruleId": "architecture/next-modular@1"}, false)
	state, err := p.catalog(t.Context(), "architecture/next-modular@1")
	if err != nil || len(state.Installed) != 1 || !strings.Contains(strings.Join(state.Evidence, " "), "package.json: next") {
		t.Fatal(state, err)
	}
	apply(t, p, operation{Action: "set_scope", Pattern: "local/pages@1", Scope: "src/shared"})
	apply(t, p, operation{Action: "remove_scope", Scope: "src/shared"})
	apply(t, p, operation{Action: "edit_pattern", Pattern: "local/pages@1", Scope: "src/pages", Name: "pages-v2", File: "Example/Example.tsx.md", After: "```tsx\nexport default function Page() { return null }\n```\n"})
	apply(t, p, operation{Action: "remove_pattern", Pattern: "local/pages-v2@1", Scope: "src/pages"})
	apply(t, p, operation{Action: "remove_rule", Rule: "architecture/next-modular@1"})
	data, err := os.ReadFile(filepath.Join(p.root, ".cursor/rules/archbase.mdc"))
	if err != nil || !strings.Contains(string(data), "External policy") || strings.Contains(string(data), "archbase:rules") {
		t.Fatal(string(data), err)
	}
}

const ruleText = `schemaVersion: 1
id: local/domain@1
name: Domain
version: 1.0.0
scopes:
  - path: internal/**
    pattern: local/services@1
rules:
  - Keep storage separate.
checks:
  - id: storage
    kind: go-import
    severity: high
    files: "**/*.go"
    value: example.com/storage
`

func TestCursorVerificationMigrationAndCorrection(t *testing.T) {
	p := project(t)
	if runtime.GOOS != "windows" {
		// Reproduce the linked system temp directory used by macOS.
		temp := t.TempDir()
		alias := filepath.Join(t.TempDir(), "temp")
		if err := os.Symlink(temp, alias); err != nil {
			t.Fatal(err)
		}
		t.Setenv("TMPDIR", alias)
	}
	apply(t, p, operation{Action: "create_pattern", Scope: "internal", Name: "services"})
	apply(t, p, operation{Action: "create_rule", Rule: "local/domain@1", YAML: ruleText})
	apply(t, p, operation{Action: "edit_rule", Rule: "local/domain@1", YAML: strings.Replace(ruleText, "high", "medium", 1)})
	write(t, p.root, "internal/service.go", "package service\nimport _ \"example.com/storage\"\n")
	write(t, p.root, "internal/other.go", "package service\n")
	current := diagnostics.Verify(t.Context(), p.root, "test", diagnostics.VerifyOptions{Files: []string{"internal/service.go", "internal/other.go", "internal/service.go"}})
	if len(current.Findings) != 1 || current.Findings[0].Severity != "medium" || current.Metrics.Evaluated != 2 {
		t.Fatal(current)
	}
	migration, err := p.migration(t.Context(), migrationInput{})
	if err != nil || len(migration.Target.Steps) != 1 || migration.Target.Steps[0].Finding != current.Findings[0] || migration.TargetMetrics.Violations != 1 {
		t.Fatal(migration, err)
	}
	catalog, err := p.migration(t.Context(), migrationInput{Pattern: "next/page@1234", Rule: "architecture/next-modular@1", Scope: "src/pages"})
	if err != nil || catalog.Target.Target != "catalog" || len(catalog.TargetScopes) != 1 || catalog.TargetScopes[0] != "src/pages" {
		t.Fatal(catalog, err)
	}
	apply(t, p, operation{Action: "migrate", File: "internal/service.go", Before: "example.com/storage", After: "example.com/port"})
	if v := diagnostics.Verify(t.Context(), p.root, "test", diagnostics.VerifyOptions{}); v.ExitCode() != 0 || v.Metrics.Conforming != 2 {
		t.Fatal(v)
	}
	for _, name := range []string{"../secret", ".git/config", ".env", ".archbase/scopes.yaml", "C:/outside", "vendor/test.go"} {
		if _, err := p.prepare(t.Context(), operation{Action: "correct", File: name, Before: "a", After: "b"}); err == nil {
			t.Fatal(name)
		}
	}
}

func TestCursorWatchManualEdits(t *testing.T) {
	p := project(t)
	apply(t, p, operation{Action: "create_pattern", Scope: "internal", Name: "services"})
	apply(t, p, operation{Action: "create_rule", Rule: "local/domain@1", YAML: ruleText})
	write(t, p.root, "internal/service.go", "package service")
	c := connect(t, p, nil)
	wait := func(count int) {
		t.Helper()
		deadline := time.Now().Add(12 * time.Second)
		for time.Now().Before(deadline) {
			p.mu.RLock()
			current := p.latest
			p.mu.RUnlock()
			if current != nil && len(current.Findings) == count {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		_, err := diagnostics.WatchStamp(t.Context(), p.root)
		t.Fatal("missing background diagnostic", count, err)
	}
	wait(0)
	write(t, p.root, "internal/service.go", "package service\nimport _ \"example.com/storage\"")
	wait(1)
	call(t, c, "latest_diagnostics", map[string]any{}, false)
}
