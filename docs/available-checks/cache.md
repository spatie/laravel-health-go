---
title: Cache
weight: 2
---

This check makes sure your application can write and read a value in the cache. The probe uses a random key, verifies the retrieved value and removes it afterward.

```go
health.Register("Cache", health.CacheCheck{})
```

## Customizing the store

By default, the check uses Laravel's configured cache store. Set `Store` to a named store from your application's cache configuration. Write, read and cleanup failures produce a failed result.
