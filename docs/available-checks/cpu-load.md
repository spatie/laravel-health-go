---
title: CPU load
weight: 5
---

This check makes sure your CPU load isn't too high.

## Installation

The check is included in this Go package. It needs an operating system that provides load averages. Windows is not supported.

## Usage

The check monitors Unix CPU load numbers. You can choose the load average over the last minute, five minutes or fifteen minutes using `Period`.

Here's how you can register a check for the last five minutes.

```go
func cpuCheck() health.Registration {
	return health.Register("CPULoad", health.CPULoadCheck{
		Period:    5 * time.Minute,
		WarnAbove: 2,
		FailAbove: 4,
	})
}
```

By default, the check uses the last minute, warns above 1 and fails above 2. Register multiple checks with different names to monitor more than one period.
