---
title: Debug mode
weight: 10
---

This check makes sure debug mode is set to `false`. It will fail when debug mode is `true`.

## Usage

Here's how you can register the check.

```go
func debugModeCheck() health.Registration {
	return health.Register("DebugMode", health.DebugModeCheck{})
}
```

Set `Expected: true` if your application should have debug mode enabled.
