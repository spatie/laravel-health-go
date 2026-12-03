---
title: Used disk space
weight: 21
---

This check monitors the percentage of used disk space.

By default, this check sends:

- a warning when used disk space is above 70%
- a failure when used disk space is above 90%

## Usage

Here's how you can register the check.

```go
func diskSpaceCheck() health.Registration {
	return health.Register("UsedDiskSpace", health.UsedDiskSpaceCheck{
		Path:      "/",
		WarnAbove: 70,
		FailAbove: 90,
	})
}
```

The default path is the current directory.

### Customizing the thresholds

Set `WarnAbove` and `FailAbove` to customize the disk usage percentages. Set `Path` to choose which filesystem to check.
