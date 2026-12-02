---
title: General
weight: 1
---

You can store health check results in multiple places. Configure one or more `ResultStore` values in `Config.Stores`. The default is `CacheStore{}`.

```go
cfg.Stores = []health.ResultStore{
    health.CacheStore{},
    health.DatabaseStore(""),
}
```

Every configured store receives the completed snapshot. Endpoints read only the first store. Stores run in order and errors stop the run. Multiple stores do not share a transaction.

Implement `Save(context.Context, health.Snapshot) error` and `Latest(context.Context) (*health.Snapshot, error)` for a custom backend. Return nil, nil when no result exists. Reads and writes use the same replacement, including from endpoints.

For process-local tests, `&health.MemoryStore{}` keeps the latest snapshot with independent JSON copies. It is not a cross-process production store.
