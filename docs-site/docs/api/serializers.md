---
title: Go REST API serializers and field contract
sidebar_label: Serializers and field contract
description: Shape Go REST API responses, validate JSON payloads, configure read-only, write-only, and operation-only fields, and handle PUT and PATCH.
keywords: [go rest serializer, drf serializer go, go json validation, gosaz serializers]
---

# Serializers and field contract

Serializers validate incoming request payloads and trim response maps. Together with schema flags and viewset settings, they define which fields clients can read, write, or omit on every CRUD endpoint.

## Defining a serializer with `BaseSerializer`

Embed `*api.BaseSerializer` (or `api.BaseSerializer`) to implement `api.Serializer` with custom field selection and validation:

```go
package catalog

import (
	"errors"

	"github.com/gosaz-dev/gosaz/api"
)

type ProductSerializer struct {
	*api.BaseSerializer
}

func NewProductSerializer() api.Serializer {
	return &ProductSerializer{BaseSerializer: api.NewBaseSerializer(nil)}
}

func (s *ProductSerializer) New() api.Serializer {
	return NewProductSerializer()
}

func (ProductSerializer) Fields() []string {
	return []string{"id", "sku", "name", "price", "tax_rate", "in_stock", "created_at"}
}

func (ProductSerializer) ReadOnlyFields() []string {
	return []string{"id", "created_at"}
}

func (s *ProductSerializer) Validate() error {
	if s.GetFloat("price") < 0.01 {
		s.AddError("price", "price must be at least $0.01")
		return errors.New("validation failed")
	}
	return s.BaseSerializer.Validate()
}
```

Override `New()` when using `ViewSetConfig`, which clones the serializer prototype on each request.

`BaseSerializer` provides typed getters (`Get`, `GetString`, `GetInt`, `GetFloat`, `GetBool`, `GetTime`), `Set`, `SetData`, `AddError`, `Errors`, `IsValid`, and `ToJSON`. `BaseViewSet` calls only `Validate()`; field-named methods such as `ValidatePrice` are not discovered automatically.

When `serializer.Validate()` returns an error, `BaseViewSet` responds with HTTP `400` and the serializer's error map directly (not an RFC 7807 `Problem` body):

```json
{
  "errors": {
    "price": ["price must be at least $0.01"]
  }
}
```

Outside a viewset, `api.SerializeModel(model)` and `api.SerializeMany(models)` convert structs to `map[string]interface{}` while enforcing schema `Serialize: false` visibility. Custom serializers can embed `*api.BaseSerializer` and register `AddComputedField`, `AddValidator`, and `AddFieldValidator` hooks.

## Field selection and visibility rules

A serializer may implement any subset of four optional methods:

| Method | Return type | Effect |
| :--- | :--- | :--- |
| `Fields()` | `[]string` | Response allowlist; nil or empty keeps all serializable fields. |
| `Exclude()` | `[]string` | Keys removed from responses. |
| `ReadOnlyFields()` | `[]string` | Keys kept in responses and stripped from `POST`/`PUT`/`PATCH`. |
| `WriteOnlyFields()` | `[]string` | Keys accepted in requests and removed from responses. |

`Fields()` does not restrict request writes. `ReadonlyFields()` is also recognized as an alias for `ReadOnlyFields()`.

Model schemas set `Editable` and `Serialize` on each field, which combine into four roles:

| `Editable` | `Serialize` | Role | Responses | Requests |
| :--- | :--- | :--- | :--- | :--- |
| `true` | `true` | Read-write (default) | Included | Written |
| `false` | `true` | Read-only | Included | Ignored |
| `true` | `false` | Write-only (for example `schema.WriteOnly()`) | Omitted | Written |
| `false` | `false` | Hidden | Omitted | Ignored (rejected as unknown in strict mode) |

Database-owned fields are read-only on requests even when `Editable` is `true`: auto-increment primary keys, `AutoNow`, `AutoNowAdd`, and `Generated` columns. `api.NonEditableFields(&Model{})` returns all non-editable and database-owned field aliases, and `api.NonSerializableFields(&Model{})` returns all `Serialize: false` aliases.

