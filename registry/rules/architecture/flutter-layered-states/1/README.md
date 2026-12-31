# Flutter clean layers with alternative state adapters

Shared domain/data layers with six independent presentation examples: BLoC, Cubit, GetIt, MobX, Provider and Riverpod.

This variant belongs only to `flutter-clean-architecture-example-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `lib/layers/domain/usecase/get_all_characters.dart`
- `lib/layers/data/character_repository_impl.dart`
- `lib/layers/presentation/using_bloc/list_page/bloc/character_page_bloc.dart`
- `lib/layers/presentation/using_riverpod/list_page/notifier/character_state_notifier.dart`

## Distinctions and adaptations

One ZIP contains six alternatives, not six layers to activate together. Samples generalize characters to items, reduce pagination to one load and retain each state mechanism in its own using_* directory. Cache misses use null so a successful empty list can be cached. Riverpod StateNotifier is the reference generation; MobX generated parts and dependency setup are consumer responsibilities.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
