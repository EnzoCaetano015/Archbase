package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	archmcp "github.com/EnzoCaetano015/Archbase/internal/mcp"
	"github.com/EnzoCaetano015/Archbase/internal/registry"
	archrules "github.com/EnzoCaetano015/Archbase/internal/rules"
	"github.com/EnzoCaetano015/Archbase/internal/workspace"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestHelpListsCurrentAndPlannedCommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"help"}, &stdout, &stderr, "dev")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d: %s", code, stderr.String())
	}
	for _, expected := range []string{"arc version", "arc add", "arc remove", "arc mcp serve"} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("help output does not contain %q", expected)
		}
	}
}

func TestVersion(t *testing.T) {
	for _, version := range []string{"dev", "1.2.3"} {
		t.Run(version, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Execute([]string{"version"}, &stdout, &stderr, version)
			expected := "arc " + version + "\n"
			if code != 0 || stdout.String() != expected {
				t.Fatalf("unexpected result: code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestUnknownCommandReturnsNonZero(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute([]string{"unknown"}, &stdout, &stderr, "dev")
	if code == 0 {
		t.Fatal("expected a non-zero exit code")
	}
	if !strings.Contains(stderr.String(), "unknown command") {
		t.Fatalf("unexpected error: %q", stderr.String())
	}
}

func TestAddResolveInspectAndCreateCommands(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	for _, test := range []struct {
		args []string
		want string
	}{
		{args: []string{"add", "next/page@1234", root}, want: "Installed: next/page@1234"},
		{args: []string{"resolve", filepath.Join(root, "future")}, want: "Pattern: next/page@1234"},
		{args: []string{"inspect", root}, want: "Allowed changes:"},
		{args: []string{"create", "pages-standard", root, "--from", "next/component@4821"}, want: "Created: local/pages-standard@1"},
		{args: []string{"inspect", "next/hook@9214"}, want: "Source: official-embedded"},
	} {
		var stdout, stderr bytes.Buffer
		code := Execute(test.args, &stdout, &stderr, "dev")
		if code != 0 || !strings.Contains(stdout.String(), test.want) {
			t.Fatalf("arc %v: code=%d stdout=%q stderr=%q", test.args, code, stdout.String(), stderr.String())
		}
	}
}

func TestCommandsReturnNonZeroForMissingScopeAndCollision(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	var stdout, stderr bytes.Buffer
	if code := Execute([]string{"resolve", root}, &stdout, &stderr, "dev"); code == 0 || !strings.Contains(stderr.String(), "scope not found") {
		t.Fatalf("unexpected missing-scope result: code=%d stderr=%q", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := Execute([]string{"create", "example", root}, &stdout, &stderr, "dev"); code != 0 {
		t.Fatal(stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := Execute([]string{"create", "example", root}, &stdout, &stderr, "dev"); code == 0 || !strings.Contains(stderr.String(), "already exists") {
		t.Fatalf("unexpected collision result: code=%d stderr=%q", code, stderr.String())
	}
}

func TestRegistryFlagsArePassedToResolverFactory(t *testing.T) {
	var captured RegistryOptions
	dependencies := Dependencies{
		FileSystem: workspace.OSFileSystem{},
		ResolverFactory: func(_ context.Context, options RegistryOptions) (*registry.Resolver, error) {
			captured = options
			embedded, err := registry.NewEmbeddedSource()
			if err != nil {
				return nil, err
			}
			return registry.NewResolver(embedded)
		},
	}
	cache := filepath.Join(t.TempDir(), "cache")
	var stdout, stderr bytes.Buffer
	args := []string{"--registry-url", "https://example.com/registry.git", "--registry-ref", "v1", "--registry-subdir", "catalog", "--registry-cache-dir", cache, "--registry-ttl", "30m", "inspect", "next/page@1234"}
	if code := Execute(args, &stdout, &stderr, "dev", dependencies); code != 0 {
		t.Fatalf("command failed: %s", stderr.String())
	}
	if captured.URL != "https://example.com/registry.git" || captured.Ref != "v1" || captured.Subdirectory != "catalog" || captured.CacheRoot != cache || captured.TTL != 30*time.Minute {
		t.Fatalf("unexpected registry options: %#v", captured)
	}
}

func TestExplicitWorkspaceRootAndConfinement(t *testing.T) {
	root := t.TempDir()
	invocation := t.TempDir()
	t.Chdir(invocation)
	var stdout, stderr bytes.Buffer
	target := filepath.Join(root, "src", "pages")
	if code := Execute([]string{"--project-root", root, "add", "next/page@1234", target}, &stdout, &stderr, "dev"); code != 0 {
		t.Fatal(stderr.String())
	}
	if _, err := os.Stat(filepath.Join(root, ".archbase", "scopes.yaml")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(target, ".archbase")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("nested metadata created")
	}
	stdout.Reset()
	stderr.Reset()
	if code := Execute([]string{"--project-root", root, "create", "outside", invocation}, &stdout, &stderr, "dev"); code == 0 {
		t.Fatal("escaped root accepted")
	}
}

func TestWarningsGoToStderr(t *testing.T) {
	var output bytes.Buffer
	printWarnings(&output, []error{context.DeadlineExceeded})
	if !strings.Contains(output.String(), "warning: context deadline exceeded") {
		t.Fatalf("unexpected warning output: %q", output.String())
	}
}

func TestRulesListInspectAndAddCommands(t *testing.T) {
	root := t.TempDir()
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"rules", "list"}, "architecture/next-modular@1"},
		{[]string{"rules", "inspect", "architecture/dotnet-layered@1"}, "Controllers/** -> dotnet/controller@7743"},
		{[]string{"rules", "add", "architecture/next-modular@1", "--format", "cursor", "--destination", root}, "Format: cursor"},
	} {
		var stdout, stderr bytes.Buffer
		if code := Execute(test.args, &stdout, &stderr, "dev"); code != 0 || !strings.Contains(stdout.String(), test.want) {
			t.Fatalf("arc %v: code=%d stdout=%q stderr=%q", test.args, code, stdout.String(), stderr.String())
		}
	}
	target := filepath.Join(root, ".cursor", "rules", "archbase.mdc")
	if content, err := os.ReadFile(target); err != nil || !strings.Contains(string(content), "alwaysApply: true") {
		t.Fatalf("unexpected Cursor export: %q err=%v", content, err)
	}
}

func TestRulesAddValidatesArgumentsFlagsAndConflicts(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{
		{"rules", "add", "architecture/next-modular@1"},
		{"rules", "add", "architecture/next-modular@1", "--format", "unknown"},
		{"rules", "inspect", "architecture/missing@1"},
	} {
		var stdout, stderr bytes.Buffer
		if code := Execute(args, &stdout, &stderr, "dev"); code == 0 {
			t.Fatalf("arc %v unexpectedly succeeded: %s", args, stdout.String())
		}
	}
	args := []string{"rules", "add", "architecture/next-modular@1", "--format", "copilot", "--destination", root}
	var stdout, stderr bytes.Buffer
	if code := Execute(args, &stdout, &stderr, "dev"); code != 0 {
		t.Fatal(stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := Execute(args, &stdout, &stderr, "dev"); code != 0 {
		t.Fatal(stderr.String())
	}
	target := filepath.Join(root, ".archbase", "rules", "architecture-next-modular-1.md")
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, append(data, []byte("\nUser modification\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := Execute(args, &stdout, &stderr, "dev"); code == 0 || !strings.Contains(stderr.String(), "already exists") {
		t.Fatalf("expected conflict: code=%d stderr=%q", code, stderr.String())
	}
	args = append(args, "--overwrite")
	stdout.Reset()
	stderr.Reset()
	if code := Execute(args, &stdout, &stderr, "dev"); code != 0 {
		t.Fatalf("overwrite failed: %s", stderr.String())
	}
}

func TestRemoveSpecificAndAllManagedRules(t *testing.T) {
	root := t.TempDir()
	run := func(args ...string) (string, string, int) {
		var stdout, stderr bytes.Buffer
		code := Execute(args, &stdout, &stderr, "dev")
		return stdout.String(), stderr.String(), code
	}
	for _, id := range []string{"architecture/next-modular@1", "architecture/dotnet-layered@1"} {
		if _, stderr, code := run("rules", "add", id, "--format", "cursor", "--destination", root); code != 0 {
			t.Fatalf("export %s: %s", id, stderr)
		}
	}
	stdout, stderr, code := run("remove", "architecture/next-modular@1", "--destination", root)
	if code != 0 || !strings.Contains(stdout, "architecture/next-modular@1") {
		t.Fatalf("specific remove: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	removed := filepath.Join(root, ".archbase", "rules", "architecture-next-modular-1.md")
	remaining := filepath.Join(root, ".archbase", "rules", "architecture-dotnet-layered-1.md")
	if _, err := os.Stat(removed); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("specific export survived: %v", err)
	}
	if _, err := os.Stat(remaining); err != nil {
		t.Fatalf("unrelated export was removed: %v", err)
	}
	stdout, stderr, code = run("remove", "--all", "--destination", root)
	if code != 0 || !strings.Contains(stdout, "architecture/dotnet-layered@1") {
		t.Fatalf("remove all: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if _, err := os.Stat(remaining); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("--all export survived: %v", err)
	}
}

func TestRemoveValidatesArguments(t *testing.T) {
	for _, args := range [][]string{
		{"remove"},
		{"remove", "architecture/next-modular@1", "--all"},
		{"remove", "invalid"},
		{"remove", "architecture/next-modular@1", "architecture/dotnet-layered@1"},
	} {
		var stdout, stderr bytes.Buffer
		if code := Execute(args, &stdout, &stderr, "dev"); code == 0 {
			t.Fatalf("arc %v unexpectedly succeeded: %s", args, stdout.String())
		}
	}
}

func TestRulesAllFormatsAcceptCompatibilityMergeAndSync(t *testing.T) {
	root := t.TempDir()
	for _, format := range []string{"agents", "claude", "cursor", "copilot"} {
		var stdout, stderr bytes.Buffer
		args := []string{"rules", "add", "architecture/next-modular@1", "--format", format, "--merge", "--overwrite", "--destination", root}
		if code := Execute(args, &stdout, &stderr, "dev"); code != 0 {
			t.Fatalf("%s: %s", format, stderr.String())
		}
	}
	var stdout, stderr bytes.Buffer
	if code := Execute([]string{"rules", "add", "architecture/dotnet-layered@1", "--format", "claude", "--destination", root}, &stdout, &stderr, "dev"); code != 0 {
		t.Fatal(stderr.String())
	}
	for _, entry := range []string{"AGENTS.md", "CLAUDE.md", ".cursor/rules/archbase.mdc", ".github/copilot-instructions.md"} {
		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(entry)))
		if err != nil || !strings.Contains(string(content), "architecture/dotnet-layered@1") {
			t.Fatalf("%s: %s %v", entry, content, err)
		}
	}
}

type cliRuleSource struct{}

func (cliRuleSource) Name() string { return "test-remote" }
func (cliRuleSource) Lookup(context.Context, archrules.RuleID) (archrules.LookupResult, error) {
	return archrules.LookupResult{}, archrules.ErrRuleNotFound
}
func (cliRuleSource) List(context.Context) (archrules.SourceListResult, error) {
	id, _ := archrules.ParseRuleID("architecture/test@1")
	return archrules.SourceListResult{
		Entries: []archrules.Entry{{ID: id, Version: "1.0.0", Source: "test-remote", Description: "Test architecture"}},
		Stale:   true, Warning: context.DeadlineExceeded,
	}, nil
}

func TestRulesCommandsPassRegistryOptionsAndPrintStaleWarnings(t *testing.T) {
	var captured RegistryOptions
	dependencies := Dependencies{
		RuleResolverFactory: func(_ context.Context, options RegistryOptions, patterns *registry.Resolver) (*archrules.Resolver, error) {
			captured = options
			return archrules.NewResolver(patterns, cliRuleSource{})
		},
	}
	cache := filepath.Join(t.TempDir(), "rules-cache")
	args := []string{"--registry-url", "https://example.com/rules.git", "--registry-ref", "v2", "--registry-subdir", "catalog", "--registry-cache-dir", cache, "--registry-ttl", "45m", "rules", "list"}
	var stdout, stderr bytes.Buffer
	if code := Execute(args, &stdout, &stderr, "dev", dependencies); code != 0 {
		t.Fatalf("rules list failed: %s", stderr.String())
	}
	if captured.URL != "https://example.com/rules.git" || captured.Ref != "v2" || captured.Subdirectory != "catalog" || captured.CacheRoot != cache || captured.TTL != 45*time.Minute {
		t.Fatalf("unexpected rule registry options: %#v", captured)
	}
	if !strings.Contains(stdout.String(), "architecture/test@1") || !strings.Contains(stderr.String(), "warning: context deadline exceeded") {
		t.Fatalf("unexpected output: stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestMCPServeUsesProjectRootVersionAndNoNormalStdout(t *testing.T) {
	root := t.TempDir()
	called := false
	dependencies := Dependencies{MCPRunner: func(_ context.Context, service *archmcp.Service, version string) error {
		called = service != nil
		if version != "1.2.3" {
			t.Fatalf("unexpected MCP version %q", version)
		}
		return nil
	}}
	var stdout, stderr bytes.Buffer
	if code := Execute([]string{"mcp", "serve", "--project-root", root}, &stdout, &stderr, "1.2.3", dependencies); code != 0 {
		t.Fatalf("mcp serve failed: %s", stderr.String())
	}
	if !called || stdout.Len() != 0 {
		t.Fatalf("runner called=%t stdout=%q", called, stdout.String())
	}
}

func TestMCPServeRejectsInvalidProjectRoot(t *testing.T) {
	var stdout, stderr bytes.Buffer
	missing := filepath.Join(t.TempDir(), "missing")
	if code := Execute([]string{"mcp", "serve", "--project-root", missing}, &stdout, &stderr, "dev", Dependencies{MCPRunner: func(context.Context, *archmcp.Service, string) error {
		t.Fatal("runner must not be called")
		return nil
	}}); code == 0 || !strings.Contains(stderr.String(), "project root") {
		t.Fatalf("unexpected result: code=%d stderr=%q", code, stderr.String())
	}
}

func TestMCPServeOverStdio(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMCPStdioHelper$")
	command.Env = append(os.Environ(), "ARCHBASE_MCP_HELPER=1", "ARCHBASE_MCP_ROOT="+root)
	var childStderr bytes.Buffer
	command.Stderr = &childStderr
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "cli-stdio-test", Version: "test"}, nil)
	// The race runtime deliberately pauses for one second at subprocess exit.
	session, err := client.Connect(ctx, &mcpsdk.CommandTransport{Command: command, TerminateDuration: 5 * time.Second}, nil)
	if err != nil {
		t.Fatalf("connect stdio MCP: %v: %s", err, childStderr.String())
	}
	listed, err := session.ListTools(ctx, nil)
	if err != nil || len(listed.Tools) != 6 {
		t.Fatalf("list stdio tools: tools=%d err=%v stderr=%s", len(listed.Tools), err, childStderr.String())
	}
	result, err := session.CallTool(ctx, &mcpsdk.CallToolParams{Name: "get_pattern", Arguments: map[string]any{"patternId": "next/page@1234"}})
	if err != nil || result.IsError {
		t.Fatalf("call stdio tool: result=%#v err=%v stderr=%s", result, err, childStderr.String())
	}
	if err := session.Close(); err != nil {
		t.Fatalf("close stdio MCP: %v: %s", err, childStderr.String())
	}
}

func TestMCPStdioHelper(t *testing.T) {
	if os.Getenv("ARCHBASE_MCP_HELPER") != "1" {
		return
	}
	code := Execute([]string{"mcp", "serve", "--project-root", os.Getenv("ARCHBASE_MCP_ROOT")}, os.Stdout, os.Stderr, "test")
	os.Exit(code)
}
