---
title: As JSON
weight: 4
---

To get health results as JSON, register `health.JSONResults` on your application's router.

```go
route.Get("/health/results", health.JSONResults)
```

The response contains `finishedAt` as Unix seconds and `checkResults`. Each result includes `name`, `label`, `status`, `notificationMessage`, `shortSummary` and `meta`, matching PHP's endpoint field names. No stored results returns null.

The default HTTP status is 200 even for failed results. Set `Config.JSONFailureStatus = 503` to change it. Warnings and crashes are unhealthy. Skipped results follow `TreatSkippedAsFailure`. Use `health.Simple` for a minimal 200/503 readiness response.

Results are fresh by default. With `FreshResults = false`, add `?fresh` to request a run. Detailed metadata may be sensitive, so protect this endpoint with a [secret token](../security/using-secret-token.md) or your own authorization middleware.
