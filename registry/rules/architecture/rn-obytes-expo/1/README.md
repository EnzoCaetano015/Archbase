# React Native Obytes feature-oriented Expo

Expo Router entry files delegate to feature screens and feature-local react-query-kit contracts.

This variant belongs only to `react-native-template-obytes-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `src/app/_layout.tsx`
- `src/app/(app)/_layout.tsx`
- `src/features/feed/api.ts`
- `src/features/feed/components/post-card.tsx`

## Distinctions and adaptations

Retains src/app routing, feature-local screens/API and shared UI conventions. NativeWind setup, native tabs, authentication, token storage and onboarding are not copied. A query provider and HTTP capability are supplied by composition; auth hydration remains consumer policy.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
