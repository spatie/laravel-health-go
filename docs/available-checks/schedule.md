---
title: Schedule
weight: 19
---

This check makes sure the scheduler is running. If it detects that the scheduler is not running every minute, it fails.

This check relies on cache.

## Usage

First, register the `ScheduleCheck`.

```go
func schedulerCheck() health.Registration {
	return health.Register("Schedule", health.ScheduleCheck{})
}
```

Next, schedule `health:schedule-check-heartbeat` to run every minute. We recommend putting this as the last command in your schedule.

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("health:schedule-check-heartbeat").EveryMinute()
}
```

Run `go run . schedule:work` under a process supervisor.

### Customize the cache store

Set `Store` to a shared cache store accessible to both the scheduler and the health-check process.

### Customizing the maximum heart beat age

The heartbeat command writes the current timestamp to cache. By default, the check fails when that timestamp is more than one minute old. Set `MaxAge` to allow more time.

```go
func schedulerCheckWithGrace() health.Registration {
	return health.Register("Schedule", health.ScheduleCheck{
		Store:  "redis",
		MaxAge: 2 * time.Minute,
	})
}
```

### Checking individual scheduled tasks

To monitor individual scheduled tasks, take a look at [our schedule monitor package](https://spatie.be/docs/laravel-schedule-monitor-go/v1/introduction).

## Ping configuration

Set `HeartbeatURL` to ping an external monitoring service when the check passes. Unlike the PHP check, a failed ping also makes this check fail. The ping runs when the health check runs, not when the heartbeat command writes its timestamp.
