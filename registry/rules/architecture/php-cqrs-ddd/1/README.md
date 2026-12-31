# PHP bounded-context CQRS DDD

Context-local aggregates, command/query handlers, event subscribers and separate application hosts.

This variant belongs only to `php-ddd-example-main.zip`; it is not a cumulative layer over another catalog variant.

## Inspected source

- `src/Mooc/Courses/Domain/Course.php`
- `src/Mooc/Courses/Application/Create/CreateCourseCommandHandler.php`
- `src/Shared/Domain/Bus/Command/CommandHandler.php`
- `apps/mooc/backend/src/Controller/Courses/CoursesPutController.php`

## Distinctions and adaptations

Preserves src/<context>/<module>/Domain, Application and Infrastructure with separate apps hosts. Reduced examples avoid Symfony kernels, RabbitMQ, Elasticsearch and generated supervisors. A typed event subscriber illustrates integration but does not implement an outbox or guarantee delivery.

## Adoption and validation limits

Resolve the nearest project scope before selecting a pattern. These are independent structural examples, not a feature installer or complete application. Keep the source layout described by the rule and adapt module paths, namespaces and dependency versions to the consumer. No credentials, environment files, datasets, generated code, lockfiles, deployment setup or dependency manifests are installed. Source versions describe the uploaded reference; no framework upgrade or production readiness is implied. Syntax and catalog tests do not establish live service, database, browser, training or desktop integration.
