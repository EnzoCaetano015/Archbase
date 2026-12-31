package registry

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	registrydata "github.com/EnzoCaetano015/Archbase/registry"
)

func TestEmbeddedSourceContainsAllFoundationPatterns(t *testing.T) {
	source, err := NewEmbeddedSource()
	if err != nil {
		t.Fatal(err)
	}
	listed, err := source.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{
		"astro/component@3148",
		"astro/content-collection@4720",
		"astro/layout@6813",
		"astro/page@5904",
		"astro/util@2386",
		"discordjs/bootstrap@1683",
		"discordjs/command-deploy@2794",
		"discordjs/lyrics-command@5187",
		"discordjs/music-command@4976",
		"discordjs/player-events@6298",
		"discordjs/slash-command@3865",
		"dotnet-efcore/bootstrap@1837",
		"dotnet-efcore/controller@2614",
		"dotnet-efcore/db-context@3725",
		"dotnet-efcore/dto@5947",
		"dotnet-efcore/enum@6158",
		"dotnet-efcore/http-client@5716",
		"dotnet-efcore/model@4836",
		"dotnet-efcore/repository@9482",
		"dotnet-efcore/request@7269",
		"dotnet-efcore/response@8371",
		"dotnet-efcore/service@1594",
		"dotnet-multiproject/application-service@5279",
		"dotnet-multiproject/background-job@8094",
		"dotnet-multiproject/bootstrap@1624",
		"dotnet-multiproject/contracts@4716",
		"dotnet-multiproject/controller@2947",
		"dotnet-multiproject/di-composition@7138",
		"dotnet-multiproject/exception-handler@8463",
		"dotnet-multiproject/repository@6485",
		"dotnet/controller@7743",
		"dotnet/repository@5532",
		"dotnet/service@1172",
		"expo-examples-collection/api-route@2964",
		"expo-examples-collection/platform-component@8751",
		"expo-examples-collection/react-navigation@9779",
		"expo-examples-collection/router-layout@8635",
		"flutter-actions-mvvm/action-presenter@2165",
		"flutter-actions-mvvm/actions@9380",
		"flutter-actions-mvvm/bindings@5048",
		"flutter-actions-mvvm/service@9507",
		"flutter-actions-mvvm/view-model@7213",
		"flutter-layered-states/bloc@5600",
		"flutter-layered-states/cache-repository@1965",
		"flutter-layered-states/cubit@8120",
		"flutter-layered-states/domain-contracts@2481",
		"flutter-layered-states/getit-controller@1905",
		"flutter-layered-states/mobx-store@5528",
		"flutter-layered-states/provider@4433",
		"flutter-layered-states/riverpod-state-notifier@1998",
		"flutter-layered-states/use-case@3220",
		"flutter-riverpod-mvvm/async-notifier@6156",
		"flutter-riverpod-mvvm/data-repository@9309",
		"flutter-riverpod-mvvm/domain@5809",
		"flutter-riverpod-mvvm/use-case@5977",
		"flutter-riverpod-mvvm/view@1528",
		"flutter-tdd-clean/bloc@8282",
		"flutter-tdd-clean/domain@3399",
		"flutter-tdd-clean/repository@2634",
		"flutter-tdd-clean/use-case-test@5305",
		"flutter-tdd-clean/use-case@7131",
		"flutter/api-client@7361",
		"flutter/auth-guard@2584",
		"flutter/auth-provider@1473",
		"flutter/bootstrap@1695",
		"flutter/dto@9536",
		"flutter/enum@5182",
		"flutter/model@4328",
		"flutter/page@2964",
		"flutter/request@8647",
		"flutter/routes@3875",
		"flutter/service@6258",
		"flutter/theme@7846",
		"flutter/widget@6759",
		"go-book-clean/entity@1705",
		"go-book-clean/http-handler@3608",
		"go-book-clean/repository-port@7744",
		"go-book-clean/use-case@1760",
		"go-clean-template/composition@3723",
		"go-clean-template/entity@6058",
		"go-clean-template/repository-contract@5840",
		"go-clean-template/transport@8838",
		"go-clean-template/use-case@7151",
		"go-feature-clean/capability-port@7008",
		"go-feature-clean/entity@9938",
		"go-feature-clean/http-delivery@3516",
		"go-feature-clean/use-case@2866",
		"go-realworld-clean/domain@2484",
		"go-realworld-clean/interactor@1328",
		"go-realworld-clean/memory-adapter@5358",
		"go-realworld-clean/ports@3878",
		"go-service-pattern/composition@8862",
		"go-service-pattern/controller@7573",
		"go-service-pattern/interfaces@8710",
		"go-service-pattern/model@5915",
		"go-service-pattern/service@8740",
		"laravel-domain-ddd/controller@7615",
		"laravel-domain-ddd/entity@6743",
		"laravel-domain-ddd/mapper@7112",
		"laravel-domain-ddd/repository-port@8235",
		"laravel-domain-ddd/use-case@3294",
		"laravel-hexagonal/application-service@6361",
		"laravel-hexagonal/entity@1364",
		"laravel-hexagonal/persistence-adapter@1259",
		"laravel-hexagonal/ports@5182",
		"laravel-hexagonal/web-adapter@5282",
		"laravel-kanban-ddd/aggregate@5366",
		"laravel-kanban-ddd/command-handler@1404",
		"laravel-kanban-ddd/controller@4418",
		"laravel-kanban-ddd/provider@2078",
		"laravel-kanban-ddd/repository@1073",
		"nestjs/bootstrap@1437",
		"nestjs/controller@2864",
		"nestjs/dto@9175",
		"nestjs/guard@3642",
		"nestjs/http-client@7528",
		"nestjs/http-envelope@5281",
		"nestjs/module@6419",
		"nestjs/prisma-service@8356",
		"nestjs/service@4793",
		"next-feature/application-service@3527",
		"next-feature/component@5086",
		"next-feature/data-access@8164",
		"next-feature/layout@2673",
		"next-feature/model@4739",
		"next-feature/page@1846",
		"next-feature/route-handler@7318",
		"next-feature/schema@9251",
		"next-feature/server-action@6492",
		"next/component@4821",
		"next/hook@9214",
		"next/page@1234",
		"next/util@3378",
		"php-action-ddd/action@8128",
		"php-action-ddd/aggregate@6092",
		"php-action-ddd/pdo-adapter@1398",
		"php-action-ddd/repository-port@3020",
		"php-action-ddd/transaction-middleware@8633",
		"php-cqrs-ddd/aggregate@4874",
		"php-cqrs-ddd/command-handler@2843",
		"php-cqrs-ddd/query-handler@3397",
		"php-cqrs-ddd/repository@1819",
		"php-cqrs-ddd/subscriber@3283",
		"python/repository@8462",
		"python/router@2784",
		"python/schemas@3950",
		"python/service@7315",
		"r-golem-showcase/app-entrypoint@1725",
		"r-golem-showcase/helper-test@1705",
		"r-golem-showcase/helper@8999",
		"r-golem-showcase/legacy-module@9784",
		"r-nhs-shiny/accessible-component@3334",
		"r-nhs-shiny/app-entrypoint@9060",
		"r-nhs-shiny/chart-module@3747",
		"r-nhs-shiny/download-module@2949",
		"r-shiny-quarto/analysis@1082",
		"r-shiny-quarto/app-composition@2653",
		"r-shiny-quarto/module@3843",
		"r-shiny-quarto/pipeline-generator@9388",
		"r-shiny-quarto/report-adapter@8358",
		"r-targets-keras/evaluation@6953",
		"r-targets-keras/model-training@6137",
		"r-targets-keras/preprocessing@9882",
		"r-targets-keras/training-pipeline@2981",
		"r-targets-minimal/analysis-helper@2838",
		"r-targets-minimal/pipeline@6714",
		"r-targets-minimal/report-adapter@6647",
		"react-tailwind/api-controller@7251",
		"react-tailwind/api-model@4380",
		"react-tailwind/api-routes@2648",
		"react-tailwind/component@5463",
		"react-tailwind/page@6592",
		"react-tailwind/routes@2159",
		"react-tailwind/ui-primitive@7924",
		"react/api-controller@6142",
		"react/api-model@4086",
		"react/component@5217",
		"react/hook@8534",
		"react/page@6325",
		"react/routes@1973",
		"react/util@3469",
		"rn-ignite-boilerplate/api-service@8340",
		"rn-ignite-boilerplate/context-state@3049",
		"rn-ignite-boilerplate/native-screen@4841",
		"rn-ignite-boilerplate/navigation@7475",
		"rn-mattermost-offline/local-operator@3404",
		"rn-mattermost-offline/model@2190",
		"rn-mattermost-offline/observable-query@2113",
		"rn-mattermost-offline/query-subscription@2455",
		"rn-mattermost-offline/remote-action@9967",
		"rn-obytes-expo/feature-api@2741",
		"rn-obytes-expo/feature-screen@7701",
		"rn-obytes-expo/native-component@8069",
		"rn-obytes-expo/route-layout@2871",
		"rn-social-query/feed-query@1714",
		"rn-social-query/feed-screen@8013",
		"rn-social-query/mutation-hook@7556",
		"rn-social-query/query-hook@8267",
		"rn-social-query/session-client@8239",
		"rust-tauri-generator/file-writer@9318",
		"rust-tauri-generator/render-plan@4747",
		"rust-tauri-generator/template-manifest@2309",
		"rust-tauri-generator/version-selection@4820",
		"spring-boot-reactive-mongo/bootstrap@1562",
		"spring-boot-reactive-mongo/controller@2938",
		"spring-boot-reactive-mongo/document@4261",
		"spring-boot-reactive-mongo/exception@7842",
		"spring-boot-reactive-mongo/repository@5384",
		"spring-boot-reactive-mongo/request@9153",
		"spring-boot-reactive-mongo/response@6472",
		"spring-boot-reactive-mongo/service@3726",
		"spring-boot/api-advice@7634",
		"spring-boot/bootstrap@1258",
		"spring-boot/controller@2841",
		"spring-boot/dto@9365",
		"spring-boot/entity@4172",
		"spring-boot/mapper@6583",
		"spring-boot/repository@5427",
		"spring-boot/security@8196",
		"spring-boot/service@3714",
		"swift-architecture-comparison/feedback-state@4196",
		"swift-architecture-comparison/model@6699",
		"swift-architecture-comparison/mvc@1589",
		"swift-architecture-comparison/mvp@2084",
		"swift-architecture-comparison/mvvm-closures@2421",
		"swift-architecture-comparison/mvvm-rx-input-output@4521",
		"swift-architecture-comparison/mvvm-subjects@9967",
		"swift-architecture-comparison/reactor@9125",
		"swift-architecture-comparison/viper@2258",
		"swift-combine-clean/entity@4995",
		"swift-combine-clean/gateway@8817",
		"swift-combine-clean/transform-viewmodel@9797",
		"swift-combine-clean/use-case@6919",
		"swift-combine-clean/view-binding@1173",
		"swift-tca-features/cancellable-effect@9221",
		"swift-tca-features/dependency@1372",
		"swift-tca-features/feature-test@9369",
		"swift-tca-features/reducer@9482",
		"swift-tca-features/store-view@7776",
		"swift-viper-swinject/interactor@4548",
		"swift-viper-swinject/presenter@9778",
		"swift-viper-swinject/router@5960",
		"swift-viper-swinject/scene-assembly@6043",
		"swift-viper-swinject/scene-contracts@7678",
		"swiftui-service-mvvm/actor-service@1999",
		"swiftui-service-mvvm/model@7479",
		"swiftui-service-mvvm/network@1994",
		"swiftui-service-mvvm/view-model@6974",
		"swiftui-service-mvvm/view@8487",
		"tauri-v1-model/backend-model@8447",
		"tauri-v1-model/bootstrap@8360",
		"tauri-v1-model/ipc-contract@7539",
		"tauri-v1-model/ipc-handler@4115",
		"tauri-v2-desktop/bootstrap@4779",
		"tauri-v2-desktop/command-bindings@2018",
		"tauri-v2-desktop/command@9424",
		"tauri-v2-desktop/shared-types@6389",
		"tauri-v2-starter/bootstrap@6332",
		"tauri-v2-starter/dirty-state@8160",
		"tauri-v2-starter/lifecycle-command@2048",
		"tauri-v2-starter/window-event@6700",
	}
	if len(listed.Entries) != len(expected) {
		t.Fatalf("expected %d entries, got %#v", len(expected), listed.Entries)
	}
	for index, rawID := range expected {
		if listed.Entries[index].ID.String() != rawID {
			t.Fatalf("entry %d is %q, expected %q", index, listed.Entries[index].ID, rawID)
		}
		result, err := source.Lookup(context.Background(), listed.Entries[index].ID)
		if err != nil {
			t.Fatalf("lookup %s: %v", rawID, err)
		}
		if result.Pattern.Bundle.Manifest.ID != rawID {
			t.Fatalf("manifest mismatch for %s", rawID)
		}
		for _, file := range result.Pattern.Bundle.Files {
			if strings.HasPrefix(rawID, "flutter/") && (!strings.HasSuffix(file.Spec.Source, ".dart.md") || !strings.HasSuffix(file.Spec.Destination, ".dart") || file.Language != "dart") {
				t.Fatalf("Flutter example must contain only typed Dart code: %#v", file.Spec)
			}
			if file.Spec.Format != "markdown-code" || !strings.HasSuffix(file.Spec.Source, ".md") || (file.Present && (file.Language == "" || len(file.DocumentContent) == 0)) {
				t.Fatalf("untyped official example %s", file.Spec.Source)
			}
			if file.Spec.Required && !file.Present {
				t.Fatalf("required file %s is absent from %s", file.Spec.Source, rawID)
			}
		}
		readme := filepath.ToSlash(filepath.Join(listed.Entries[index].Path, "README.md"))
		if _, err := fs.ReadFile(registrydata.FS, readme); err != nil {
			t.Fatalf("README missing for %s: %v", rawID, err)
		}
	}
}

