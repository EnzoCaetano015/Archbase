# React Native Ignite context boilerplate

The embedded boilerplate separates context state, native screens, typed React Navigation and Apisauce services.

This variant belongs only to `ignite-master.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `boilerplate/app/context/AuthContext.tsx`
- `boilerplate/app/navigators/AppNavigator.tsx`
- `boilerplate/app/services/api/index.ts`
- `boilerplate/app/screens/WelcomeScreen.tsx`

## Distinctions and adaptations

Explicitly targets boilerplate/app rather than the Ignite generator CLI. The inspected auth state uses React Context and MMKV, not an assumed historical MST stack. A non-secret preference demonstrates the persistence shape without recommending token storage. Provider, native navigation and API services remain distinct.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
