---
title: CPU load
weight: 6
---

This check monitors your server's load average. It warns above 1 and fails above 2 by default.

```go
health.Register("CPULoad", health.CPULoadCheck{
    Period: 5*time.Minute,
    WarnAbove: 2,
    FailAbove: 4,
})
```

`Period` can be 1, 5 or 15 minutes. The default is one minute. These are load averages, not CPU usage percentages or a delay before running. A value equal to a threshold does not cross it. Windows does not provide load averages and returns an error.