func TestLookupMissingPattern(t *testing.T) {
	source, err := NewEmbeddedSource()
	if err != nil {
		t.Fatal(err)
	}
	id, _ := ParsePatternID("next/page@9999")
	if _, err := source.Lookup(context.Background(), id); !errors.Is(err, ErrPatternNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestEmbeddedLookupOwnsBundle(t *testing.T) {
	source, err := NewEmbeddedSource()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	const id PatternID = "next/page@1234"
	first, err := source.Lookup(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	first.Pattern.Bundle.Files[0].Content[0] ^= 1
	first.Pattern.Bundle.Manifest.Structure.Files[0].Source = "changed"
	second, err := source.Lookup(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if first.Pattern.Bundle.Files[0].Content[0] == second.Pattern.Bundle.Files[0].Content[0] ||
		second.Pattern.Bundle.Manifest.Structure.Files[0].Source == "changed" {
		t.Fatal("lookup modified cached bundle")
	}
}

func TestManifestLookupOwnsDataAndValidatesDirectory(t *testing.T) {
	ctx := context.Background()
	source, err := NewEmbeddedSource()
	if err != nil {
		t.Fatal(err)
	}
	resolver, err := NewResolver(source)
	if err != nil {
		t.Fatal(err)
	}
	first, err := resolver.ResolveManifest(ctx, "next/page@1234")
	if err != nil {
		t.Fatal(err)
	}
	first.Manifest.Structure.Files[0].Source = "changed"
	second, err := resolver.ResolveManifest(ctx, "next/page@1234")
	if err != nil || second.Manifest.Structure.Files[0].Source == "changed" {
		t.Fatalf("cached manifest changed: %v", err)
	}

	root := createRegistry(t, "test/item@1", "test/item/1", "first")
	directory, err := NewDirectorySource(root)
	if err != nil {
		t.Fatal(err)
	}
	resolver, err = NewResolver(directory, source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "test", "item", "1", "Example.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := resolver.ResolveManifest(ctx, "test/item@1"); err == nil || !strings.Contains(err.Error(), "required pattern file") {
		t.Fatalf("expected required-file error, got %v", err)
	}
}

func TestDirectorySource(t *testing.T) {
	root := createRegistry(t, "test/item@1", "test/item/1", "first")
	source, err := NewDirectorySource(root)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := ParsePatternID("test/item@1")
	result, err := source.Lookup(context.Background(), id)
	if err != nil || !strings.HasPrefix(result.Pattern.Source, "directory:") {
		t.Fatalf("unexpected directory lookup: %#v, %v", result, err)
	}
	if string(result.Pattern.Bundle.Files[0].Content) != "first" {
		t.Fatalf("unexpected bundle content: %#v", result.Pattern.Bundle.Files)
	}
}

func TestRegistryRejectsDuplicateUnsortedTraversalAndCorruption(t *testing.T) {
	t.Run("duplicate", func(t *testing.T) {
		root := createRegistry(t, "test/item@1", "test/item/1", "example")
		appendIndex(t, root, "  - id: test/item@1\n    version: 1.0.0\n    path: test/item/1\n")
		if _, err := NewDirectorySource(root); err == nil || !strings.Contains(err.Error(), "duplicate") {
			t.Fatalf("expected duplicate error, got %v", err)
		}
	})
	t.Run("unsorted", func(t *testing.T) {
		root := createRegistry(t, "test/zeta@1", "test/zeta/1", "zeta")
		secondRoot := filepath.Join(root, "test", "alpha", "1")
		writePattern(t, secondRoot, "test/alpha@1", "alpha")
		appendIndex(t, root, "  - id: test/alpha@1\n    version: 1.0.0\n    path: test/alpha/1\n")
		if _, err := NewDirectorySource(root); err == nil || !strings.Contains(err.Error(), "sorted") {
			t.Fatalf("expected sorted-index error, got %v", err)
		}
	})
	t.Run("traversal", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "index.yaml"), "schemaVersion: 1\npatterns:\n  - id: test/item@1\n    version: 1.0.0\n    path: ../outside\n")
		if _, err := NewDirectorySource(root); err == nil || !strings.Contains(err.Error(), "escapes") {
			t.Fatalf("expected traversal error, got %v", err)
		}
	})
	t.Run("missing required file", func(t *testing.T) {
		root := createRegistry(t, "test/item@1", "test/item/1", "example")
		if err := os.Remove(filepath.Join(root, "test", "item", "1", "Example.txt")); err != nil {
			t.Fatal(err)
		}
		if _, err := NewDirectorySource(root); err == nil || !strings.Contains(err.Error(), "required pattern file") {
			t.Fatalf("expected required-file error, got %v", err)
		}
	})
}

func TestSourceHonorsCanceledContext(t *testing.T) {
	source, err := NewEmbeddedSource()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	id, _ := ParsePatternID("next/page@1234")
	if _, err := source.Lookup(ctx, id); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestDirectorySourceRejectsSymlinkRoot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks on Windows may require Developer Mode")
	}
	root := createRegistry(t, "test/item@1", "test/item/1", "example")
	link := filepath.Join(t.TempDir(), "registry-link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	if _, err := NewDirectorySource(link); err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Fatalf("expected symlink root rejection, got %v", err)
	}
}

