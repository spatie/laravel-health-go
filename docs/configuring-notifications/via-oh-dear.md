---
title: Via Oh Dear
weight: 5
---

Oh Dear can monitor your health results, notify you through its channels and snooze alerts during maintenance.

```go
health.New(func(cfg *health.Config) {
    cfg.OhDearPath = "/oh-dear-health-check-results"
    cfg.OhDearSecret = secret
})
```

This explicitly registers a bare route. The secret is required and startup fails without it. Alternatively register `health.OhDear` on an application-owned route.

Configure the same secret in Oh Dear. It sends it in the `oh-dear-health-check-secret` header. Missing or wrong secrets return 403 before running checks. Responses use the PHP-compatible `finishedAt` and `checkResults` fields. Oh Dear monitors those statuses even when the HTTP response status is 200.

Set `FreshResults = false` to expose results collected by the scheduler instead of running probes on every poll. Disable package notifications if Oh Dear owns alert delivery.
