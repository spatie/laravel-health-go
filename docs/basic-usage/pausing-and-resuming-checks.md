---
title: Pausing and resuming checks
weight: 5
---

Temporarily pause checks to avoid alerts during deployments or maintenance.

```sh
laravel health:pause --minutes=5
laravel health:resume
```

The default CLI pause is 60 minutes. A pause must be positive. While paused, no checks, stores or notifications run. Endpoints continue to serve the previous stored results, not a fabricated healthy response.

From code use `health.Pause(ctx, 5*time.Minute)` and `health.Resume(ctx)`. The marker lives in Laravel's default cache. Use a shared cache when the CLI and server run in separate processes.
