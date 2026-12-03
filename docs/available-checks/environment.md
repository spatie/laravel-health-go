---
title: Environment
weight: 11
---

This check makes sure your application is running in the right environment. By default, it fails when the environment is not `production`.

## Usage

Here's how you can register the check.

```go
func environmentCheck() health.Registration {
	return health.Register("Environment", health.EnvironmentCheck{})
}
```

### Customizing the environment

To customize the expected environment, set `Expected`, for example `health.EnvironmentCheck{Expected: "staging"}`.
