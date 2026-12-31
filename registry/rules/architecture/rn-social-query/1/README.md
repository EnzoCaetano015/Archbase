# React Native social query architecture

Session-scoped client contexts, server-state queries and mutations, cursor feeds and thin native views.

This variant belongs only to `social-app-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `src/state/session/index.tsx`
- `src/state/queries/post.ts`
- `src/state/queries/feed.ts`
- `src/state/queries/index.ts`

## Distinctions and adaptations

Represents Bluesky query/session structure without copying AT Protocol SDK, lexicons, moderation, analytics or account recovery. Reduced capabilities are injected. Account scope is part of query identity; session transitions must clear the associated persisted cache. This is not a recreation of the social platform protocol.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
