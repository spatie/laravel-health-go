---
title: Environment
weight: 4
---

This check makes sure your application is running in the expected environment. By default, the expected environment is production.

```go
health.Register("Environment", health.EnvironmentCheck{})
```

## Setting the expected environment

Set `Expected: "staging"` to check another environment. The result metadata contains both the actual and expected environment.
