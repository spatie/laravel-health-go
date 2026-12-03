---
title: Application Cache
weight: 3
---

This check makes sure the application can connect to your cache system and read and write cache keys. By default, it checks the application's default cache store.

## Usage

Here's how you can register the check.

```go
func cacheCheck() health.Registration {
	return health.Register("Cache", health.CacheCheck{})
}
```

### Specifying the cache driver

To check another cache store, set `Store` to its name in your application's cache configuration.
