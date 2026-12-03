---
title: General
weight: 1
---

When `health:check` executes, all registered checks run. The results can be stored. Out of the box, this package has these stores:

- `DatabaseStore` stores result history in the database
- `CacheStore` stores the latest results in cache
- `JSONFileStore` stores the latest results in a JSON file
- `MemoryStore` keeps results only in the current process

Configure the stores in `Config.Stores`. The default is `CacheStore{}`.

```go
func configureStores(cfg *health.Config) {
	cfg.Stores = []health.ResultStore{
		health.CacheStore{},
		health.DatabaseStore(""),
	}
}
```

Every configured store receives the results. Endpoints read the first store. You can also [opt not to store results](not-storing-results.md) and only get notifications when something is wrong.

To add a custom store, implement `Save(context.Context, health.Snapshot) error` and `Latest(context.Context) (*health.Snapshot, error)`.
