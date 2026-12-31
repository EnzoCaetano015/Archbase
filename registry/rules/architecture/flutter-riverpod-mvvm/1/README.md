# Flutter clean Riverpod MVVM

Domain contracts and use cases feed data repositories and feature-scoped Riverpod AsyncNotifier view models.

This variant belongs only to `Flutter-Clean-MVVM-Architecture-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `lib/domain/repositories/todo_repository.dart`
- `lib/domain/use_cases/save_todo_use_case.dart`
- `lib/ui/core/providers/base/base_notifier.dart`
- `lib/ui/features/todos/providers/todos/todos_notifier.dart`

## Distinctions and adaptations

Preserves lib/domain, lib/data and lib/ui feature providers with modern Notifier APIs, distinct from the other ZIP StateNotifier examples. Samples reduce sync/notifications/database clients to an injected repository and do not install Injectable/Mason/generated files. Consumer composition must override the repository provider.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
