// Package registrydata contains the official offline registry shipped with arc.
package registrydata

import "embed"

// FS contains the registry index and its pattern files.
//
// The targets and Expo variants include underscore-prefixed entrypoint documents.
//
//go:embed index.yaml all:r-targets-keras all:r-targets-minimal astro discordjs dotnet dotnet-efcore dotnet-multiproject all:expo-examples-collection flutter flutter-actions-mvvm flutter-layered-states flutter-riverpod-mvvm flutter-tdd-clean go-book-clean go-clean-template go-feature-clean go-realworld-clean go-service-pattern laravel-domain-ddd laravel-hexagonal laravel-kanban-ddd nestjs next next-feature php-action-ddd php-cqrs-ddd python r-golem-showcase r-nhs-shiny r-shiny-quarto react react-tailwind rn-ignite-boilerplate rn-mattermost-offline all:rn-obytes-expo rn-social-query rust-tauri-generator spring-boot spring-boot-reactive-mongo swift-architecture-comparison swift-combine-clean swift-tca-features swift-viper-swinject swiftui-service-mvvm tauri-v1-model tauri-v2-desktop tauri-v2-starter rules
var FS embed.FS
