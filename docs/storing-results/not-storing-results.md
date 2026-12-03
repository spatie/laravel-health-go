---
title: Not storing results
weight: 4
---

If you only want to run checks when visiting an HTTP or JSON endpoint, you can keep results in memory instead of persisting them.

```go
func configureInMemoryResults(cfg *health.Config) {
	cfg.Stores = []health.ResultStore{&health.MemoryStore{}}
}
```

With fresh results enabled, the endpoint runs the checks and reads the in-memory snapshot in the same process. This does not keep a history or share results between processes.

If you only need notifications or the snapshot returned by `Run`, set `Config.Stores = nil` to disable storage completely. Without a store, the built-in detailed endpoint returns null and the simple endpoint returns 503.
