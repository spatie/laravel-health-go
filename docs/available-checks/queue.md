---
title: Queue
weight: 12
---

This check makes sure queued jobs execute within a reasonable time. The default maximum heartbeat age is five minutes.

```go
health.Register("Queue", health.QueueCheck{
    Queues: []string{"default", "emails"},
    MaxAge: 5*time.Minute,
    Store: "redis",
})
```

The default queue list contains only `default`. Each queue has its own heartbeat. Missing or older-than-limit heartbeats fail. Equality with the age limit is healthy.

## Dispatching heartbeat jobs

Call `health.DispatchQueueJobs(ctx)` every minute from Laravel's scheduler, or schedule the command `health:queue-check-dispatch-jobs`. Workers must process every configured queue. The dispatcher does not run automatically when you execute checks.

Use a cache shared between the dispatcher, workers and web process. `Key` changes the default `health:queue:heartbeat` prefix. Queue names are appended to it.

## Replacing the job

Set `Config.JobFactory` to return your own serializable job. Its exported fields must carry the heartbeat key and store. The returned type is registered with Laravel's queue worker, not just dispatched.

```go
type ProbeJob struct { Heartbeat health.HeartbeatJob }

func (j ProbeJob) Handle(ctx context.Context) error {
    return j.Heartbeat.Handle(ctx)
}

// Inside the package configuration callback:
cfg.JobFactory = func(j health.HeartbeatJob) any {
    return ProbeJob{Heartbeat: j}
}
```
