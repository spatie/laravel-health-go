---
title: Cached config, routes, and events
weight: 4
---

The PHP check verifies that configuration, routes and events are cached. Compiled Go applications do not have these PHP cache files.

## Usage

Use an application-specific verifier for deployment requirements instead:

```go
func deploymentCheck(verify func(context.Context) error) health.Registration {
	return health.Register("Deployment", health.OptimizedAppCheck{Verify: verify})
}
```

Return nil when the deployment is healthy or an error with the failure message otherwise. Without a verifier, the check fails.
