package e2e

import (
	"bytes"
	"context"
	"errors"
	archmcp "github.com/EnzoCaetano015/Archbase/internal/mcp"
	"github.com/EnzoCaetano015/Archbase/internal/patterns"
	"github.com/EnzoCaetano015/Archbase/internal/registry"
	archrules "github.com/EnzoCaetano015/Archbase/internal/rules"
	"github.com/EnzoCaetano015/Archbase/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIndependentUploadedVariants(t *testing.T) {
	ctx := context.Background()
	source, err := registry.NewEmbeddedSource()
	if err != nil {
		t.Fatal(err)
	}
	patternResolver, err := registry.NewResolver(source)
	if err != nil {
		t.Fatal(err)
	}
	ruleSource, err := archrules.NewEmbeddedSource()
	if err != nil {
		t.Fatal(err)
	}
	ruleResolver, err := archrules.NewResolver(patternResolver, ruleSource)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ variant, archive, pattern, sample, rule, language string }{
		{"go-book-clean", "go-clean-architecture-main.zip", "go-book-clean/entity@1705", "entity/book.go", "architecture/go-book-clean@1", "go"},
		{"go-feature-clean", "golang-clean-architecture-main.zip", "go-feature-clean/entity@9938", "internal/app/items/entities/item.go", "architecture/go-feature-clean@1", "go"},
		{"go-service-pattern", "service-pattern-go-master.zip", "go-service-pattern/model@5915", "models/player.go", "architecture/go-service-pattern@1", "go"},
		{"go-realworld-clean", "go-realworld-clean-master.zip", "go-realworld-clean/domain@2484", "domain/article.go", "architecture/go-realworld-clean@1", "go"},
		{"go-clean-template", "go-clean-template-master.zip", "go-clean-template/entity@6058", "internal/entity/translation.go", "architecture/go-clean-template@1", "go"},
		{"laravel-kanban-ddd", "laravel-ddd-example-master.zip", "laravel-kanban-ddd/aggregate@5366", "src/Kanban/Board/Domain/Board.php", "architecture/laravel-kanban-ddd@1", "php"},
		{"laravel-hexagonal", "laravel-hexagonal-architecture-main.zip", "laravel-hexagonal/entity@1364", "Modules/Catalog/Domain/Entities/Item.php", "architecture/laravel-hexagonal@1", "php"},
		{"laravel-domain-ddd", "laravel-domain-driven-design-main.zip", "laravel-domain-ddd/entity@6743", "app/Domain/Item/Entities/Item.php", "architecture/laravel-domain-ddd@1", "php"},
		{"php-action-ddd", "ddd-example-master.zip", "php-action-ddd/aggregate@6092", "src/Domain/Model/User/User.php", "architecture/php-action-ddd@1", "php"},
		{"php-cqrs-ddd", "php-ddd-example-main.zip", "php-cqrs-ddd/aggregate@4874", "src/Mooc/Courses/Domain/Course.php", "architecture/php-cqrs-ddd@1", "php"},
		{"r-shiny-quarto", "demo-r-package-shiny-quarto-main.zip", "r-shiny-quarto/app-composition@2653", "R/run_app.R", "architecture/r-shiny-quarto@1", "r"},
		{"r-golem-showcase", "GolemShowcase-main.zip", "r-golem-showcase/app-entrypoint@1725", "R/run_app.R", "architecture/r-golem-showcase@1", "r"},
		{"r-nhs-shiny", "nhsbsaShinyR-main.zip", "r-nhs-shiny/app-entrypoint@9060", "R/run_app.R", "architecture/r-nhs-shiny@1", "r"},
		{"r-targets-minimal", "targets-minimal-main.zip", "r-targets-minimal/pipeline@6714", "_targets.R", "architecture/r-targets-minimal@1", "r"},
		{"r-targets-keras", "targets-keras-main.zip", "r-targets-keras/training-pipeline@2981", "_targets.R", "architecture/r-targets-keras@1", "r"},
		{"tauri-v2-desktop", "tauri-default-app-desktop-main.zip", "tauri-v2-desktop/bootstrap@4779", "src-tauri/src/lib.rs", "architecture/tauri-v2-desktop@1", "rust"},
		{"tauri-v1-model", "rust-desktop-app-main.zip", "tauri-v1-model/bootstrap@8360", "src-tauri/src/main.rs", "architecture/tauri-v1-model@1", "rust"},
		{"tauri-v2-starter", "tauri-app-starter-kit-main.zip", "tauri-v2-starter/bootstrap@6332", "src-tauri/src/lib.rs", "architecture/tauri-v2-starter@1", "rust"},
		{"rust-tauri-generator", "create-tauri-app-dev.zip", "rust-tauri-generator/version-selection@4820", "src/args.rs", "architecture/rust-tauri-generator@1", "rust"},
	} {
		t.Run(test.variant, func(t *testing.T) {
			project := t.TempDir()
			external := []byte("Existing project instructions.\n")
			if err := os.WriteFile(filepath.Join(project, "AGENTS.md"), external, 0600); err != nil {
				t.Fatal(err)
			}
			ws, err := workspace.NewService(workspace.OSFileSystem{}, patternResolver)
			if err != nil {
				t.Fatal(err)
			}
			ws = ws.WithProjectRoot(project)
			installed, err := ws.Create(ctx, "variant-standard", project, test.pattern)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ws.Create(ctx, "variant-standard", project, test.pattern); !errors.Is(err, workspace.ErrPatternExists) {
				t.Fatalf("collision was not rejected: %v", err)
			}
			original, err := patternResolver.Resolve(ctx, test.pattern)
			if err != nil {
				t.Fatal(err)
			}
			if original.Pattern.Bundle.Manifest.Metadata["reference"] != test.archive {
				t.Fatal("source ZIP identity lost")
			}
			var code []byte
			for _, file := range original.Pattern.Bundle.Files {
				if file.Spec.Source == test.sample+".md" {
					code = append([]byte(nil), file.Content...)
				}
			}
			if len(code) == 0 {
				t.Fatal("sample missing")
			}
			comment := "// customized " + test.variant + "\n"
			if test.language == "r" {
				comment = "# customized " + test.variant + "\n"
			}
			code = append(code, []byte(comment)...)
			localFile := filepath.Join(installed.PatternDirectory, filepath.FromSlash(test.sample)+".md")
			if err := os.WriteFile(localFile, patterns.EncodeDocument(test.sample, code), 0600); err != nil {
				t.Fatal(err)
			}
			service, err := archmcp.NewService(project, patternResolver, ruleResolver, ws, archmcp.OSFileSystem{})
			if err != nil {
				t.Fatal(err)
			}
			client, closeClient := connectMCP(t, service)
			defer closeClient()
			files := callTool[archmcp.PatternFilesOutput](t, client, "get_pattern_files", map[string]any{"path": test.sample})
			if !hasContent(files, string(code)) {
				t.Fatal("MCP lost local customization")
			}
			for _, file := range files.Files {
				if file.Language != test.language {
					t.Fatalf("wrong MCP language: %s", file.Language)
				}
			}
			matches := callTool[archmcp.ScopeRulesOutput](t, client, "get_scope_rules", map[string]any{"path": test.sample})
			if len(matches.Rules) != 1 || matches.Rules[0].ID != test.rule || matches.OriginID != test.pattern {
				t.Fatalf("variant crossed rule boundaries: %#v", matches)
			}
			resolvedRule, err := ruleResolver.Resolve(ctx, test.rule)
			if err != nil {
				t.Fatal(err)
			}
			for _, scope := range resolvedRule.Rule.Definition.Scopes {
				if !strings.HasPrefix(scope.Pattern, test.variant+"/") {
					t.Fatalf("foreign pattern in independent variant: %s", scope.Pattern)
				}
			}
			exporter, err := archrules.NewExporter(archrules.OSExportFileSystem{})
			if err != nil {
				t.Fatal(err)
			}
			for _, format := range []archrules.Format{"agents", "claude", "cursor", "copilot"} {
				if _, err := exporter.ExportContext(ctx, resolvedRule.Rule, format, archrules.ExportOptions{Destination: project}); err != nil {
					t.Fatal(err)
				}
			}
			documentName := strings.NewReplacer("/", "-", "@", "-").Replace(test.rule) + ".md"
			for _, entry := range []string{"AGENTS.md", "CLAUDE.md", ".cursor/rules/archbase.mdc", ".github/copilot-instructions.md"} {
				index, err := os.ReadFile(filepath.Join(project, filepath.FromSlash(entry)))
				if err != nil || !bytes.Contains(index, []byte(".archbase/rules/"+documentName)) {
					t.Fatalf("missing variant index in %s: %s %v", entry, index, err)
				}
			}
			if _, err := exporter.RemoveContext(ctx, test.rule, archrules.RemoveOptions{Destination: project}); err != nil {
				t.Fatal(err)
			}
			remaining, err := os.ReadFile(filepath.Join(project, "AGENTS.md"))
			// Managed indices can leave separator whitespace; external bytes must stay exact.
			if err != nil || !bytes.HasPrefix(remaining, external) || len(bytes.TrimSpace(bytes.TrimPrefix(remaining, external))) != 0 {
				t.Fatalf("external instructions changed: %q %v", remaining, err)
			}
			files = callTool[archmcp.PatternFilesOutput](t, client, "get_pattern_files", map[string]any{"path": test.sample})
			if !hasContent(files, string(code)) {
				t.Fatal("rule removal changed the local pattern")
			}
		})
	}
}
