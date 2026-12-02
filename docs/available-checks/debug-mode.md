---
title: Debug mode
weight: 3
---

This check makes sure debug mode is set to the expected value. By default, the expected value is false.

```go
health.Register("DebugMode", health.DebugModeCheck{})
```

## Setting the expected debug mode

Use `health.DebugModeCheck{Expected: true}` when you expect debug mode to be enabled. The check reads the host application's typed configuration, not the process environment directly.
