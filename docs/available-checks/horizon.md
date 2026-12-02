---
title: Horizon
weight: 10
---

Laravel Go does not include PHP Horizon. To monitor an existing Horizon deployment, provide an adapter that reads its supervisor repository.

```go
health.Register("Horizon", health.HorizonCheck{
    Supervisors: supervisorStatuses,
})
```

`supervisorStatuses` has signature `func(context.Context) ([]string, error)`. An empty list fails. If the first supervisor is `paused`, the result is a warning, matching the PHP check. A nonempty list otherwise succeeds. Optionally set `HeartbeatURL` to ping an external monitor after a healthy check.

No PHP processes are discovered automatically. For native Laravel Go workers, use the [queue check](queue.md).
