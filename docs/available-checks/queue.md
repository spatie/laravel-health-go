---
title: Queue
weight: 16
---

This check makes sure queued jobs are running. It works by dispatching a test job through a scheduled command and verifying that the job is handled on time.

This check relies on cache.

## Usage

First, schedule `health:queue-check-dispatch-jobs` to run every minute. This command dispatches a small job to each queue you want to monitor.

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("health:queue-check-dispatch-jobs").EveryMinute()
}
```

Next, register a `QueueCheck`. With no options, it monitors the `default` queue and fails if the dispatched job isn't handled within five minutes.

```go
func queueCheck() health.Registration {
	return health.Register("Queue", health.QueueCheck{})
}
```

Set `Queues` to monitor different queues. Make sure workers process all of them.

```go
func applicationQueueCheck() health.Registration {
	return health.Register("Queue", health.QueueCheck{Queues: []string{"email", "payment"}})
}
```

### Customizing job time

Set `MaxAge`, for example `10*time.Minute`, to change how long a heartbeat remains healthy.

### Customize the cache store

Set `Store` to a shared cache store accessible to the scheduler, workers and web process. The test job writes a timestamp there for the check to read.

### Replacing the job

Set `Config.JobFactory` to use your own serializable job. The selected type is registered with Laravel's queue worker.

```go
type ProbeJob struct{ Heartbeat health.HeartbeatJob }

func (j ProbeJob) Handle(ctx context.Context) error {
	return j.Heartbeat.Handle(ctx)
}

func configureJob(cfg *health.Config) {
	cfg.JobFactory = func(j health.HeartbeatJob) any {
		return ProbeJob{Heartbeat: j}
	}
}
```