### Response assembly order

`BaseViewSet` builds responses from every exported struct field whose `json` tag is non-empty and not `-`. A tag without a name (such as `json:",omitempty"`) uses the Go field name. Keys are then removed in order:

1. Schema fields with `Serialize: false` (applied automatically by `SerializeModel`, including nested relations).
2. `BaseViewSet.ExcludeResponseFields`.
3. Any key not listed in the serializer's `Fields()`, when `Fields()` is non-empty.
4. Keys in the serializer's `Exclude()` and `WriteOnlyFields()`.

`BaseViewSet` does not compute virtual response fields. Put database-computed values in a `Generated` schema column, or build computed responses in a custom handler or [router action](./viewsets.md#adding-custom-action-routes).

### Read-only and write-only request handling

For each key in a `POST`, `PUT`, or `PATCH` body:

- Writable fields match their JSON tag name (or Go name for `json:",omitempty"`) and their schema aliases (schema name, column name, `db` tag, Go name) case-sensitively. Fields tagged `json:"-"` or without a `json` tag are writable only when the schema marks them write-only (`Editable: true`, `Serialize: false`).
- Read-only keys (`BaseViewSet.ReadOnlyRequestFields` and serializer `ReadOnlyFields()`) are ignored case-insensitively.
- On `PUT` and `PATCH`, primary-key aliases (`id`, `ID`, `Id`, and the schema primary key's names) are always ignored and the stored primary key is restored from the URL. On `POST`, primary-key aliases are not added to the ignored list automatically unless you include them in `ReadOnlyRequestFields` or `ReadOnlyFields()`, though `orm.Manager.Create` omits auto-increment primary keys from `INSERT`.

## Operation-only fields

Fields whose transitions belong to a dedicated business operation rather than generic `PUT` or `PATCH` updates can be marked with `schema.OperationOnly()` on the model schema or listed on `BaseViewSet.OperationOnlyFields` / `ViewSetConfig.OperationOnlyFields`.

On `PUT` and `PATCH`, `BaseViewSet` calls `api/core.EnforceOperationOnlyFields` immediately after decoding the body. If any request key matches an operation-only field (case-insensitively), the viewset stops before validation and returns `403 Forbidden` with error code `operation_only_field`.

## Nested relational serialization

Responses are built from the model's JSON-tagged fields. A populated nested struct, struct pointer, or slice of structs is serialized recursively, with `Serialize: false` fields stripped at every level. Embedding another serializer struct does not fetch relations; preload them (for example with `SelectRelated`) before serializing:

```go
type OrderSerializer struct {
	*api.BaseSerializer
}

type Order struct {
	Customer *Customer `json:"customer"`
}
```

## Custom fields and JSON fields

Two schema field types have dedicated wire handling in `SerializeModel` and `BaseViewSet`:

- Custom fields (`schema.TypedField` / `schema.TypeCustom`): on output, `SerializeModel` uses `json.Marshaler` (including pointer receivers, even when the struct is passed by value) and falls back to `driver.Valuer`. On input, `BaseViewSet` uses `json.Unmarshaler` and falls back to `sql.Scanner`. Go-side schema `Default` values are assigned directly without calling `Scan`.
- JSON fields (`schema.JSONField` / `schema.TypeJSON`): codegen generates `schema.JSON` (which implements `json.Marshaler`, `json.Unmarshaler`, `sql.Scanner`, and `driver.Valuer`, marshaling directly as structured JSON or `null` when empty). Hand-written `[]byte` fields declared with `schema.TypeJSON` are also emitted as `json.RawMessage` by `SerializeModel` and the Admin API when they contain valid JSON (unlike `schema.BytesField`, which stays base64); invalid `[]byte` values fall back to `[]byte` without panicking. Sending `null` for a `TypeJSON` `schema.JSON` / `[]byte` field writes the JSON bytes `null` in `BaseViewSet`.

## Unknown keys, nulls, and `PUT` vs `PATCH`

### Unknown request keys

By default, a hand-written `BaseViewSet` ignores unknown request keys. Set `vs.RejectUnknownRequestFields = true` to reject them with `400` before serializer validation runs:

```json
{
  "status": 400,
  "code": "VALIDATION_ERROR",
  "detail": "Validation failed",
  "errors": {
    "titel": [{ "message": "Unknown field.", "code": "INVALID_FIELD" }]
  }
}
```

A key is considered known when it matches a visible or write-only model field, a serializer `Fields()`/`ReadOnlyFields()`/`WriteOnlyFields()` entry, or an ignored read-only or primary-key alias. Hidden fields (`Editable: false`, `Serialize: false`) are rejected as unknown so responses do not reveal their existence. If a serializer reads a non-model input such as `password_confirm`, declare it in `WriteOnlyFields()` so strict mode accepts it.

### Null, omitted, and zero values

| Request value | Effect |
| :--- | :--- |
| Key omitted | Keeps stored value (`PATCH`), resets optional field (`PUT`), or defaults (`POST`). |
| Explicit zero (`0`, `""`, `false`) | Written as sent, except zero-valued columns omitted on `INSERT`. |
| `null` on pointer, slice, map, or interface | Clears the field to `nil`. |
| `null` on value type (`string`, `int64`, `bool`) | Ignored; keeps the current value instead of setting zero. |
| `null` on `schema.TypeJSON` `schema.JSON` / `[]byte` | Writes the JSON bytes `null`. |

Notes:

- Key omitted: on `PATCH`, keeps the stored value. On `PUT`, resets an omitted optional writable field to its Go-side schema `Default` or zero value (primary-key and read-only fields keep their stored values). On `POST`, applies the Go-side schema `Default` or zero value.
- Explicit zero: `orm.Manager.Create` omits certain zero-valued columns on `INSERT` (see [Models](../models.md#defaults-nullability-and-insert-omission)).

### `PUT` and `PATCH`

`PUT` is a full replacement. The body must supply every schema field that is `Required: true`, writable by the request, and without a Go-side `Default`. Fields that have only a `DBDefault` are still required on `PUT` because the database default is not re-applied on update. Write-only required fields (such as a password) must also be supplied on `PUT`; use `PATCH` to update other fields without resending them.

`PATCH` updates only keys present in the body, then validates the full model instance.

## Validation order

`Create`, `Update`, and `PartialUpdate` run these steps in order, stopping on the first failure:

1. Decode the request body (capped at `api.MaxRequestBodySize`, 1 MiB; returns `415`, `413`, or `400`).
2. On `PUT` and `PATCH`, enforce `OperationOnlyFields` (`403` with code `operation_only_field`).
3. Reject unknown keys when `RejectUnknownRequestFields` is `true` (`400`).
4. On `POST`, apply Go-side schema defaults.
5. Strip serializer `ReadOnlyFields()` and run `serializer.Validate()` (`400` with `{"errors": ...}`).
6. On `PUT` and `PATCH`, load the stored record via `Get` (`404` if missing) and check object permissions (`401`/`403`).
7. On `POST` and `PUT`, check missing required writable fields (`400`). On `PUT`, reset omitted optional writable fields to their Go-side default or zero value.
8. Populate the model from the request map (`400` on type conversion error), ignoring read-only keys (and primary-key aliases on updates).
9. Validate the populated model: `Clean()`, schema `Clean` hook, `Validate()`, and schema field constraints (`400`).
10. Call `Create` or `Update` on the store (running business hooks and SQL), refetch the stored row, and serialize the response.

## Generated viewsets

`saz generate --api` configures every generated `<Model>ViewSet` with strict defaults:

```go
vs.ExcludeResponseFields = api.NonSerializableFields(&Product{})
vs.ReadOnlyRequestFields = api.NonEditableFields(&Product{})
vs.Filterable = api.FilterableFields(&Product{})
vs.RejectUnknownRequestFields = true
```

## Next

- [ViewSets](./viewsets.md): configure routes, actions, and queryset scoping
- [Lifecycle and hooks](../lifecycle.md#rest-api-prevalidation): model hook order on REST writes
- [Models](../models.md#defaults-nullability-and-insert-omission): defaults, nullability, and insert omission
- [Errors](./errors.md): RFC 7807 problem responses and error mapping
