---
title: Endpoints
weight: 5
---

The package has handlers for a status page, a readiness response and detailed JSON. Register them on your application's router.

```go
func routes(r *routing.Router, _ *config.Config) {
	r.Get("/health", health.Simple)
	r.Get("/health/results", health.JSONResults)
	r.Get("/health/page", health.Page)
}
```

Import `go.laravel.com/routing` and `go.laravel.com/config`. Add this function to `Options.Routes.Bare` for load-balancer probes without session or CSRF middleware.

## Status page

`Page` displays all results using the configured renderer. Keep detailed routes behind a secret or your own authorization middleware.

## Simple health check

`Simple` returns 200 with `{"healthy":true}` only when stored results exist and every check is OK. Otherwise it returns 503 with `{"healthy":false}`. Warnings are unhealthy. Skipped checks follow `TreatSkippedAsFailure`.

## Detailed health check

`JSONResults` returns the latest snapshot. Its default failure status is 200. Set `JSONFailureStatus` to 503 if your monitoring system needs a failed HTTP status. No results encode as JSON null. Infrastructure failures return a server error, not a healthy response.

All result responses disable caching. Fresh runs are enabled by default. With `FreshResults = false`, add `?fresh` to request a run before reading the first configured store.
