# Flutter GetX MVVM actions

Feature modules split actions, GetX view models, bindings, views and data services, with a central action presenter.

This variant belongs only to `flutter-mvvm-actions-arch-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `lib/src/core/presentation/actions/action_presenter.dart`
- `lib/src/modules/auth/actions/auth_actions.dart`
- `lib/src/modules/auth/controllers/auth_view_model.dart`
- `lib/src/modules/auth/auth_bindings.dart`

## Distinctions and adaptations

Preserves the distinct action/UX orchestration layer rather than collapsing it into a view model. Samples use items, injected callbacks and explicit bindings instead of authentication, global loader singletons, telemetry or Mason output. Views delegate user intents to actions; controllers own reactive data.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
