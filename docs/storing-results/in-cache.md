---
title: In cache
weight: 3
---

Use `CacheStore` to store the latest result in Laravel's cache. This is the default and needs no migration.

```go
cfg.Stores = []health.ResultStore{
    health.CacheStore{Store: "redis", Key: "health:results"},
}
```

Empty `Store` selects Laravel's default store. Empty `Key` selects `health:results`. A snapshot expires after one year if it is not replaced. Choose a shared store when checks and endpoints run in different processes. Memory cache does not survive a restart.
