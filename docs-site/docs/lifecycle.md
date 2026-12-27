---
title: Go ORM model lifecycle hooks and Clean
sidebar_label: Model lifecycle and hooks
description: Execution order of BeforeCreate, BeforeUpdate, BeforeSave, Clean, validation, and AfterSave hooks across ORM and REST API writes in Gosaz.
keywords: [go orm hooks, model lifecycle hooks go, before save hook go, gosaz validation]
---

# Model lifecycle and hooks

Gosaz runs model hooks and validation around `orm.Manager` create, update, and delete calls. You can declare hooks as direct receiver methods on the model struct or return them from `Hooks() *schema.ModelHooks`.

## Declare hooks

Two hook styles are supported:

- Direct receiver methods on `*Model`: `BeforeCreate(context.Context) error`, `AfterCreate(context.Context) error`, `BeforeUpdate(context.Context) error`, `AfterUpdate(context.Context) error`, `BeforeSave(context.Context) error`, `AfterSave(context.Context) error`, `BeforeDelete(context.Context) error`, `AfterDelete(context.Context) error`, and `Clean() error`.
- Schema hooks returned from `Hooks() *schema.ModelHooks` using `schema.NewModelHooks()` and `WithBeforeCreate`, `WithAfterCreate`, `WithBeforeUpdate`, `WithAfterUpdate`, `WithBeforeSave`, `WithAfterSave`, `WithBeforeDelete`, `WithAfterDelete`, and `WithClean`.

When a model defines both a direct method and a `Hooks()` callback for the same event (or for `Clean`), the direct method runs first, followed by the `Hooks()` callback.

| Hook point | `ModelHooks` signature | Direct method signature | Trigger |
|---|---|---|---|
| `BeforeCreate` | `func(ctx context.Context, instance any) error` | `BeforeCreate(context.Context) error` | Before `INSERT` |
| `AfterCreate` | `func(ctx context.Context, instance any) error` | `AfterCreate(context.Context) error` | After `INSERT` and ID assignment |
| `BeforeUpdate` | `func(ctx context.Context, instance any) error` | `BeforeUpdate(context.Context) error` | Before `UPDATE` |
| `AfterUpdate` | `func(ctx context.Context, instance any) error` | `AfterUpdate(context.Context) error` | After `UPDATE` affects a row |
| `BeforeSave` | `func(ctx context.Context, instance any) error` | `BeforeSave(context.Context) error` | Before both `INSERT` and `UPDATE` |
| `AfterSave` | `func(ctx context.Context, instance any) error` | `AfterSave(context.Context) error` | After both `INSERT` and `UPDATE` |
| `BeforeDelete` | `func(ctx context.Context, instance any) error` | `BeforeDelete(context.Context) error` | Before `DELETE` |
| `AfterDelete` | `func(ctx context.Context, instance any) error` | `AfterDelete(context.Context) error` | After `DELETE` affects a row |
| `Clean` | `func(instance any) error` | `Clean() error` | During persistence validation and REST prevalidation |

`Validate()` (generated in `gen.go`) validates struct tags only; it does not call `Clean`.

## Canonical execution order

### Create (`Manager.Create`, or `Manager.Save` when ID is zero)

