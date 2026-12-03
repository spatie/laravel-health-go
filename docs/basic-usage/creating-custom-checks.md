---
title: Creating custom checks
weight: 3
---

If you want to monitor another aspect of your app, create your own check. A check is any Go type implementing `Run(context.Context) (health.Result, error)`. A `CheckFunc` is convenient for a short check.

```go
func searchIndexCheck() health.Registration {
	return health.Register("SearchIndex", health.CheckFunc(func(ctx context.Context) (health.Result, error) {
		return health.Result{
			Status:              health.Warning,
			NotificationMessage: "The search index is behind.",
			ShortSummary:        "12 pending documents",
			Meta:                map[string]any{"pending_documents": 12},
		}, nil
	}))
}
```

## Creating results

Use `OK`, `Warning` or `Failed` for completed probes. An empty status defaults to OK. Return an error when the probe could not complete. The runner reports it through Laravel and records `Crashed` without exposing the error message in public results.

### Setting a status and sending notifications

`NotificationMessage` makes a result eligible for notifications. Status alone does not send one. Set `OnlyOnFailure` to ignore all statuses except `Failed`.

## Adding a short summary

`ShortSummary` is stored with the result and displayed on the dashboard. When empty, it defaults to the status.

## Adding meta information

`Meta` stores JSON-compatible additional information. Keep credentials and personal data out of it because detailed endpoints expose metadata.

Checks can also implement `health.Terminator` to observe a completed request. Add `health.Middleware{}` to the host's middleware stack to invoke `OnTerminate` through Laravel's response completion hook.
