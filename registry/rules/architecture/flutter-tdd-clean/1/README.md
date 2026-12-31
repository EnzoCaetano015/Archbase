# Flutter feature-first TDD clean architecture

Feature-local domain/data/presentation with Either failures, network-aware caching, callable use cases and boundary tests.

This variant belongs only to `flutter-tdd-clean-architecture-course-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `lib/features/number_trivia/domain/usecases/get_concrete_number_trivia.dart`
- `lib/features/number_trivia/data/repositories/number_trivia_repository_impl.dart`
- `lib/features/number_trivia/presentation/bloc/number_trivia_bloc.dart`
- `test/features/number_trivia/domain/usecases/get_concrete_number_trivia_test.dart`

## Distinctions and adaptations

Keeps the course Either/Failure and feature-first layers. Dart null safety and BLoC event registration are modernized; no claim of literal compatibility with the legacy package lock is made. Cache/network capabilities are injected and tests use a small fake rather than generated mocks. Successful remote data is cached before returning, matching the reference coordination.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
