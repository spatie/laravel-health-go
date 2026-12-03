---
title: Conditionally running or modifying checks
weight: 5
---

You can run certain checks only when specified conditions are met. Add functions to `Conditions` on the registration. They are evaluated every time a health check runs.

```go
func redisCheck() health.Registration {
	return health.Registration{
		Name:  "Redis",
		Check: health.RedisCheck{},
		Conditions: []func(context.Context) bool{
			func(ctx context.Context) bool {
				return config.From(ctx).App.Env != "local"
			},
		},
	}
}
```

This example imports `go.laravel.com/config`. By default, skipped checks count as failures for HTTP health status. Set `Config.TreatSkippedAsFailure = false` to change that.

## Custom condition methods

If you find yourself repeating a condition, use a named Go function and reuse it in each registration's `Conditions` slice.

## Chaining conditions

Add more than one function to `Conditions` to require multiple conditions. They are evaluated in order and all must pass.

## Modifying checks on a condition

Use ordinary Go control flow to change a check's configuration. For example, use a smaller Redis memory limit in the local environment.

```go
func redisMemoryCheck(local bool) health.Registration {
	check := health.RedisMemoryUsageCheck{FailAboveMB: 1000}
	if local {
		check.FailAboveMB = 200
	}
	return health.Register("RedisMemory", check)
}
```
