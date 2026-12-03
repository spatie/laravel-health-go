---
title: Testing
weight: 5
---

You may wish to test health handling without satisfying the check itself. Replace the probe by its registration name in an isolated `laraveltest.New` application.

```go
func fakeDatabase(ctx context.Context) error {
	return health.From(ctx).Fake("Database", health.CheckFunc(
		func(context.Context) (health.Result, error) {
			return health.Result{Status: health.Failed}, nil
		},
	))
}
```

Call this function with `client.Context()`, then request the simple endpoint and assert status 503. The fake retains the registration's label, schedule, conditions and grace period.

Laravel's HTTP, mail, event and queue fakes apply because checks receive the application context. Use `client.Travel` to test grace periods and heartbeat ages without sleeping. Each app has its own runner and default cache.
