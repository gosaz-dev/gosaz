---
title: Roadmap and planned Go features
sidebar_label: Roadmap
description: Planned future work for the Gosaz Go web framework; items on this page are plans, not shipped features or guaranteed release dates.
keywords: [gosaz roadmap, go web framework roadmap]
---

# Roadmap

This page lists planned work. Everything listed below is a plan without a release date. For what Gosaz `v0.7.0` supports today, read the [support contract](./status.md).

## Planned framework work

### Near-term plans

- Shared query and instance caching with Redis and in-memory backends (post-v1 module).
- Additional query DSL support: window functions and full-text search (use raw SQL via `Manager.RawQuery` or `*sql.DB` today).
- Background task queues and workers.
- Observability integrations: Prometheus metrics and OpenTelemetry tracing.

### Later plans

- GraphQL and mobile API support.
- Multi-tenancy, subscriptions, and social/OAuth/OIDC authentication.
- Multi-database routing, read replicas, and distributed tracing/metrics/alerting.
- Extended migration tooling: squashing UI, migration testing framework, performance analysis, and migration templates.
- Kubernetes deployment manifests, service mesh integration, and message brokers (RabbitMQ/Kafka).

## Planned example application work

Tracked for [`gosaz-dev/ecommerce-example`](https://github.com/gosaz-dev/ecommerce-example):

- Auth middleware, caching layer, structured logging, email templates, and file uploads.
- Payment (Stripe/PayPal) and shipping-carrier integrations.
- WebSocket notifications, customer storefront, analytics dashboards, and Elasticsearch.
- Marketplace, affiliate, and recommendation workflows.

## Contributor process plans

- Independent acceptance review: having someone other than the implementer verify capability promotion under [`docs/REVIEWING.md`](https://github.com/gosaz-dev/gosaz/blob/master/docs/REVIEWING.md).

## See also

- [Support contract](./status.md)
- [Open issues](https://github.com/gosaz-dev/gosaz/issues)
- [Changelog](./changelog.md)