func TestPatternIDIsStrictAndCaseSensitive(t *testing.T) {
	for _, value := range []string{"Next/page@1", "next/page", "next/page@Feature"} {
		if _, err := ParsePatternID(value); err == nil {
			t.Fatalf("expected %q to be invalid", value)
		}
	}
}

func createRegistry(t *testing.T, id, registryPath, content string) string {
	t.Helper()
	root := t.TempDir()
	index := "schemaVersion: 1\npatterns:\n  - id: " + id + "\n    version: 1.0.0\n    path: " + registryPath + "\n"
	writeFile(t, filepath.Join(root, "index.yaml"), index)
	writePattern(t, filepath.Join(root, filepath.FromSlash(registryPath)), id, content)
	return root
}

func writePattern(t testing.TB, root, id, content string) {
	t.Helper()
	manifest := "schemaVersion: 1\nid: " + id + `
name: Test item
type: pattern
version: 1.0.0
structure:
  root: "{{Name}}"
  files:
    - source: Example.txt
      destination: "{{Name}}.txt"
      required: true
allowedChanges: [content]
preserve: [file-type]
`
	writeFile(t, filepath.Join(root, "manifest.yaml"), manifest)
	writeFile(t, filepath.Join(root, "Example.txt"), content)
	writeFile(t, filepath.Join(root, "README.md"), "# Test pattern\n")
}

func writeFile(t testing.TB, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func appendIndex(t *testing.T, root, content string) {
	t.Helper()
	path := filepath.Join(root, "index.yaml")
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(content); err != nil {
		t.Fatal(err)
	}
}
