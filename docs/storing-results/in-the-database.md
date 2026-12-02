---
title: In the database
weight: 2
---

Use `DatabaseStore` to keep result history. Add the `CreateHistoryTable` migration as described in [installation](../installation-setup.md).

```go
store := health.DatabaseStore("")
store.KeepHistory = 7*24*time.Hour
cfg.Stores = []health.ResultStore{store}
```

An empty connection uses the default database. Each complete run is stored atomically as JSON in one `health_check_result_history_items` row. This differs from PHP's per-check history schema. The default retention is five days. Saving prunes rows with `created_at` older than retention within the same transaction. Set retention to zero to disable pruning.

## Customizing the model

Use `ModelStore[YourModel]` with `Encode` and `Decode` functions. Your model owns the table name and fields. Add an application migration for it. Include an `id` for latest-result ordering and `created_at` when using pruning. Laravel handles model timestamps.

```go
store := health.ModelStore[YourModel]{
    Connection: "reporting",
    KeepHistory: 24*time.Hour,
    Encode: encodeSnapshot,
    Decode: decodeSnapshot,
}
```

Both reads and writes go through your model. `Encode` converts a snapshot into the model and `Decode` converts it back. For a schema with different ordering or pruning rules, implement `ResultStore` directly.