1. `BeforeCreate` (direct method, then `Hooks().BeforeCreate`)
2. `BeforeSave` (direct method, then `Hooks().BeforeSave`)
3. Validation:
   - `Clean` (direct `Clean()`, then `Hooks().Clean`), skipped only if `orm.WithModelValidationCompleted(ctx)` is set (see [REST API prevalidation](#rest-api-prevalidation))
   - `Validate()` (if implemented)
   - Schema constraint validation (`MaxLength`, `MinValue`, `Choices`, and other schema rules)
4. SQL `INSERT` and primary key assignment onto the struct
5. `AfterCreate` (direct method, then `Hooks().AfterCreate`)
6. `AfterSave` (direct method, then `Hooks().AfterSave`)

### Update (`Manager.Update`, or `Manager.Save` when ID is non-zero)

1. `BeforeUpdate` (direct method, then `Hooks().BeforeUpdate`)
2. `BeforeSave` (direct method, then `Hooks().BeforeSave`)
3. `AutoNow` fields on the struct are set to `time.Now().UTC()`
4. Validation (`Clean` unless prevalidated, then `Validate()`, then schema constraint validation)
5. SQL `UPDATE` (if zero rows are affected, `Update` returns a `NotFound` error and skips after-hooks)
6. `AfterUpdate` (direct method, then `Hooks().AfterUpdate`)
7. `AfterSave` (direct method, then `Hooks().AfterSave`)

### Delete (`Manager.Delete`)

1. `BeforeDelete` (direct method, then `Hooks().BeforeDelete`)
2. SQL `DELETE` (if zero rows are affected, `Delete` returns a `NotFound` error and skips `AfterDelete`)
3. `AfterDelete` (direct method, then `Hooks().AfterDelete`)

### Bulk and partial write paths

| Path | Hooks | `Clean` and validation | `AutoNow` refresh |
|---|---|---|---|
| `Manager.BulkCreate` | Yes (all before-hooks, then `INSERT`, then after-hooks) | Yes (per row, before `INSERT`) | SQL default on insert |
| `Manager.UpdateFields` | No | Field existence check only | Yes, adds omitted `AutoNow` columns |
| `QuerySet.Update` / `QuerySet.BulkUpdate` | No | Field existence check only | No |
| `QuerySet.Delete` | No | No | n/a |

In `Manager.BulkCreate`, `BeforeCreate` and `BeforeSave` run for all rows before `INSERT`, and `AfterCreate` and `AfterSave` run for all rows after IDs are assigned. If the first row omits every column (a default-only row), rows are inserted one at a time instead of in a single multi-row `INSERT`; hook order stays the same.

## REST API prevalidation

When a REST `BaseViewSet` handles `POST` (`Create`), `PUT` (`Update`), or `PATCH` (`PartialUpdate`), it validates the populated model before calling the manager so invalid requests return HTTP `400` without triggering `BeforeCreate`, `BeforeUpdate`, or `BeforeSave` side effects:

1. Decode request body, reject operation-only or unknown fields, and populate the model struct.
2. Run prevalidation: direct `Clean()`, `Hooks().Clean`, `Validate()`, and `validation.ValidateModelWithSchema`.
3. Call `store.Create(orm.WithModelValidationCompleted(ctx), instance)` or `store.Update(...)`.

Inside `Manager.Create` or `Manager.Update`, `orm.WithModelValidationCompleted(ctx)` clears the marker for that call, skips running `Clean` a second time, and still runs `Validate()` and schema constraint checks after `BeforeCreate`/`BeforeUpdate`/`BeforeSave` so any field changes made by before-hooks are still checked.

## Transactions and after-hook timing

`Create`, `Update`, `Save`, and `Delete` do not start a transaction on their own.

- Returning an error from a before-hook or validation aborts before SQL runs.
- Returning an error from `AfterCreate`, `AfterUpdate`, `AfterSave`, or `AfterDelete` does not roll back the SQL statement that already ran unless you wrapped the call in a transaction:

```go
err := database.WithTx(ctx, func(tx *db.Tx) error {
	return OrderObjects.WithTx(tx).Create(ctx, order)
})
```

Inside a transaction, after-hooks run immediately after the SQL statement, before the outer transaction commits. There is no after-commit callback queue on `ModelHooks`; run external notifications or background jobs after `database.WithTx` returns `nil` so rolled-back writes do not trigger side effects.

## Example

```go
func (Order) Hooks() *schema.ModelHooks {
	return schema.NewModelHooks().
		WithClean(func(instance interface{}) error {
			order := instance.(*Order)
			if order.ShippingAmount < 0 {
				return errors.New("shipping amount cannot be negative")
			}
			return nil
		}).
		WithBeforeSave(func(ctx context.Context, instance interface{}) error {
			order := instance.(*Order)
			order.TotalAmount = order.Subtotal + order.TaxAmount + order.ShippingAmount
			return nil
		}).
		WithAfterCreate(func(ctx context.Context, instance interface{}) error {
			order := instance.(*Order)
			return recordOrderAudit(ctx, order.Id, order.TotalAmount)
		})
}
```

Models that embed `<Model>Generated` expose the `id` column as `Id` rather than `ID` (unless you declare `ID` on your own struct). Keep `AfterCreate` work inside the same database transaction (such as writing an audit record) and run external notifications after `database.WithTx` returns `nil`.

## Next

- [Define models](./models.md) for schema validation and `Clean`.
- [Transactions](./transactions.md) for `WithTx`, savepoints, and rolling back writes on hook errors.
- [Manager reference](./reference/manager.md) for `Create`, `BulkCreate`, `Update`, `UpdateFields`, and `Delete`.
