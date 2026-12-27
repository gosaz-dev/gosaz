---
title: Go database transactions and savepoints
sidebar_label: Transactions
description: Run atomic multi-step database writes in Go with db.DB.WithTx, nested savepoints, and transaction-bound ORM managers in Gosaz.
keywords: [go sql transactions, go orm transaction, postgresql savepoints go, gosaz transactions]
---

# Transactions

Use `(*db.DB).WithTx` when multiple writes must commit or roll back together. Inside the callback, bind every manager you touch with `Manager.WithTx(tx)` so its queries and writes run on that transaction.

## Running a transaction with `WithTx`

`(*db.DB).WithTx(ctx, fn)` starts a transaction via `BeginTx(ctx, nil)`, runs `fn(tx)`, and commits if `fn` returns `nil`. If `fn` returns a non-nil error, `WithTx` rolls back and returns that error. If `fn` panics, `WithTx` rolls back and re-panics. If `fn` returns `nil` and `tx.Commit()` fails, `WithTx` returns the commit error.

```go
err := database.WithTx(ctx, func(tx *db.Tx) error {
	order := &orders.Order{
		OrderGenerated: orders.OrderGenerated{
			CustomerId: customerID,
		},
	}
	if err := orders.OrderObjects.WithTx(tx).Create(ctx, order); err != nil {
		return err
	}

	item := &orders.OrderItem{
		OrderItemGenerated: orders.OrderItemGenerated{
			OrderId:   order.Id,
			ProductId: productID,
		},
	}
	return orders.OrderItemObjects.WithTx(tx).Create(ctx, item)
})
```

For custom isolation levels or read-only transactions, call `(*db.DB).BeginTx(ctx, &sql.TxOptions{...})` directly and manage `Commit` / `Rollback` yourself.

## Binding managers with `Manager.WithTx`

`Manager.WithTx(tx)` returns a shallow copy of the manager whose connection is pinned to `tx`. The original package-level manager is unchanged and stays safe for concurrent requests.

Every operation on the returned manager runs on `tx`:

- Single-record CRUD (`Create`, `Get`, `Update`, `Save`, `Delete`, `UpdateFields`, `BulkCreate`).
- QuerySets spawned from it (`QuerySet()`, `Filter`, `Exclude`, `OrderBy`, `SelectRelated`, `All`, `Count`).
- Raw SQL (`RawQuery`, `RawExec`), with `$1, $2, ...` placeholders rebound for the parent database's dialect.

Writes made through a manager that was not bound with `WithTx(tx)` run on the connection pool outside the transaction and will not roll back if the callback fails.

Do not retain a transaction-bound manager after the `WithTx` callback returns. Calling it after commit or rollback returns the database driver's completed-transaction error. Calling `Database()` on a transaction-bound manager returns `nil`.

```go
err := database.WithTx(ctx, func(tx *db.Tx) error {
	mgr := orders.OrderObjects.WithTx(tx)
	if _, err := mgr.RawExec(ctx, "UPDATE orders SET status = $1 WHERE id = $2", "paid", orderID); err != nil {
		return err
	}

	rows, err := mgr.RawQuery(ctx, "SELECT id, status FROM orders WHERE id = $1", orderID)
	if err != nil {
		return err
	}
	defer rows.Close()
	// Scan rows before returning from the callback.
	return nil
})
```

## Savepoints and nested work

`db.Tx` does not support nested `WithTx` calls on a transaction; use savepoints for partial rollback inside a single transaction.

`tx.CreateSavepoint(name)` emits `SAVEPOINT <name>` and returns a `*db.Savepoint` with two methods:

- `sp.RollbackToSavepoint()` emits `ROLLBACK TO SAVEPOINT <name>`.
- `sp.ReleaseSavepoint()` emits `RELEASE SAVEPOINT <name>`.

Savepoint names must be non-empty, at most 128 characters, and contain only ASCII/Unicode letters, digits, and `_` (`db.ErrEmptySavepointName`, `db.ErrSavepointNameTooLong`, `db.ErrInvalidSavepointName`).

```go
err := database.WithTx(ctx, func(tx *db.Tx) error {
	mgr := orders.OrderObjects.WithTx(tx)
	if err := mgr.Create(ctx, primaryOrder); err != nil {
		return err
	}

	sp, err := tx.CreateSavepoint("optional_step")
	if err != nil {
		return err
	}
	if err := mgr.UpdateFields(ctx, primaryOrder.Id, orm.UpdateMap{"notes": "draft"}); err != nil {
		if rbErr := sp.RollbackToSavepoint(); rbErr != nil {
			return rbErr
		}
		// Earlier work (primaryOrder) remains intact and will commit.
		return nil
	}
	return sp.ReleaseSavepoint()
})
```

If you roll back a savepoint and return `nil` from the `WithTx` callback, the outer transaction still commits the work done before the savepoint. Return the original error instead if you want the entire transaction rolled back.

## Hooks and side effects inside a transaction

Model lifecycle hooks (`BeforeCreate`, `BeforeUpdate`, `BeforeSave`, `Clean`, `AfterCreate`, `AfterUpdate`, `AfterSave`, `BeforeDelete`, `AfterDelete`) run synchronously inside `Manager.Create`, `Update`, `Save`, `Delete`, and `BulkCreate`.

When a hook returns an error, the manager call returns that error, which causes `WithTx` to roll back the transaction.

:::warning
`AfterCreate`, `AfterUpdate`, `AfterSave`, and `AfterDelete` run right after the SQL statement completes, before the surrounding `WithTx` commits. Gosaz has no built-in after-commit hook queue.
:::

If a later step in the same `WithTx` fails and rolls back, any external side effect triggered inside an `After*` hook (sending email, enqueuing a job, calling an external API, launching a goroutine) has already fired for uncommitted data. Trigger external side effects after `WithTx` returns `nil`, or persist an outbox row inside the same transaction.

## Next

- [Querying and writes](./querying.md): querysets, lookups, bulk writes, and raw SQL
- [Model lifecycle](./lifecycle.md): exact hook execution order and validation rules
- [Manager reference](./reference/manager.md): complete `Manager[T]` method list
