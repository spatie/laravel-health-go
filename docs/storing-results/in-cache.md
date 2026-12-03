---
title: In the cache
weight: 2
---

When using `CacheStore`, the latest check results are written to the cache. This is the default store and needs no migration.

Configure it in `Config.Stores`:

```go
func configureCacheStore(cfg *health.Config) {
	cfg.Stores = []health.ResultStore{
		health.CacheStore{Store: "redis", Key: "health:results"},
	}
}
```

`Store` can be any store configured in your application. An empty name selects the default store. Use a shared store when checks and endpoints run in separate processes. Results expire after one year if they are not replaced.
