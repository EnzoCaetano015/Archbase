import catalogDocuments from "./generated/catalog.json" with { type: "json" };
export type Section = {
    id: string;
    title: string;
    body: string;
    code?: string;
    language?: string;
    links?: Array<{
        label: string;
        href: string;
    }>;
    callout?: string;
};
export type DocPage = {
    slug: string;
    title: string;
    description: string;
    group: string;
    sections: Section[];
    source?: string;
};
export type NavGroup = {
    title: string;
    pages: Array<{
        title: string;
        slug: string;
    }>;
};
const sourceRoot = "https://github.com/EnzoCaetano015/Archbase/blob/main/";
const navSpec: Array<[
    string,
    Array<[
        string,
        string
    ]>
]> = [
    [
        "Start here",
        [
            ["Introduction", "introduction"],
            ["Quick start", "quick-start"],
            ["Installation & updates", "installation"],
        ],
    ],
    [
        "Guides",
        [
            ["Patterns, rules & scopes", "concepts"],
            ["CLI & registries", "cli"],
            ["Agent instructions", "agents"],
            ["Read-only MCP", "mcp-setup"],
            ["Cursor Agent", "cursor-agent"],
        ],
    ],
    [
        "Catalog",
        [
            ["Overview", "catalog"],
        ],
    ],
    ["Skills", [["Skills & availability", "skills"]]],
    [
        "Reference",
        [
            ["Schemas", "schemas"],
            ["Project & privacy", "project"],
        ],
    ],
];
const basePages: DocPage[] = [
    {
        slug: "introduction",
        title: "Introduction",
        description: "Make architecture conventions explicit for developers and AI coding agents.",
        group: "Getting started",
        source: "README.md",
        sections: [
            {
                id: "what-is-archbase",
                title: "What is Archbase?",
                body: "Archbase is an open-source Go CLI for sharing reusable code patterns and architecture rules. It gives humans and AI agents one explicit source for the conventions that already shape a project.",
            },
            {
                id: "four-parts",
                title: "Four complementary parts",
                body: "The CLI manages patterns and rules, diagnoses configuration, verifies explicit checks and plans migrations. The public catalog provides independent architecture references. The standard MCP exposes read-only context; the dedicated Cursor Agent stages changes for trusted confirmation. Skills add guided orientation, audit, planning and review workflows.",
            },
            {
                id: "what-it-is-not",
                title: "What Archbase does not replace",
                body: "Archbase does not replace your framework or impose a complete application. Patterns describe how a type of code is structured; rules describe responsibilities, paths, layer relationships, dependency constraints, and pattern associations.",
                callout: "Catalog conventions are starting points. Adopt them deliberately and customize local copies when the project requires it.",
            },
        ],
    },
    {
        slug: "installation",
        title: "Installation",
        description: "Install the official Linux build or preview builds for macOS and Windows.",
        group: "Getting started",
        source: "docs/installation.md",
        sections: [
            {
                id: "linux",
                title: "Linux — official channel",
                body: "Run the official installer. It selects the compatible release and verifies the downloaded artifact before installation.",
                code: "curl -fsSL https://archbase.caetanodev.com/install.sh | sh",
                language: "bash",
            },
            {
                id: "other-platforms",
                title: "macOS and Windows previews",
                body: "macOS and Windows binaries are preview builds without signing or certification. Review the release notes and checksums before installing them manually.",
                callout: "Do not bypass platform warnings without first verifying the checksum against the public release.",
            },
            {
                id: "verify",
                title: "Verify and update",
                body: "Confirm the executable and check for a newer stable release without changing the installation.",
                code: "arc version\narc update --check",
                language: "bash",
            },
            {
                id: "remove",
                title: "Manual installation and removal",
                body: "Release assets and checksums are published with each release. Place the verified executable on your PATH for a manual installation. Removing that executable uninstalls the CLI; Archbase does not modify project files during an update.",
            },
        ],
    },
    {
        slug: "quick-start",
        title: "Quick start",
        description: "Go from installation to resolved architecture context in a few commands.",
        group: "Getting started",
        source: "docs/getting-started.md",
        sections: [
            {
                id: "open",
                title: "1. Open Archbase",
                body: "Running arc without a subcommand opens the interactive terminal interface when the terminal is compatible.",
                code: "arc\narc version",
                language: "bash",
            },
            {
                id: "add",
                title: "2. Add a pattern",
                body: "Install a catalog pattern into the current project. arc add and arc create use the invocation directory as project root unless --project-root is provided.",
                code: "arc add next/page@1234 .",
                language: "bash",
            },
            {
                id: "resolve",
                title: "3. Resolve for a path",
                body: "Resolution reads .archbase/scopes.yaml and chooses the most specific matching directory scope.",
                code: "arc resolve src/pages/Home.tsx\narc inspect next/page@1234",
                language: "bash",
            },
            {
                id: "rules",
                title: "4. Adopt architecture rules",
                body: "Inspect a rule before adding it. Agent exports keep canonical rules under .archbase/rules/ and maintain a native index for the selected agent.",
                code: "arc rules list\narc rules inspect architecture/next-modular@1\narc rules add architecture/next-modular@1 --format agents",
                language: "bash",
            },
            {
                id: "next",
                title: "5. Connect an agent",
                body: "Export a native rule index, start the optional read-only MCP server, or use an Archbase skill for a guided workflow. These paths complement each other.",
            },
        ],
    },
    {
        slug: "terminal-ui",
        title: "Terminal UI",
        description: "Navigate the interactive terminal or switch to plain text output.",
        group: "Getting started",
        source: "docs/terminal-ui.md",
        sections: [
            {
                id: "launch",
                title: "Interactive mode",
                body: "Run arc in a compatible terminal to open the interface. Ctrl+P opens the command palette and Esc returns to the previous view.",
                code: "arc",
                language: "bash",
            },
            {
                id: "plain",
                title: "Plain output",
                body: "Use --plain when an interactive terminal is not desirable. Redirected output remains plain text so commands work in scripts and pipelines.",
                code: "arc --plain\narc rules list > rules.txt",
                language: "bash",
            },
            {
                id: "boundaries",
                title: "Command availability",
                body: "Source builds include arc doctor for configuration diagnostics and arc verify for architecture checks. Check your installed release for command availability.",
                callout: "For exact flags, use the command help shipped with your installed release.",
            },
        ],
    },
    {
        slug: "patterns",
        title: "Patterns",
        description: "Patterns define how one type of code is structured.",
        group: "Core concepts",
        source: "docs/workspace.md",
        sections: [
            {
                id: "definition",
                title: "A focused code reference",
                body: "A pattern can describe pages, components, controllers, services, repositories, schemas, hooks, or another recurring type of code. It is not a complete application, feature generator, or product boilerplate.",
            },
            {
                id: "identity",
                title: "Stable identifiers",
                body: "PatternIDs use stack/type@id. The suffix identifies the entry; its semantic version is a separate manifest field.",
                code: "next/page@1234",
                language: "text",
            },
            {
                id: "inspect",
                title: "Inspect before adopting",
                body: "Inspect the manifest and declared files before adding a pattern to a scope.",
                code: "arc inspect next/page@1234\narc add next/page@1234 .",
                language: "bash",
            },
        ],
    },
    {
        slug: "architecture-rules",
        title: "Architecture rules",
        description: "Rules define responsibilities, paths, relationships, constraints, and pattern associations.",
        group: "Core concepts",
        source: "docs/rules.md",
        sections: [
            {
                id: "definition",
                title: "Project-level conventions",
                body: "Rules explain where code belongs, what each layer owns, which dependencies are allowed, and which patterns apply to paths. They reference patterns by identifier rather than duplicating every code example.",
            },
            {
                id: "identity",
                title: "Rule identifiers",
                body: "Architecture rules are versioned independently.",
                code: "architecture/next-feature-app-router@1",
                language: "text",
            },
            {
                id: "storage",
                title: "Canonical storage",
                body: "Added rules are stored once in .archbase/rules/. Agent-specific files receive indexes that point back to this canonical source.",
            },
        ],
    },
    {
        slug: "scopes-and-resolution",
        title: "Scopes and resolution",
        description: "Resolve the active pattern from the most specific matching directory scope.",
        group: "Core concepts",
        source: "docs/workspace.md",
        sections: [
            {
                id: "configuration",
                title: "Central configuration",
                body: "All scope declarations live in the project workspace.",
                code: ".archbase/scopes.yaml",
                language: "text",
            },
            {
                id: "precedence",
                title: "Most specific scope wins",
                body: "A scope for src/pages/admin can replace the pattern that applies in src/pages. Resolution is deterministic and based on directory specificity.",
            },
            {
                id: "errors",
                title: "Invalid scopes fail visibly",
                body: "An invalid matching scope produces a visible error. Archbase does not silently fall back to an ancestor, because that could expose the wrong architecture guidance.",
                callout: "Fix the invalid scope before relying on resolution or MCP output.",
            },
        ],
    },
    {
        slug: "local-customization",
        title: "Local customization",
        description: "Adapt catalog guidance without changing another scope or the public source.",
        group: "Core concepts",
        source: "docs/workspace.md",
        sections: [
            {
                id: "precedence",
                title: "Local copies take precedence",
                body: "A project-local customization overrides its catalog source during resolution.",
            },
            {
                id: "isolation",
                title: "Copies are independent",
                body: "Each scope keeps an independent pattern copy. Editing one copy does not automatically change the same pattern installed in another scope.",
            },
            {
                id: "agent-context",
                title: "Preserved for agents",
                body: "CLI inspection and read-only MCP tools expose the resolved local copy and preserve its source information.",
            },
        ],
    },
    {
        slug: "typed-markdown",
        title: "Typed Markdown examples",
        description: "Keep compilable-looking references outside normal project compilation entries.",
        group: "Core concepts",
        source: "docs/workspace.md",
        sections: [
            {
                id: "files",
                title: "Explicit example types",
                body: "Examples are Markdown documents named for the code they contain.",
                code: "Example.tsx.md\napplication.ts.md\ncontroller.cs.md",
                language: "text",
            },
            {
                id: "fences",
                title: "Language-aware code fences",
                body: "Each document contains code fences with an explicit language. This keeps references readable and prevents them from entering the normal build.",
            },
            {
                id: "mcp",
                title: "MCP extraction",
                body: "The MCP can return extracted code from typed Markdown while preserving the document origin.",
            },
        ],
    },
    {
        slug: "mcp-setup",
        title: "MCP setup",
        description: "Expose project architecture over a read-only stdio server.",
        group: "AI agent integrations",
        source: "docs/mcp.md",
        sections: [
            {
                id: "serve",
                title: "Start the server",
                body: "The MCP transport is stdio. Point it at the project root whose scopes and local copies it should resolve.",
                code: "arc mcp serve --project-root .",
                language: "bash",
            },
            {
                id: "configure",
                title: "Client configuration",
                body: "Use an absolute project path in the client configuration.",
                code: '{\n  "mcpServers": {\n    "archbase": {\n      "command": "arc",\n      "args": ["mcp", "serve", "--project-root", "/absolute/path/to/project"]\n    }\n  }\n}',
                language: "json",
            },
            {
                id: "safety",
                title: "Read-only by design",
                body: "The server is confined to the project root, rejects traversal and symlink escapes, reports errors visibly, and preserves local customizations. It cannot install patterns, export rules, or modify project code.",
            },
        ],
    },
    {
        slug: "mcp-tools",
        title: "MCP tools and boundaries",
        description: "The six read-only tools available to compatible agents.",
        group: "AI agent integrations",
        source: "docs/mcp.md",
        sections: [
            {
                id: "catalog-tools",
                title: "Catalog tools",
                body: "search_patterns searches the catalog. get_pattern returns a pattern manifest. get_pattern_files returns files declared by that manifest.",
            },
            {
                id: "project-tools",
                title: "Project tools",
                body: "resolve_pattern resolves the pattern for a path. get_scope_rules returns rules for the resolved context. list_project_scopes lists configured project scopes.",
            },
            {
                id: "boundaries",
                title: "Security boundaries",
                body: "Every project operation stays under the configured root. Traversal and symlink escapes are rejected, and an invalid scope remains an explicit error.",
                callout: "MCP is context delivery, not automation: it does not write files, install entries, or export agent instructions.",
            },
        ],
    },
];
export const catalogFamilies = [
    {
        slug: "flutter-layered-states",
        name: "Flutter clean layers with alternative state adapters",
        focus: "Shared domain/data layers with six independent presentation examples: BLoC, Cubit, GetIt, MobX, Provider and Riverpod.",
        rules: ["architecture/flutter-layered-states@1"],
    },
    {
        slug: "flutter-actions-mvvm",
        name: "Flutter GetX MVVM actions",
        focus: "Feature modules split actions, GetX view models, bindings, views and data services, with a central action presenter.",
        rules: ["architecture/flutter-actions-mvvm@1"],
    },
    {
        slug: "flutter-riverpod-mvvm",
        name: "Flutter clean Riverpod MVVM",
        focus: "Domain contracts and use cases feed data repositories and feature-scoped Riverpod AsyncNotifier view models.",
        rules: ["architecture/flutter-riverpod-mvvm@1"],
    },
    {
        slug: "flutter-tdd-clean",
        name: "Flutter feature-first TDD clean architecture",
        focus: "Feature-local domain/data/presentation with Either failures, network-aware caching, callable use cases and boundary tests.",
        rules: ["architecture/flutter-tdd-clean@1"],
    },
    {
        slug: "swift-tca-features",
        name: "Swift Composable Architecture features",
        focus: "Reducer-owned observable state and actions, dependency-driven cancellable effects, Store views and TestStore behavior checks.",
        rules: ["architecture/swift-tca-features@1"],
    },
    {
        slug: "swiftui-service-mvvm",
        name: "SwiftUI actor-service MVVM",
        focus: "Decodable models, typed REST loading, actor services and MainActor ObservableObject feature view models.",
        rules: ["architecture/swiftui-service-mvvm@1"],
    },
    {
        slug: "swift-combine-clean",
        name: "Swift Combine clean Input/Output MVVM",
        focus: "Domain use-case protocols, data gateways and transform-style view models with cancellation ownership.",
        rules: ["architecture/swift-combine-clean@1"],
    },
    {
        slug: "swift-viper-swinject",
        name: "Swift VIPER Swinject scene assembly",
        focus: "Scene contracts, interactor, presenter, router and Swinject assembly with a weak view boundary.",
        rules: ["architecture/swift-viper-swinject@1"],
    },
    {
        slug: "swift-architecture-comparison",
        name: "Swift iOS architecture comparison",
        focus: "Eight independent weather-scene demonstrations: MVC, MVP, closure MVVM, subject MVVM, RxSwift MVVM, Reactor, RxFeedback and VIPER.",
        rules: ["architecture/swift-architecture-comparison@1"],
    },
    {
        slug: "rn-ignite-boilerplate",
        name: "React Native Ignite context boilerplate",
        focus: "The embedded boilerplate separates context state, native screens, typed React Navigation and Apisauce services.",
        rules: ["architecture/rn-ignite-boilerplate@1"],
    },
    {
        slug: "rn-social-query",
        name: "React Native social query architecture",
        focus: "Session-scoped client contexts, server-state queries and mutations, cursor feeds and thin native views.",
        rules: ["architecture/rn-social-query@1"],
    },
    {
        slug: "rn-obytes-expo",
        name: "React Native Obytes feature-oriented Expo",
        focus: "Expo Router entry files delegate to feature screens and feature-local react-query-kit contracts.",
        rules: ["architecture/rn-obytes-expo@1"],
    },
    {
        slug: "rn-mattermost-offline",
        name: "React Native server-scoped offline data",
        focus: "Server-scoped remote actions, local database operators, observable queries and native subscription lifetimes.",
        rules: ["architecture/rn-mattermost-offline@1"],
    },
    {
        slug: "expo-examples-collection",
        name: "Expo routing and platform example collection",
        focus: "Independent Expo examples demonstrating file routing, explicit React Navigation, platform components and server API routes.",
        rules: ["architecture/expo-examples-collection@1"],
    },

    {
        slug: "go-book-clean",
        name: "Go book API clean layers",
        focus: "Entity and application-owned repository ports with use-case packages, outer handlers and versioned persistence adapters.",
        rules: ["architecture/go-book-clean@1"],
    },
    {
        slug: "go-feature-clean",
        name: "Go feature-local clean architecture",
        focus: "Feature-local entities, role-sized ports, application DTOs and versioned HTTP delivery under internal/app.",
        rules: ["architecture/go-feature-clean@1"],
    },
    {
        slug: "go-service-pattern",
        name: "Go service and repository pattern",
        focus: "Central interfaces, models, services, controllers and explicit service-container wiring.",
        rules: ["architecture/go-service-pattern@1"],
    },
    {
        slug: "go-realworld-clean",
        name: "Go RealWorld interactor and adapters",
        focus: "Domain types and uc interactor contracts implemented by separately named implem adapters.",
        rules: ["architecture/go-realworld-clean@1"],
    },
    {
        slug: "go-clean-template",
        name: "Go multi-transport clean template",
        focus: "Internal entities, repository contracts, feature use cases, transport controllers and application composition.",
        rules: ["architecture/go-clean-template@1"],
    },
    {
        slug: "laravel-kanban-ddd",
        name: "Laravel Kanban bounded-context DDD",
        focus: "A Laravel host under apps with bounded contexts under src/Kanban, command handlers, domain events and Eloquent adapters.",
        rules: ["architecture/laravel-kanban-ddd@1"],
    },
    {
        slug: "laravel-hexagonal",
        name: "Laravel modular hexagonal ports",
        focus: "Module-local domain entities, inbound/outbound application ports and infrastructure adapters.",
        rules: ["architecture/laravel-hexagonal@1"],
    },
    {
        slug: "laravel-domain-ddd",
        name: "Laravel app-layer DDD",
        focus: "Application DTOs and use cases, domain entities and repositories, and mapped infrastructure inside app.",
        rules: ["architecture/laravel-domain-ddd@1"],
    },
    {
        slug: "php-action-ddd",
        name: "PHP action-bus DDD",
        focus: "Run-style application actions, domain repositories and an infrastructure action-bus transaction boundary.",
        rules: ["architecture/php-action-ddd@1"],
    },
    {
        slug: "php-cqrs-ddd",
        name: "PHP bounded-context CQRS DDD",
        focus: "Context-local aggregates, command/query handlers, event subscribers and separate application hosts.",
        rules: ["architecture/php-cqrs-ddd@1"],
    },
    {
        slug: "r-shiny-quarto",
        name: "R packaged Shiny, targets and Quarto",
        focus: "Packaged Shiny modules coordinated with analysis contracts, config-driven targets generation and report rendering.",
        rules: ["architecture/r-shiny-quarto@1"],
    },
    {
        slug: "r-golem-showcase",
        name: "R golem legacy-module showcase",
        focus: "A minimal golem package pairing namespaced UI with legacy callModule server functions.",
        rules: ["architecture/r-golem-showcase@1"],
    },
    {
        slug: "r-nhs-shiny",
        name: "R golem accessible dashboard modules",
        focus: "A packaged dashboard with moduleServer modules, accessible UI helpers and nested download modules.",
        rules: ["architecture/r-nhs-shiny@1"],
    },
    {
        slug: "r-targets-minimal",
        name: "R minimal targets analysis",
        focus: "An explicit targets DAG separating tracked input files, analysis helpers and report rendering.",
        rules: ["architecture/r-targets-minimal@1"],
    },
    {
        slug: "r-targets-keras",
        name: "R targets branched Keras training",
        focus: "A targets DAG branching over hyperparameters with training-only preprocessing and model file artifacts.",
        rules: ["architecture/r-targets-keras@1"],
    },
    {
        slug: "tauri-v2-desktop",
        name: "Tauri v2 typed desktop commands",
        focus: "A Rust library composition root, command modules, shared serializable types and Specta command bindings.",
        rules: ["architecture/tauri-v2-desktop@1"],
    },
    {
        slug: "tauri-v1-model",
        name: "Tauri v1 backend-model IPC",
        focus: "A Tauri 1 binary with typed IPC parameter/response contracts and backend model-controller state.",
        rules: ["architecture/tauri-v1-model@1"],
    },
    {
        slug: "tauri-v2-starter",
        name: "Tauri v2 desktop lifecycle starter",
        focus: "Managed dirty state, explicit close confirmation, command modules and window-event lifecycle handling.",
        rules: ["architecture/tauri-v2-starter@1"],
    },
    {
        slug: "rust-tauri-generator",
        name: "Rust Tauri project generator",
        focus: "A Rust scaffolding CLI with version selection, parsed template manifests, rendering plans and explicit file writes.",
        rules: ["architecture/rust-tauri-generator@1"],
    },

    {
        slug: "nextjs",
        name: "Next.js",
        focus: "Modular or feature-oriented App Router organization, including explicit server/client boundaries.",
        rules: [
            "architecture/next-modular@1",
            "architecture/next-feature-app-router@1",
        ],
    },
    {
        slug: "react",
        name: "React",
        focus: "Vite projects organized around pages, components, hooks, and optional Tailwind conventions.",
        rules: [
            "architecture/react-vite-modular@1",
            "architecture/react-tailwind-modular@1",
        ],
    },
    {
        slug: "nestjs",
        name: "NestJS",
        focus: "Nest modules and services with explicit Prisma persistence responsibilities.",
        rules: ["architecture/nestjs-prisma-modular@1"],
    },
    {
        slug: "flutter",
        name: "Flutter",
        focus: "Flutter Provider with feature pages, API services, schemas, shared widgets and state ownership.",
        rules: ["architecture/flutter-provider-layered@1"],
    },
    {
        slug: "spring-boot",
        name: "Spring Boot",
        focus: "Layered Spring applications, with separate guidance for reactive MongoDB projects.",
        rules: [
            "architecture/spring-boot-layered@1",
            "architecture/spring-boot-reactive-mongo@1",
        ],
    },
    {
        slug: "dotnet",
        name: ".NET",
        focus: "Layered, EF Core, and multi-project variants with explicit project-reference direction.",
        rules: [
            "architecture/dotnet-layered@1",
            "architecture/dotnet-efcore-layered@1",
            "architecture/dotnet-multiproject@1",
        ],
    },
    {
        slug: "fastapi",
        name: "FastAPI",
        focus: "Python services split into routers, services, repositories, and schemas.",
        rules: ["architecture/python-fastapi-modular@1"],
    },
    {
        slug: "astro",
        name: "Astro",
        focus: "Content-driven sites with collections, layouts, and deliberate client hydration.",
        rules: ["architecture/astro-content-site@1"],
    },
    {
        slug: "discordjs",
        name: "Discord.js",
        focus: "Music bot organization with commands, events, services, and player boundaries.",
        rules: ["architecture/discordjs-music-bot@1"],
    },
];
export const catalogGroups = [
    { title: "Web & APIs", slugs: ["nextjs", "react", "nestjs", "spring-boot", "dotnet", "fastapi", "astro", "discordjs"] },
    { title: "Flutter", slugs: ["flutter", "flutter-layered-states", "flutter-actions-mvvm", "flutter-riverpod-mvvm", "flutter-tdd-clean"] },
    { title: "Go", slugs: ["go-book-clean", "go-feature-clean", "go-service-pattern", "go-realworld-clean", "go-clean-template"] },
    { title: "PHP & Laravel", slugs: ["laravel-kanban-ddd", "laravel-hexagonal", "laravel-domain-ddd", "php-action-ddd", "php-cqrs-ddd"] },
    { title: "R & analytics", slugs: ["r-shiny-quarto", "r-golem-showcase", "r-nhs-shiny", "r-targets-minimal", "r-targets-keras"] },
    { title: "Rust & Tauri", slugs: ["tauri-v1-model", "tauri-v2-desktop", "tauri-v2-starter", "rust-tauri-generator"] },
    { title: "React Native & Expo", slugs: ["rn-ignite-boilerplate", "rn-social-query", "rn-obytes-expo", "rn-mattermost-offline", "expo-examples-collection"] },
    { title: "Swift & iOS", slugs: ["swift-tca-features", "swiftui-service-mvvm", "swift-combine-clean", "swift-viper-swinject", "swift-architecture-comparison"] },
];
export const catalogStats = {
    variants: catalogFamilies.length,
    rules: catalogDocuments.length,
    patterns: new Set(catalogDocuments.flatMap(rule => rule.examples.map(example => example.patternId))).size,
    examples: catalogDocuments.reduce((count, rule) => count + rule.examples.length, 0),
};
export const navGroups: NavGroup[] = navSpec.flatMap(([title, items]) => [
    { title, pages: items.map(([pageTitle, slug]) => ({ title: pageTitle, slug })) },
    ...(title === "Catalog" ? catalogGroups.map(group => ({
        title: `Catalog · ${group.title}`,
        pages: group.slugs.map(slug => {
            const family = catalogFamilies.find(family => family.slug === slug)!;
            return { title: family.name, slug: `catalog-${slug}` };
        }),
    })) : []),
]);
const catalogPages: DocPage[] = catalogFamilies.map((family) => ({
    slug: `catalog-${family.slug}`,
    title: family.name,
    description: family.focus,
    group: "Catalog",
    source: "registry/rules/index.yaml",
    sections: [
        { id: "scope", title: "Scope and organization", body: family.focus },
        ...catalogDocuments.filter(rule => family.rules.includes(rule.id)).map(rule => ({
            id: `reference-${rule.id.replace(/[^a-z0-9-]/g, "-")}`,
            title: rule.name,
            body: rule.adaptations || rule.description,
            callout: rule.reference ? `Source reference: ${rule.reference}. This is a structural adaptation, not a complete application installer.` : undefined,
            links: [{ label: "Source evidence, adaptations and adoption limits", href: rule.notesUrl }],
        })),
        {
            id: "variants",
            title: "Available architecture rules",
            body: `Choose the variant that matches the project. Variants are alternatives, not cumulative requirements.`,
            code: family.rules.join("\n"),
            language: "text",
        },
        {
            id: "adopt",
            title: "Inspect and adopt",
            body: "Inspect the canonical rule and its related pattern identifiers before adding it to the project.",
            code: `arc rules inspect ${family.rules[0]}\narc rules add ${family.rules[0]} --format agents`,
            language: "bash",
        },
        {
            id: "limits",
            title: "Limits and local changes",
            body: "The rule is a reusable baseline. Keep framework-specific details current and use local customization when project constraints differ. A local copy takes precedence without changing the catalog.",
        },
    ],
}));
export const skills = [
    {
        slug: "architecture-starter",
        name: "Architecture Starter",
        family: "Foundation",
        version: "0.2.0",
        price: "Free",
        status: "Published",
        url: "https://www.agensi.io/skills/archbase-architecture-starter",
        summary: "Identifies stack and organization, explains applicable conventions, and suggests evidence-based next steps without requiring arc.",
    },
    {
        slug: "nextjs-auditor",
        name: "Next.js Architecture Auditor",
        family: "Auditor",
        version: "0.2.0",
        price: "US$9 one-time",
        status: "Published",
        url: "https://www.agensi.io/skills/archbase-next-js-architecture-auditor",
        summary: "Audits server/client boundaries, App Router placement, features, and dependency direction.",
    },
    {
        slug: "react-auditor",
        name: "React Auditor",
        family: "Auditor",
        version: "0.1.0",
        price: "US$9 one-time",
        status: "Published",
        url: "https://agensi.io/skills/archbase-react-architecture-auditor",
        summary: "Reviews pages, hooks, controllers, components, and modular boundaries.",
    },
    {
        slug: "nestjs-auditor",
        name: "NestJS Auditor",
        family: "Auditor",
        version: "0.1.0",
        price: "US$9 one-time",
        status: "Published",
        url: "https://agensi.io/skills/archbase-nestjs-architecture-auditor",
        summary: "Reviews modules, services, controllers, and Prisma persistence responsibilities.",
    },
    {
        slug: "flutter-auditor",
        name: "Flutter Auditor",
        family: "Auditor",
        version: "0.1.0",
        price: "US$9 one-time",
        status: "Published",
        url: "https://agensi.io/skills/archbase-flutter-architecture-auditor",
        summary: "Reviews Provider state ownership, feature pages, services, schemas and lifecycle boundaries.",
    },
    {
        slug: "spring-boot-auditor",
        name: "Spring Boot Auditor",
        family: "Auditor",
        version: "0.1.0",
        price: "US$9 one-time",
        status: "Published",
        url: "https://agensi.io/skills/archbase-spring-boot-architecture-auditor",
        summary: "Reviews persistence choices, controllers, services, repositories, and layer direction.",
    },
    {
        slug: "dotnet-auditor",
        name: ".NET Auditor",
        family: "Auditor",
        version: "0.1.0",
        price: "US$9 one-time",
        status: "Published",
        url: "https://agensi.io/skills/archbase-net-architecture-auditor",
        summary: "Reviews project references, composition roots, persistence, and multi-project boundaries.",
    },
    {
        slug: "fastapi-auditor",
        name: "FastAPI Auditor",
        family: "Auditor",
        version: "0.1.0",
        price: "US$9 one-time",
        status: "Published",
        url: "https://agensi.io/skills/archbase-fastapi-architecture-auditor",
        summary: "Reviews routers, services, repositories, schemas, and dependency direction.",
    },
    {
        slug: "astro-auditor",
        name: "Astro Auditor",
        family: "Auditor",
        version: "0.1.0",
        price: "US$9 one-time",
        status: "Published",
        url: "https://agensi.io/skills/archbase-astro-architecture-auditor",
        summary: "Reviews content collections, layouts, components, and client hydration boundaries.",
    },
    {
        slug: "migration-planner",
        name: "Refactoring & Migration Planner",
        family: "Planning",
        version: "0.1.0",
        price: "US$15 one-time",
        status: "Published",
        url: "https://agensi.io/skills/archbase-refactoring-migration-planner",
        summary: "Builds an incremental plan with dependencies, verification gates, and rollback boundaries. Initial references cover Next.js.",
    },
    {
        slug: "pr-architecture-guard",
        name: "PR Architecture Guard",
        family: "Review",
        version: "0.1.0",
        price: "US$15 one-time",
        status: "Published",
        url: "https://agensi.io/skills/archbase-pr-architecture-guard",
        summary: "Reviews BASE/HEAD diffs and separates regressions, fixes, and pre-existing debt without publishing or changing files.",
    },
] as const;
const skillPages: DocPage[] = skills.map((skill) => ({
    slug: skill.slug,
    title: skill.name,
    description: skill.summary,
    group: "Skills",
    source: "docs/skills.md",
    sections: [
        { id: "purpose", title: "Purpose", body: skill.summary },
        {
            id: "availability",
            title: "Availability",
            body: `${skill.status} on Agensi · skill content ${skill.version} · ${skill.price}.`,
            links: [
                {
                    label: skill.price === "Free"
                        ? "Use free Starter on Agensi"
                        : "View on Agensi",
                    href: skill.url,
                },
            ],
        },
        {
            id: "output",
            title: skill.family === "Auditor" ? "Audit output" : "Workflow boundaries",
            body: skill.family === "Auditor"
                ? "The Markdown report records inspected scope, baseline, confirmed findings, suspicions, non-analyzable checks, file or line evidence, applicable rules, justified severity, ordered recommendations, and limitations. It does not assign an arbitrary score or modify code."
                : skill.slug === "migration-planner"
                    ? "The planner proposes an incremental sequence; it does not execute the migration or claim unrestricted support for every stack."
                    : skill.slug === "pr-architecture-guard"
                        ? "The guard does not publish reviews, approve or merge pull requests, or alter files automatically."
                        : "The starter provides orientation rather than an exhaustive architecture audit.",
        },
        {
            id: "evaluation",
            title: "Evaluation context",
            body: skill.slug === "architecture-starter" || skill.slug === "nextjs-auditor"
                ? "Evaluated locally with Codex CLI across 30 real scenarios and supplied snapshots. This is not framework certification or proof of delivery behavior in every agent."
                : skill.family === "Auditor"
                    ? "Evaluated locally across 30 real scenarios with Codex CLI and supplied snapshots. This does not certify other agents."
                    : skill.slug === "migration-planner"
                        ? "Evaluated locally across 6 real scenarios with initial Next.js references."
                        : "Evaluated locally across 12 diff and BASE/HEAD snapshot scenarios.",
        },
    ],
}));
const simple: Record<string, {
    description: string;
    sections: Section[];
    source?: string;
}> = {
    "workspace-layout": {
        description: "Understand canonical local storage for scopes, patterns, and rules.",
        source: "docs/workspace.md",
        sections: [
            {
                id: "root",
                title: "Project root",
                body: "Commands use the invocation directory as the project root unless --project-root is explicit.",
            },
            {
                id: "archbase-directory",
                title: "The .archbase directory",
                body: "Scopes are configured in .archbase/scopes.yaml and canonical architecture rules are stored under .archbase/rules/.",
            },
            {
                id: "ownership",
                title: "Keep generated indexes separate",
                body: "Agent-native indexes can be synchronized without duplicating the rule source or overwriting unrelated instructions.",
            },
        ],
    },
    "cli-overview": {
        description: "Use arc interactively or through explicit text commands.",
        source: "docs/getting-started.md",
        sections: [
            {
                id: "modes",
                title: "Interactive and plain modes",
                body: "arc opens the terminal UI. arc --plain keeps output textual for scripts and limited terminals.",
            },
            {
                id: "roots",
                title: "Project root behavior",
                body: "arc add and arc create start from the invocation directory unless --project-root is set.",
            },
            {
                id: "help",
                title: "Version-specific help",
                body: "Use the help bundled with your release for its exact flags. Run arc verify --help for architecture checks and arc migrate plan --help for migration options.",
            },
        ],
    },
    "pattern-commands": {
        description: "Add, create, inspect, resolve, and remove pattern references.",
        source: "docs/getting-started.md",
        sections: [
            {
                id: "inspect-add",
                title: "Inspect and add",
                body: "Inspect a pinned catalog identifier, then add it to a project scope.",
                code: "arc inspect next/page@1234\narc add next/page@1234 .",
                language: "bash",
            },
            {
                id: "resolve",
                title: "Resolve",
                body: "Resolve reports the pattern active for a concrete path.",
                code: "arc resolve src/pages/Home.tsx",
                language: "bash",
            },
            {
                id: "roots",
                title: "Root selection",
                body: "Add and create default to the invocation directory. Pass --project-root only when the intended root is elsewhere.",
            },
        ],
    },
    "rule-commands": {
        description: "Inspect, add, export, and remove architecture rules.",
        source: "docs/rules.md",
        sections: [
            {
                id: "read",
                title: "List and inspect",
                body: "Review rule content and references before adoption.",
                code: "arc rules list\narc rules inspect architecture/next-modular@1",
                language: "bash",
            },
            {
                id: "export",
                title: "Add with an agent format",
                body: "Available native index formats include agents, claude, cursor, and copilot.",
                code: "arc rules add architecture/next-modular@1 --format agents\narc rules add architecture/next-modular@1 --format claude",
                language: "bash",
            },
            {
                id: "remove",
                title: "Remove",
                body: "Remove the canonical project rule and let Archbase synchronize formats that were activated.",
                code: "arc remove architecture/next-modular@1",
                language: "bash",
            },
        ],
    },
    "registry-configuration": {
        description: "Understand the public indexes that describe available patterns and rules.",
        source: "docs/registry.md",
        sections: [
            {
                id: "indexes",
                title: "Public indexes",
                body: "registry/index.yaml indexes patterns and registry/rules/index.yaml indexes architecture rules.",
            },
            {
                id: "pinned",
                title: "Pinned references",
                body: "Entry IDs and semantic versions are separate. Pin a registry revision to keep a reviewed catalog reproducible.",
            },
            {
                id: "local",
                title: "Local precedence",
                body: "Local copies override catalog content without mutating the public registry.",
            },
        ],
    },
    "updating-cli": {
        description: "Check and apply explicit CLI updates.",
        source: "docs/installation.md",
        sections: [
            {
                id: "commands",
                title: "Explicit update commands",
                body: "Check first or update directly.",
                code: "arc update --check\narc update",
                language: "bash",
            },
            {
                id: "behavior",
                title: "Updater behavior",
                body: "The updater verifies the download and replaces the executable in the current installation.",
            },
            {
                id: "limits",
                title: "What it does not change",
                body: "Updates do not modify projects or PATH, and Archbase does not run background updates.",
            },
        ],
    },
    "command-reference": {
        description: "A compact reference to stable, documented command examples.",
        source: "docs/getting-started.md",
        sections: [
            {
                id: "commands",
                title: "Documented commands",
                body: "These examples cover the stable workflows described in the public documentation.",
                code: "arc\narc version\narc update --check\narc add next/page@1234 .\narc resolve src/pages/Home.tsx\narc inspect next/page@1234\narc rules list\narc rules inspect architecture/next-modular@1\narc rules add architecture/next-modular@1 --format agents\narc remove architecture/next-modular@1",
                language: "bash",
            },
            {
                id: "exact-flags",
                title: "Exact flags",
                body: "Consult arc help in the installed release for the complete flag reference. Fixed identifiers in examples can represent historical pinned versions.",
            },
        ],
    },
    catalog: {
        description: `${catalogStats.patterns} patterns, ${catalogStats.rules} architecture rules and ${catalogStats.examples} examples across ${catalogStats.variants} independent family and variant entries.`,
        source: "registry/rules/index.yaml",
        sections: [
            {
                id: "scope",
                title: "Catalog scope",
                body: `The offline catalog contains ${catalogStats.patterns} patterns, ${catalogStats.rules} rules and ${catalogStats.examples} source examples across ${catalogStats.variants} family and variant entries. Browse by technology, then select a compatible architecture. Patterns describe code structure; rules describe responsibilities and dependency boundaries.`,
            },
            {
                id: "selection",
                title: "Choose one applicable variant",
                body: "Variants in a family are not cumulative. Inspect responsibilities, related patterns, and limits before adoption.",
            },
            {
                id: "source",
                title: "Canonical indexes",
                body: "The public registry indexes are the source of truth for identifiers and available versions.",
            },
        ],
    },
    "agent-integrations": {
        description: "Export rules into native agent indexes or expose read-only context through MCP.",
        source: "docs/rules.md",
        sections: [
            {
                id: "exports",
                title: "Native rule indexes",
                body: "Canonical rules live once in .archbase/rules/. Archbase maintains indexes in AGENTS.md, CLAUDE.md, .cursor/rules/archbase.mdc, and .github/copilot-instructions.md.",
            },
            {
                id: "formats",
                title: "Formats",
                body: "Activate a format when adding a rule.",
                code: "--format agents\n--format claude\n--format cursor\n--format copilot",
                language: "text",
            },
            {
                id: "separation",
                title: "Exports are not skill evaluations",
                body: "The CLI can export rule indexes for an agent, but that does not imply every skill has been behaviorally evaluated in every agent.",
                callout: "New rule records synchronize formats already activated while preserving external instructions.",
            },
        ],
    },
    skills: {
        description: "Compare open-source orientation with premium audit, planning, and review workflows.",
        source: "docs/skills.md",
        sections: [
            {
                id: "open-source",
                title: "Public and MIT",
                body: "The Go CLI, MCP, official catalog, patterns, rules, core fixes, Architecture Starter, documentation, and installation remain public under MIT.",
            },
            {
                id: "premium",
                title: "Premium workflows",
                body: "Premium adds original proprietary workflows and templates. Embedded public references retain their MIT license and attribution.",
            },
            {
                id: "availability",
                title: "Verified availability",
                body: "All eleven skills are approved and published on Agensi. Starter is free; eight auditors cost US$9 each; Planner and PR Guard cost US$15 each, as one-time purchases. Verified November 4, 2026.",
            },
        ],
    },
    schemas: {
        description: "Reference the public data contracts used by manifests, scopes, and rules.",
        source: "docs/schemas.md",
        sections: [
            {
                id: "purpose",
                title: "Machine-readable contracts",
                body: "Schemas make registry entries, local workspace files, and tool output explicit and validateable.",
            },
            {
                id: "compatibility",
                title: "Version-aware data",
                body: "Use the schemas shipped with the relevant Archbase release and validate changes before publishing registry content.",
            },
        ],
    },
    privacy: {
        description: "Understand what local commands and integrations can access.",
        source: "docs/privacy.md",
        sections: [
            {
                id: "local-first",
                title: "Local-first operation",
                body: "Project scopes, local patterns, and canonical rules remain in the project workspace.",
            },
            {
                id: "mcp",
                title: "MCP boundary",
                body: "The MCP is read-only and confined to the configured project root. It rejects traversal and symlink escapes.",
            },
            {
                id: "tracking",
                title: "No site tracking",
                body: "This documentation portal does not add analytics or tracking.",
            },
        ],
    },
    "release-integrity": {
        description: "Verify release assets and understand platform support.",
        source: "docs/code-signing-policy.md",
        sections: [
            {
                id: "checksums",
                title: "Verify checksums",
                body: "Compare downloaded assets with checksums published on the release before executing them.",
            },
            {
                id: "platforms",
                title: "Platform channels",
                body: "Linux is the official installation channel. macOS and Windows are unsigned preview builds.",
            },
            {
                id: "claims",
                title: "No signing claim",
                body: "Archbase does not claim that preview binaries are signed or certified.",
            },
        ],
    },
    contributing: {
        description: "Contribute changes to the CLI, catalog, and documentation.",
        source: "docs/development.md",
        sections: [
            {
                id: "start",
                title: "Start with the public repository",
                body: "Open an issue or pull request with a focused change and evidence for the behavior or convention being proposed.",
            },
            {
                id: "registry",
                title: "Catalog changes",
                body: "Update the relevant public index and canonical documents together. Keep identifiers versioned and examples typed.",
            },
        ],
    },
    releases: {
        description: "Find the latest published CLI assets and release notes.",
        source: "README.md",
        sections: [
            {
                id: "latest",
                title: "Latest release",
                body: "Use the public GitHub releases page for the current stable version, notes, assets, and checksums.",
            },
            {
                id: "historical",
                title: "Pinned historical examples",
                body: "Some documentation examples intentionally pin historical pattern or rule versions. A pinned example is not a claim about a new stable CLI version.",
            },
        ],
    },
};
const integrations: Record<string, [
    string,
    string
]> = {
    "agents-md": ["AGENTS.md", "agents"],
    claude: ["CLAUDE.md", "claude"],
    cursor: [".cursor/rules/archbase.mdc", "cursor"],
    "github-copilot": [".github/copilot-instructions.md", "copilot"],
};
const generatedPages: DocPage[] = [];
for (const [slug, item] of Object.entries(simple)) {
    const title = navGroups.flatMap((g) => g.pages).find((p) => p.slug === slug)?.title ??
        slug;
    const group = navGroups.find((g) => g.pages.some((p) => p.slug === slug))?.title ??
        "Reference and project";
    generatedPages.push({
        slug,
        title,
        description: item.description,
        sections: item.sections,
        group,
        source: item.source,
    });
}
for (const [slug, [file, format]] of Object.entries(integrations)) {
    generatedPages.push({
        slug,
        title: navGroups.flatMap((g) => g.pages).find((p) => p.slug === slug)?.title ??
            slug,
        description: `Expose canonical Archbase rules through ${file}.`,
        group: "AI agent integrations",
        source: "docs/rules.md",
        sections: [
            {
                id: "destination",
                title: "Native destination",
                body: `Archbase writes its managed rule index to ${file} while canonical rule documents remain under .archbase/rules/.`,
            },
            {
                id: "activate",
                title: "Activate the format",
                body: "Select the format while adding a reviewed rule.",
                code: `arc rules add architecture/next-modular@1 --format ${format}`,
                language: "bash",
            },
            {
                id: "preservation",
                title: "Synchronization and preservation",
                body: "Later rule additions synchronize formats that are already active. Instructions outside the managed Archbase section are preserved.",
            },
        ],
    });
}
const originalPages: DocPage[] = [
    ...basePages,
    ...generatedPages,
    ...catalogPages,
    ...skillPages,
];
const originalMap = new Map(originalPages.map((page) => [page.slug, page]));
const merge = (slug: string, title: string, group: string, source: string, inputs: string[]): DocPage => ({
    slug,
    title,
    group,
    source,
    description: originalMap.get(inputs[0])!.description,
    sections: inputs.flatMap((input) => originalMap
        .get(input)!
        .sections.map((item) => ({ ...item, id: `${input}-${item.id}` }))),
});
const concepts = merge("concepts", "Patterns, rules & scopes", "Guides", "docs/workspace.md", [
    "patterns",
    "architecture-rules",
    "scopes-and-resolution",
    "local-customization",
    "workspace-layout",
    "typed-markdown",
]);
concepts.description = "Understand patterns, architecture rules, directory scopes and local typed examples.";
concepts.sections = [
    {
        id: "patterns",
        title: "Patterns describe one code type",
        body: "Patterns provide a validated manifest and focused examples for pages, hooks, controllers and other code types. They are references, not complete feature generators. PatternID next/page@1234 is separate from its manifest semantic version.",
        code: "arc inspect next/page@1234\narc add next/page@1234 .",
        language: "bash",
    },
    {
        id: "rules",
        title: "Rules define architecture",
        body: "Rules associate paths with PatternIDs and define responsibilities and dependency direction. Canonical documents live once under .archbase/rules/; native agent indexes reference them. Choose the compatible adopted architecture variant, not every variant together.",
    },
    {
        id: "scopes",
        title: "The most specific scope wins",
        body: "The root .archbase/scopes.yaml selects patterns by directory. src/pages/admin overrides src/pages. Targets need not exist yet. Invalid scopes or a selected invalid bundle fail visibly, without fallback to an ancestor.",
        code: "arc resolve src/pages/admin/Dashboard.tsx",
        language: "bash",
    },
    {
        id: "customization",
        title: "Customize independent local copies",
        body: "Local pattern copies take precedence over their registry sources. Each scope is independent. Use the root printed by resolve/inspect to locate examples. Activating another pattern preserves stored bundles and refuses collisions.",
    },
    {
        id: "workspace",
        title: "Workspace and typed examples",
        body: "All metadata lives at the project root. Source examples are stored as typed Markdown, with exactly one language-aware fence, so reference code does not enter compiler inputs. MCP returns extracted source code. Preserve the language and fence when editing.",
        code: ".archbase/\n  scopes.yaml\n  rules/architecture-next-modular-1.md\n  patterns/_root/next--page--1234/\n    manifest.yaml\n    Example/Example.tsx.md",
        language: "text",
        links: [
            { label: "Workspace contract", href: sourceRoot + "docs/workspace.md" },
        ],
    },
    {
        id: "languages",
        title: "Typed source languages",
        body: "Preserve the original code extension and use exactly one matching fenced block. Installation keeps the Markdown document; MCP returns extracted code and its language. PHP uses php, R/r uses r, Rust uses rust and Swift uses swift. Flutter references contain Dart source only. Dependency manifests, generated files and platform assets are consumer setup.",
        code: "Item.php.md → php\nanalysis.R.md → r\ncommand.rs.md → rust\nItem.swift.md → swift\nitems_screen.dart.md → dart\nFeed.tsx.md → tsx",
        language: "text",
    },
];
const cli = merge("cli", "CLI & registries", "Guides", "docs/terminal-ui.md", [
    "terminal-ui",
    "pattern-commands",
    "rule-commands",
    "registry-configuration",
]);
cli.description = "Manage patterns, rules and registries, diagnose configuration, verify checks and plan migrations.";
cli.sections = [
    { id: "doctor", title: "Read-only configuration diagnostics", body: "arc doctor checks workspace scopes, local bundles, origins, owned rules and active agent indices offline without repairs or registry fetches. A missing workspace is a warning. Use --verbose (or -v) for IDs, reasons and recommendations; --json takes priority. Blocked reads and budgets can produce partial results. Exit codes: 0 complete without errors (warnings allowed), 1 configuration errors, 2 invalid invocation/root, 3 partial inspection, 130 cancelled.", code: "arc doctor\narc doctor --verbose\narc doctor -v\narc doctor --project-root /absolute/path/to/project --json", language: "bash", links: [{ label: "Doctor checks, safety and exit codes", href: sourceRoot + "docs/doctor.md" }] },
    {
        id: "verify",
        title: "Verify architecture offline",
        body: "arc verify applies explicit executable checks to files selected by scopes, active patterns and matching rules. --list shows individual violations; --debug explains rule selection, exclusions and budgets. Use --file for one project-relative file and --include/--ignore to filter a scan. Both diagnostics default to the invocation directory; --project-root selects another workspace.",
        code: "arc verify\narc verify --list\narc verify --debug\narc verify --file internal/domain/order.go --json\narc verify --include 'internal/**' --ignore '**/*_test.go' --no-history",
        language: "bash",
        links: [{ label: "Checks, history and migration planning", href: sourceRoot + "docs/verify.md" }],
    },
    {
        id: "checks",
        title: "Executable checks and measurable coverage",
        body: "Textual architecture rules guide agents; they do not become automatic checks. Add checks to a version 1 rule: path matches a project-relative path glob, name matches a filename glob, required-file requires an exact project-relative file and go-import forbids a Go package and its subpackages. Each check needs a unique ID, severity and files glob. Coverage is fully evaluated files divided by discovered files after exclusions. Conformity is fully conforming files divided by fully evaluated files. A zero denominator is null, not a perfect score. Partial files retain confirmed findings but stay outside the conformity denominator.",
        code: "checks:\n  - id: no-storage\n    kind: go-import\n    severity: high\n    files: internal/domain/**/*.go\n    value: example.com/app/storage",
        language: "yaml",
        callout: "This is a checks fragment for an existing valid rule. If nothing is evaluated, use --debug to inspect scopes, matching rules with checks, file exclusions and read limits. Unsupported syntax or languages can be unassessed.",
        links: [{ label: "Complete rule and executable check contract", href: sourceRoot + "docs/verify.md" }],
    },
    {
        id: "history",
        title: "History, JSON and exit codes",
        body: "Completed project scans save up to 100 records in .archbase/.verify/. Add that generated directory to your Git ignore file. --no-history disables saving and comparisons; single-file scans, partial scans and plans do not save history. --history reads previous scans separately from scan options. Criteria changes can reset the compatible baseline. Verification and migration exit codes: 0 complete without violations or no applicable checks, 1 complete with violations, 2 invalid invocation/root/configuration, 3 partial, 130 cancelled. JSON goes to stdout and warnings to stderr.",
        code: "arc verify --history\narc verify --history --json\narc verify --no-history --json",
        language: "bash",
    },
    {
        id: "migration",
        title: "Plan an architecture migration",
        body: "arc migrate plan proposes steps without editing the project. The default target is current and requires an unambiguous workspace. --target can select another local project root supplying the target architecture. The plan records evidence, dependencies, risks, checkpoints and validation steps; review these before changing source. Target selection is separate from downloading a catalog or applying changes.",
        code: "arc migrate plan\narc migrate plan --target current\narc migrate plan --target /projects/target-project --json\narc migrate plan --project-root /projects/source-project --target /projects/target-project --json",
        language: "bash",
        links: [{ label: "Migration and result contract", href: sourceRoot + "docs/verify.md" }],
    },
    {
        id: "terminal",
        title: "Interactive or plain",
        body: "Run arc in a compatible terminal. Ctrl+P opens the palette; Esc goes back. --plain uses textual output; redirected output stays plain. TERM=dumb disables the UI; NO_COLOR removes colors while keeping navigation.",
        code: "arc\narc --plain\narc --help",
        language: "bash",
    },
    {
        id: "patterns",
        title: "Inspect, install and customize",
        body: "add/create use the invocation directory as root unless --project-root selects another. They do not infer a Git root. create derives a local independent pattern.",
        code: "arc inspect next/page@1234\narc add next/page@1234 .\narc create pages-standard src/pages/admin --from next/page@1234\narc resolve src/pages/admin/Dashboard.tsx",
        language: "bash",
    },
    {
        id: "rules",
        title: "Manage architecture rules",
        body: "Review a rule before activation. Later changes synchronize all active native formats and preserve external instructions. remove removes owned rule exports, not patterns or scopes. Changed owned documents require explicit --overwrite.",
        code: "arc rules list\narc rules inspect architecture/next-modular@1\narc rules add architecture/next-modular@1 --format agents\narc remove architecture/next-modular@1\narc remove --all",
        language: "bash",
    },
    {
        id: "registry",
        title: "Embedded and public Git catalogs",
        body: "The embedded catalog works offline. For the v0.13.0 catalog, pin that reviewed tag; main follows repository changes. Public Git registries support --registry-url, --registry-ref, --registry-subdir, --registry-cache-dir (absolute path) and --registry-ttl (default 15m). Cached checkouts are validated, and refresh failures can report stale-cache warnings. Local customizations keep precedence. Registry authentication remains outside the supported workflow.",
        code: "arc --registry-url https://github.com/EnzoCaetano015/Archbase.git --registry-ref v0.13.0 --registry-subdir registry rules list\narc --registry-url https://github.com/EnzoCaetano015/Archbase.git --registry-ref main --registry-subdir registry --registry-ttl 30m rules list",
        language: "bash",
        links: [
            {
                label: "Registry and caching guide",
                href: sourceRoot + "docs/registry.md",
            },
        ],
    },
    {
        id: "help",
        title: "Version-specific help",
        body: "Use the help shipped with your installed release for exact flags and command availability. The Cursor Agent uses the dedicated arc mcp cursor server; the standard arc mcp serve server stays read-only. Installation & updates covers arc update and arc version.",
        code: "arc --help\narc doctor --help\narc verify --help\narc migrate plan --help\narc mcp cursor --help",
        language: "bash",
        links: [{ label: "Cursor Agent installation and reviewed changes", href: "/docs/cursor-agent" }],
    },
];
const agents = merge("agents", "Agent instructions", "Guides", "docs/rules.md", ["agent-integrations"]);
agents.sections = [
    {
        id: "formats",
        title: "Activate your native format",
        body: "Each command is an alternative. Canonical documents stay in .archbase/rules/; native files receive managed indexes.",
        code: "arc rules add architecture/next-modular@1 --format agents\narc rules add architecture/next-modular@1 --format claude\narc rules add architecture/next-modular@1 --format cursor\narc rules add architecture/next-modular@1 --format copilot",
        language: "bash",
    },
    {
        id: "destinations",
        title: "One source, four native entry points",
        body: "Managed indexes live in AGENTS.md, CLAUDE.md, .cursor/rules/archbase.mdc and .github/copilot-instructions.md. Later changes synchronize already active formats. External instructions are preserved; Cursor requires valid alwaysApply frontmatter.",
    },
    {
        id: "safety",
        title: "Preservation and compatibility",
        body: "Identical owned documents are reused; changed owned documents require --overwrite. Foreign files and collisions are refused. Removal preserves external content and native entry files. Native rule export support does not certify every skill in that host.",
    },
    { id: "cursor-plugin", title: "Cursor plugin installation", body: "Exporting a Cursor rules index does not install Archbase Agent. To use reviewed project changes from chat, install the dedicated plugin: search the marketplace first, import the GitHub marketplace if absent, and use the release ZIP only if needed.", links: [{ label: "Cursor Agent installation and confirmation workflow", href: "/docs/cursor-agent" }] },
];
const installation = originalMap.get("installation")!;
installation.title = "Installation & updates";
installation.sections.push({
    id: "update",
    title: "Update the installed CLI",
    body: "Explicit updates verify release checksum and executable version and replace only the invoked installation. No downgrade, automatic elevation, project/PATH changes or background checks. Older binaries without update need one installer reinstall. Restart running MCP processes after updating.",
    code: "arc update --check\narc update\narc version",
    language: "bash",
    links: [
        {
            label: "Full installation, preview installers and removal",
            href: sourceRoot + "docs/installation.md",
        },
    ],
});
installation.sections[1].callout =
    "macOS and Windows remain unsigned previews. Verify checksums and respect OS protections; do not bypass them.";
