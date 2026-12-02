---
title: Cached config, routes, and events
weight: 10
---

The PHP check verifies that configuration, routes and events are cached. Compiled Go applications do not have these PHP cache files.

Use an application-specific verifier for deployment requirements instead:

```go
health.Register("Deployment", health.OptimizedAppCheck{
    Verify: verifyDeployment,
})
```

`verifyDeployment` has signature `func(context.Context) error`. Nil means healthy. An error produces a failed result with its message. Without a verifier the check fails, so an unconfigured Go adapter cannot silently claim that PHP caches were checked.
