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

func TestIndependentMobileVariants(t *testing.T) {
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
		{"flutter-layered-states", "flutter-clean-architecture-example-main.zip", "flutter-layered-states/domain-contracts@2481", "lib/layers/domain/entity/item.dart", "architecture/flutter-layered-states@1", "dart"},
		{"flutter-actions-mvvm", "flutter-mvvm-actions-arch-master.zip", "flutter-actions-mvvm/service@9507", "lib/src/modules/items/data/services/item_service.dart", "architecture/flutter-actions-mvvm@1", "dart"},
		{"flutter-riverpod-mvvm", "Flutter-Clean-MVVM-Architecture-master.zip", "flutter-riverpod-mvvm/domain@5809", "lib/domain/repositories/item_repository.dart", "architecture/flutter-riverpod-mvvm@1", "dart"},
		{"flutter-tdd-clean", "flutter-tdd-clean-architecture-course-master.zip", "flutter-tdd-clean/domain@3399", "lib/features/items/domain/repositories/item_repository.dart", "architecture/flutter-tdd-clean@1", "dart"},
		{"swift-tca-features", "swift-composable-architecture-main.zip", "swift-tca-features/reducer@9482", "Features/Counter.swift", "architecture/swift-tca-features@1", "swift"},
		{"swiftui-service-mvvm", "SwiftUICleanArchitecture-main.zip", "swiftui-service-mvvm/model@7479", "SwiftUICleanArchitecture/Model/Item.swift", "architecture/swiftui-service-mvvm@1", "swift"},
		{"swift-combine-clean", "CleanArchitecture-master.zip", "swift-combine-clean/entity@4995", "CleanArchitectureExample/Domain/Entities/Product.swift", "architecture/swift-combine-clean@1", "swift"},
		{"swift-viper-swinject", "viper-swinject-sample-master.zip", "swift-viper-swinject/scene-contracts@7678", "BundleNews/Scenes/Items/Contracts.swift", "architecture/swift-viper-swinject@1", "swift"},
		{"swift-architecture-comparison", "iOS-architecture-examples-master.zip", "swift-architecture-comparison/model@6699", "MVC/MVC/Model/Weather.swift", "architecture/swift-architecture-comparison@1", "swift"},
		{"rn-ignite-boilerplate", "ignite-master.zip", "rn-ignite-boilerplate/context-state@3049", "app/context/PreferenceContext.tsx", "architecture/rn-ignite-boilerplate@1", "tsx"},
		{"rn-social-query", "social-app-main.zip", "rn-social-query/session-client@8239", "src/state/session/client.tsx", "architecture/rn-social-query@1", "tsx"},
		{"rn-obytes-expo", "react-native-template-obytes-master.zip", "rn-obytes-expo/route-layout@2871", "src/app/_layout.tsx", "architecture/rn-obytes-expo@1", "tsx"},
		{"rn-mattermost-offline", "mattermost-mobile-main.zip", "rn-mattermost-offline/model@2190", "app/database/models/server/item.ts", "architecture/rn-mattermost-offline@1", "typescript"},
		{"expo-examples-collection", "examples-master.zip", "expo-examples-collection/router-layout@8635", "stickersmash/src/app/_layout.tsx", "architecture/expo-examples-collection@1", "tsx"},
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
