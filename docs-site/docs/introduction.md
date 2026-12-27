---
title: Go web framework overview
sidebar_label: Introduction
slug: /
description: Gosaz is a schema-first Go web framework that turns Go structs into PostgreSQL migrations, typed ORM queries, REST APIs, and an embedded admin panel.
keywords: [gosaz, go web framework, django for go, go orm, go rest api, go admin panel]
image: /social-card.png
---

# Introduction

Gosaz is a Go web framework for database-backed applications. You describe a model once, as a Go struct, and Gosaz builds the rest from it: the SQL migration, typed queries, a REST API and an admin panel. It ships as one module (`github.com/gosaz-dev/gosaz`) and one CLI (`saz`).

## One model, the whole stack

```go
type Article struct {
	ArticleGenerated
}

func (Article) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.MaxLength(200)),
		schema.TextField("content"),
		schema.TimeField("published_at", schema.AutoNow()),
	}
}
```

From that struct:

- `saz generate` writes typed managers and query fields, so a wrong value type in a filter is a compile error.
- `saz makemigrations` diffs your models against existing migrations and writes the next `.sql` file.
- `saz generate --api` scaffolds serializers and viewsets you own and edit.
- One `admin.Register` call puts the model in the embedded React admin, with search, filters, forms and change history.

A query using the generated fields:

```go
a := models.ArticleFields

qs, err := models.ArticleObjects.Filter(a.Title.Contains("Go"))
if err != nil {
	return err
}
articles, err := qs.OrderBy(a.PublishedAt.Desc()).Limit(10).All(ctx)
```

## Where the ideas come from

Gosaz owes a lot to Django and its community. Models with managers and querysets, `makemigrations` and `migrate`, a registered model admin, DRF-style serializers and viewsets, and `django-filter` style filter sets all started there. If you know Django, most of Gosaz will feel familiar.

What Gosaz adds is Go: code generation instead of runtime discovery, query fields checked by the compiler, and a single compiled binary to deploy.

## Before you start

Gosaz is pre-1.0 (`v0.7.0`), and APIs can change between minor releases. PostgreSQL 15 is the database CI tests on every change; SQLite is partially tested. The [support contract](./status.md) lists what is supported, partially tested or not built yet.

## Next

- [Installation](./installation.md)
- [Build your first app](./tutorial.md)
