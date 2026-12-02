---
title: Schedule
weight: 13
---

This check makes sure Laravel's scheduler is running. It fails when the heartbeat is missing or more than one minute old by default.

```go
health.Register("Schedule", health.ScheduleCheck{
    Store: "redis",
    MaxAge: 2*time.Minute,
})
```

Call `health.ScheduleHeartbeat(ctx)` every minute in your application's scheduler. Alternatively, schedule `health:schedule-check-heartbeat`. Run `laravel schedule:work` under a supervisor.

`Key` changes the heartbeat key. The cache must be shared between the scheduler and health-check process. Set `HeartbeatURL` to ping an external monitor after a healthy check. Exact equality with `MaxAge` remains healthy.
