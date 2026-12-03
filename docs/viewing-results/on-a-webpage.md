---
title: On a webpage
weight: 2
---

The package has a `Page` handler to render the latest results of all checks. Register it in your routes on any URL you desire.

```go
func routes(r *routing.Router, _ *config.Config) {
	r.Get("/health/page", health.Page)
}
```

Import `go.laravel.com/routing` and `go.laravel.com/config`, then add this function to `Options.Routes.Bare`.

The page displays check labels, statuses, summaries and notification messages. It follows the system's light or dark preference.

If you don't want these results to be public, protect the page with a [secret token](../security/using-secret-token.md) or your application's authorization middleware.

## Running the checks before rendering the page

The Go handler runs fresh checks by default. Set `Config.FreshResults = false` to show stored results instead. You can then pass the `fresh` query parameter to run checks in the same request.

```text
https://example.com/health/page?fresh
```

## Customizing the view

The default dashboard is the embedded Laravel view `health::dashboard`. Override it in `resources/views/vendor/health/dashboard.html`. Include application views in `laravel.Options.Views` when building your binary, as described in Laravel Go's views guide. The template receives `*health.Snapshot` as its data, or nil when no results exist. Laravel's template helpers and HTML escaping apply.

For custom rendering, set `Config.PageRenderer` to a function with signature `func(context.Context, *health.Snapshot) (string, error)`. It receives nil when no results exist. Your renderer is responsible for HTML escaping.