installation.sections.push({ id: "cursor-plugin", title: "Install the Cursor plugin", body: "Archbase Agent uses a pinned runtime and does not require a separate CLI installation. Search for Archbase Agent in Cursor, fall back to GitHub marketplace import, then use the release ZIP if import fails.", links: [{ label: "Step-by-step Cursor Agent installation", href: "/docs/cursor-agent" }] });
const mcp = merge("mcp-setup", "Read-only MCP", "Guides", "docs/mcp.md", [
    "mcp-setup",
    "mcp-tools",
]);
mcp.sections = mcp.sections.filter((section) => section.id !== "mcp-tools-boundaries");
mcp.sections.push({ id: "cursor-agent", title: "Dedicated Cursor Agent", body: "arc mcp serve remains read-only. The separate arc mcp cursor server supports staged changes only through an explicit single-use Cursor confirmation tied to the reviewed diff and unchanged workspace. Exporting Cursor rule instructions does not install that plugin.", links: [{ label: "Install and use Archbase Agent for Cursor", href: "/docs/cursor-agent" }] });
const cursorAgent: DocPage = {
    slug: "cursor-agent",
    title: "Archbase Agent for Cursor",
    description: "Install the Cursor plugin, inspect architecture and review explicit project changes through the dedicated MCP server.",
    group: "Guides",
    source: "docs/cursor-agent.md",
    sections: [
        { id: "requirements", title: "Requirements and scope", body: "Use one local project with Node.js 22+ on PATH, system tar, local stdio MCP and Cursor confirmation forms. Git is needed for the optional pre-push guard. Linux is the official platform; macOS and Windows are unsigned previews. The launcher downloads the pinned runtime on first use and verifies its digest and executable version; cached use works offline." },
        { id: "search", title: "1. Search the plugin marketplace", body: "Open Cursor's plugin marketplace and search for Archbase Agent. If an installable result is available, select it and install. Archbase Agent does not currently have an approved public marketplace listing; do not depend on finding it in search. If it does not appear, import the GitHub marketplace using the next steps.", code: "Ctrl + Shift + P\nOpen Customize\nPlugins\nBrowse Marketplace\nSearch: Archbase Agent", language: "text" },
        { id: "github", title: "2. Fallback: import the GitHub marketplace", body: "If search does not show the plugin, use Add Marketplace and import the repository below with User scope. After importing, open Personal, select Archbase Agent and choose Install. This imports the repository marketplace; it does not imply public marketplace approval.", code: "Ctrl + Shift + P\nOpen Customize\nPlugins\nBrowse Marketplace\nAdd Marketplace\nImport from GitHub\nRepository URL: https://github.com/EnzoCaetano015/Archbase\nScope: User\nImport\nPersonal → Archbase Agent → Install", language: "text", links: [{ label: "Archbase GitHub repository", href: "https://github.com/EnzoCaetano015/Archbase" }] },
        { id: "zip", title: "3. Last fallback: install the release ZIP", body: "If GitHub marketplace import or installation fails, download archbase-agent_<tag>_cursor.zip and its .zip.sha256 file from the same GitHub release. Verify SHA-256, then extract the package into the local Cursor plugins directory. The resulting manifest must be archbase-agent/.cursor-plugin/plugin.json below that directory. Reload Cursor after extraction.", code: "macOS/Linux: ~/.cursor/plugins/local/\nWindows: %USERPROFILE%\\.cursor\\plugins\\local\\\nManifest: archbase-agent/.cursor-plugin/plugin.json", language: "text", links: [{ label: "Release ZIPs and matching checksums", href: "https://github.com/EnzoCaetano015/Archbase/releases/latest" }] },
        { id: "connect", title: "Connect one project", body: "Reload Cursor and open one local project. Under Customize → MCPs, check that exactly one archbase-agent source is active; disable duplicate test servers. Compare list_project_scopes with the root .archbase/scopes.yaml, then ask the agent to propose a setup. Remote or multi-root workspaces require choosing a separate local folder.", code: "arc mcp cursor --project-root /absolute/path/to/project\narc mcp cursor --project-root /absolute/path/to/project --plugin", language: "bash", callout: "These commands identify the dedicated server. The installed plugin starts its pinned runtime for you. --plugin requires the Cursor workspace hook on each tool call and enables local alerts; do not replace it with the standard read-only server." },
        { id: "review", title: "Preview, confirm and apply", body: "preview_change stages a diff in a temporary workspace. Review the project, paths and complete diff, then approve through the trusted Cursor confirmation form. apply_change accepts only the review ID: it is session-bound, single-use and expires after five minutes; refusal consumes it. The server rechecks workspace inputs under the project lock. Changed inputs, missing forms, timeout or cancellation block the write. Chat approval alone cannot authorize it. Read the verification result separately from the write result.", code: '{"action":"setup","scope":"src/pages","pattern":"next/page@1234","rule":"architecture/next-modular@1","name":"pages-standard"}', language: "json", callout: "This is an example preview_change request, not an automatically applied setup. No project change is authorized by installing the plugin." },
        { id: "operations", title: "Available operations", body: "Read tools include architecture_catalog, search_patterns, get_pattern, list_project_scopes, resolve_pattern, get_pattern_files and get_scope_rules. verify_architecture, latest_diagnostics and plan_migration inspect and explain. Reviewed preview actions include setup; install/create/edit/remove_pattern; set/remove_scope; install/create/edit/remove_rule; correct; migrate; install_guard; and remove_guard. correct and migrate use one file with a unique exact before text and an after replacement. Ambiguous matches fail. Removing a scope preserves its bundle; removing an active pattern requires clearing references." },
        { id: "monitoring", title: "Monitoring and optional Git guard", body: "While connected, the server checks metadata every two seconds. New violations after the first scan can trigger alerts; latest_diagnostics returns the latest in-memory result. Monitoring skips history. ARCHBASE_NOTIFY=0 silences desktop alerts; ARCHBASE_WATCH=0 disables background checks and hooks. Restart Cursor after environment changes. The optional pre-push guard inspects the local working tree and blocks violations or incomplete scans. Review install_guard/remove_guard through Cursor. Uninstall the guard before removing the plugin, and reinstall it against the pinned runtime after updating.", links: [{ label: "Guard behavior and deliberate exceptions", href: sourceRoot + "docs/cursor-agent.md#monitoring-and-git-guard" }] },
        { id: "troubleshooting", title: "Troubleshooting and updates", body: "For missing tools or workspace_mismatch, reopen the intended local folder and reload archbase-agent under Customize → MCPs. A missing confirmation form requires a client with form support. An expired or changed review needs a new preview. For checksum or download failures, check runtime.json, release availability and permissions; discard failed downloads. If verification evaluates nothing, inspect scopes and executable checks. Install the newer plugin package to update it; restarting an old pinned plugin does not update its runtime automatically.", links: [{ label: "Full Cursor Agent guide", href: sourceRoot + "docs/cursor-agent.md" }, { label: "Verification and check coverage", href: "/docs/cli#checks" }] },
    ],
};
const project = merge("project", "Project & privacy", "Reference", "docs/privacy.md", ["privacy", "release-integrity", "contributing", "releases"]);
project.sections = [
    {
        id: "privacy-local-first",
        title: "Local data and privacy",
        body: "Archbase has no accounts, telemetry, analytics, crash-report collection or background update checks. Network access is used for installer/update operations, configured Git registries and the Cursor plugin's first-use pinned runtime download. Cursor monitoring checks local project metadata while connected. Hosting providers have their own logs and policies. Your agent/provider processes supplied context separately.",
        links: [{ label: "Privacy policy", href: sourceRoot + "docs/privacy.md" }],
    },
    {
        id: "releases",
        title: "Release integrity and platforms",
        body: "Linux is the official distribution; macOS and Windows are unsigned previews. Verify release checksums; these establish artifact integrity, not a trusted code-signing identity. Signing integration remains inactive. Respect OS security protections.",
        links: [
            {
                label: "Latest stable release",
                href: "https://github.com/EnzoCaetano015/Archbase/releases/latest",
            },
            {
                label: "Signing policy",
                href: sourceRoot + "docs/code-signing-policy.md",
            },
        ],
    },
    {
        id: "contributing",
        title: "Contribute to the public core and catalog",
        body: "CLI, MCP, official patterns/rules, fixes and Starter stay MIT. Preserve local precedence, required-file validation and agent-neutral rule documents. See the development guide for checks and release gates.",
        links: [
            { label: "Development guide", href: sourceRoot + "docs/development.md" },
            {
                label: "Report an issue",
                href: "https://github.com/EnzoCaetano015/Archbase/issues",
            },
        ],
    },
];
export const pages: DocPage[] = [
    originalMap.get("introduction")!,
    originalMap.get("quick-start")!,
    installation,
    concepts,
    cli,
    agents,
    mcp,
    cursorAgent,
    originalMap.get("catalog")!,
    ...catalogPages,
    originalMap.get("skills")!,
    ...skillPages,
    originalMap.get("schemas")!,
    project,
];
export const docAliases: Record<string, string> = {
    "terminal-ui": "cli#terminal",
    patterns: "concepts#patterns",
    "architecture-rules": "concepts#rules",
    "scopes-and-resolution": "concepts#scopes",
    "local-customization": "concepts#customization",
    "workspace-layout": "concepts#workspace",
    "typed-markdown": "concepts#workspace",
    "cli-overview": "cli",
    "pattern-commands": "cli#patterns",
    "rule-commands": "cli#rules",
    "registry-configuration": "cli#registry",
    "updating-cli": "installation#update",
    "command-reference": "cli",
    "agent-integrations": "agents",
    "agents-md": "agents#formats",
    claude: "agents#formats",
    cursor: "agents#formats",
    "github-copilot": "agents#formats",
    "mcp-tools": "mcp-setup",
    privacy: "project#privacy-local-first",
    "release-integrity": "project",
    releases: "project",
    contributing: "project",
    scopes: "concepts#scopes",
    mcp: "mcp-setup",
};
export const pageMap = new Map(pages.map((page) => [page.slug, page]));
export const catalogRules = catalogDocuments;
export const sourceUrl = (page: DocPage) => `${sourceRoot}${page.source ?? "README.md"}`;
