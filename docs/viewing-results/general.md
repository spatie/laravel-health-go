---
title: General
weight: 1
---

This package provides several ways of listing the latest check results.

- [on a webpage](on-a-webpage.md)
- [on the CLI](on-the-cli.md)
- [as JSON](as-json.md)

Each reads the first configured result store.

## Customizing the titles of the checks

Set `Label` on a registration to customize the title shown on the health dashboard and in Oh Dear.

```go
func diskCheck() health.Registration {
	check := health.Register("UsedDiskSpace", health.UsedDiskSpaceCheck{})
	check.Label = "Disk space on main disk"
	return check
}
```
