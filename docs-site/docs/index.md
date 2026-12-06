---
title: Documentation
slug: /
sidebar_position: 0
description: Gosaz Go framework documentation covering setup guides, models, ORM queries, migrations, admin, REST APIs, configuration, and API reference.
image: /social-card.png
---

# Gosaz documentation

Use this page to find the guide or reference for a Gosaz task. Capability tiers, tested platforms, and current exclusions are listed in the [support contract](./status.md).

## Start here

- [Introduction](/docs/introduction): framework scope and package structure
- [Quick Start](/docs/quickstart): create and run a project
- [Installation](/docs/installation): toolchain and CLI installation
- [Support contract](./status.md): support tiers, limits, and test evidence

## Core guides

### Database and models

- [Models](/docs/models): schema fields, relations, defaults, and validation
- [Code generation](/docs/codegen): AST parsing, `gen.go`, and `api.go`
- [ORM](/docs/orm): queries, relations, aggregates, and transactions
- [Migrations](/docs/migrations): generate, inspect, apply, and recover migrations
- [Testing](/docs/testing): unit, API, and PostgreSQL integration tests

### HTTP interfaces

- [Admin interface](/docs/admin/overview): admin registration, configuration, and security
- [REST APIs](/docs/api/overview): serializers, viewsets, and routers
- [Authentication](/docs/api/authentication): API authentication and permissions
- [Server](/docs/server/overview): routes, middleware, health checks, and shutdown

## Configuration

- [Configuration overview](/docs/config/overview): loading and validating settings
- [Database configuration](/docs/config/database): connection and pool settings
- [Logging](/docs/config/logging): levels, formats, and outputs
- [Security](/docs/config/security): secrets, sessions, CSRF, and proxy settings

## API reference

- [Schema API](/docs/api-reference/schema)
- [Fields](/docs/api-reference/fields)
- [Relations](/docs/api-reference/relations)
- [QuerySet](/docs/api-reference/queryset)
- [Manager](/docs/api-reference/manager)
- [Hooks](/docs/api-reference/hooks)

## Additional guides

- [Filters](/docs/filters): parsed query filters and security controls
- [Identity system](/docs/identity): users, sessions, tokens, groups, and permissions
- [Validation](/docs/validation-errors): model and request validation
- [Deployment](/docs/deployment): one or more application instances
- [Upgrading](/docs/upgrading): upgrade and regeneration steps

## Resources

- [CLI reference](/docs/cli): commands and flags
- [Features](/docs/features): map of packages and guides
- [Agent skills and llms.txt](/docs/ai-skills): repository guidance for coding agents
- [Changelog](/docs/changelog): version history
- [Security](/docs/security): reporting and security policy
- [Community](/docs/community): support and contribution links
- [Examples](https://github.com/gosaz-dev/gosaz/tree/master/examples): reference applications
