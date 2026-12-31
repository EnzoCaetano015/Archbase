# React Native server-scoped offline data

Server-scoped remote actions, local database operators, observable queries and native subscription lifetimes.

This variant belongs only to `mattermost-mobile-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `app/actions/remote/post.ts`
- `app/actions/local/post.ts`
- `app/database/manager/index.ts`
- `app/database/models/server/post.ts`
- `app/queries/servers/post.ts`

## Distinctions and adaptations

Represents local-first boundaries with a tiny item contract, not production chat, permissions, redaction, migrations or native modules. A generation capability models stale-session protection; the real operator must recheck atomically during commit. No source implementation is copied and no production protocol compatibility is implied.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
