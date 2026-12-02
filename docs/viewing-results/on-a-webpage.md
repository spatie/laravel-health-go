---
title: On a webpage
weight: 3
---

To display all results on a webpage, register `health.Page` on your application's router.

```go
route.Get("/health/page", health.Page)
```

The page displays check labels, statuses, summaries and notification messages. Check content is escaped. Empty results display instructions for collecting the first run. The layout adapts to narrow screens and follows the system's light or dark preference.

The handler runs fresh checks by default. Set `Config.FreshResults = false` to show stored results. The optional `?fresh` query requests a run explicitly. Protect this detailed page with the [secret token](../security/using-secret-token.md) or application authorization middleware.

## Customizing the view

Set `Config.PageRenderer` to a function with signature `func(context.Context, *health.Snapshot) (string, error)`. It replaces the entire document, including styling and theme. The handler still handles authorization, result loading and cache headers. A nil snapshot means no stored results. Your renderer owns HTML escaping.
