---
title: Horizon
weight: 13
---

This check makes sure Horizon is running. It reports a warning when the first supervisor is paused and a failure when no supervisors are running.

Laravel Go does not include PHP Horizon. To monitor an existing Horizon deployment, provide a function that reads its supervisor statuses. To monitor native Laravel Go workers, use the [queue check](queue.md).

## Usage

Here's how you can register the check.

```go
func horizonCheck(supervisors func(context.Context) ([]string, error)) health.Registration {
	return health.Register("Horizon", health.HorizonCheck{Supervisors: supervisors})
}
```

## Ping configuration

Set `HeartbeatURL` to ping an external monitor after a healthy check. Unlike PHP, a failed ping also makes the check fail.

### Fail after minutes

Set `Registration.FailAfter` to report warnings before failures, for example `3*time.Minute`. This can avoid false alarms during deployments. The grace period uses Laravel's cache.
