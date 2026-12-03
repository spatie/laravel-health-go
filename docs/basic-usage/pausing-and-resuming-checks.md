---
title: Pausing and resuming checks
weight: 5
---

You might want to temporarily pause checks to avoid unnecessary alerts during deployments or maintenance.

## Pause checks

You can pause checks for a specified duration. By default, the Go command pauses checks for 60 minutes. Use `--minutes` to change this.

```sh
go run . health:pause --minutes=5
```

During the pause period, checks will not run and no alerts will be triggered. Endpoints continue to serve the previous stored results.

## Resume checks

If you need to resume checks before the pause ends, use the following command:

```sh
go run . health:resume
```

Use a shared default cache when the CLI and server run in separate processes.
