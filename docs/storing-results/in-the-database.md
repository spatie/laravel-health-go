---
title: In the database
weight: 3
---

When using `DatabaseStore`, check results are written to the database. The advantage is that you can build up a history of your results. The downside is that no results can be written when the database is down.

Add the `CreateHistoryTable` migration as described in [installation](../installation-setup.md), then configure the store.

```go
func configureDatabaseStore(cfg *health.Config) {
	cfg.Stores = []health.ResultStore{health.DatabaseStore("")}
}
```

An empty connection uses the application's default database. Results are written to `health_check_result_history_items`. Unlike the PHP schema, each row contains a complete run as JSON. Use the `health.HistoryItem` model to query the history.

```go
func history(ctx context.Context) ([]health.HistoryItem, error) {
	return model.Query[health.HistoryItem]().OrderByDesc("id").Get(ctx)
}
```

This example imports `go.laravel.com/model`.

## Using a custom model

Use `ModelStore[T]` with your own model type. `Encode` converts a snapshot into your model and `Decode` converts it back. Both reads and writes use your model. Add a migration for its table, including `id`, `created_at` and the fields your adapter uses.

For different ordering or pruning rules, implement `ResultStore` directly.

## Pruning the results table

Old results are pruned automatically when a new result is saved. The default retention is five days. Set `KeepHistory` to change it, or zero to disable pruning.

```go
func configureHistory(cfg *health.Config) {
	store := health.DatabaseStore("")
	store.KeepHistory = 7 * 24 * time.Hour
	cfg.Stores = []health.ResultStore{store}
}
```
