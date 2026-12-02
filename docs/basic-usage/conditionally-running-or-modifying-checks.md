---
title: Conditionally running or modifying checks
weight: 5
---

You can run checks only when specified conditions are met. Conditions are evaluated on every run in the order you define them. All must pass.

```go
health.Registration{
    Name: "Redis",
    Check: health.RedisCheck{},
    Conditions: []func(context.Context) bool{
        func(ctx context.Context) bool {
            return config.From(ctx).App.Env != "local"
        },
    },
}
```

By default, skipped checks count as failures for HTTP health status. Set `cfg.TreatSkippedAsFailure = false` to accept skipped results.

## Modifying checks on a condition

Use ordinary Go control flow inside the configuration callback to change a probe's options. Reuse condition functions instead of PHP macros.

## Failure grace periods

Set `Registration.FailAfter` to report a failed probe as a warning until it has failed for that duration. At the exact boundary it becomes failed. Success resets the timer. `Registration.CacheStore` selects a shared cache for this state. Crashes do not receive a grace period.
