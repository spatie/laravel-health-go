---
title: As JSON
weight: 4
---

To get health results as JSON, register `health.JSONResults` on your application's router.

```go
func routes(r *routing.Router, _ *config.Config) {
	r.Get("/health/results", health.JSONResults)
}
```

Import `go.laravel.com/routing` and `go.laravel.com/config`, then add this function to `Options.Routes.Bare`.

If you don't want these results to be public, take care of authorization using a [secret token](../security/using-secret-token.md) or your own middleware.

## Running the checks

The Go handler runs fresh checks by default. Set `Config.FreshResults = false` to read stored results, then add `?fresh` when you want to run the checks in the same request.

## Status codes

The default HTTP status is 200 even for failed results. Set `Config.JSONFailureStatus = 503` to change it. Warnings and crashes are unhealthy. Skipped results follow `TreatSkippedAsFailure`. Use `health.Simple` for a minimal 200/503 readiness response.

The response contains `finishedAt` as Unix seconds and `checkResults`, using PHP's endpoint field names. No stored results returns null.
