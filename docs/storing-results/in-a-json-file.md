---
title: In a JSON file
weight: 4
---

Use `JSONFileStore` to write results to a Laravel filesystem disk.

```go
cfg.Stores = []health.ResultStore{
    health.JSONFileStore{Disk: "local", Path: "health/results.json"},
}
```

The disk can use a built-in or application-defined storage driver. The file contains the complete latest snapshot. Missing files mean no results yet. Invalid JSON returns an error. The driver owns write atomicity and concurrent-write behavior, so choose a single writer or a backend with suitable guarantees.
