---
title: Used disk space
weight: 6
---

This check makes sure you're not running out of disk space. It warns above 70% usage and fails above 90% by default.

```go
health.Register("UsedDiskSpace", health.UsedDiskSpaceCheck{
    Path: "/",
    WarnAbove: 70,
    FailAbove: 90,
})
```

The default path is the current directory. Usage is rounded up to a whole percentage. Equality with either threshold does not cross it. Set `Usage` to supply a different platform measurement function, including in tests. Native measurement uses gopsutil rather than shelling out to `df`.
