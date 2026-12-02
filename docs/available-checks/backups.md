---
title: Backups
weight: 14
---

This check monitors backup counts, ages and file sizes.

```go
minimum := 3
health.Register("Backups", health.BackupsCheck{
    Glob: "/var/backups/*.zip",
    MinimumCount: &minimum,
    MinimumBytes: 1024*1024,
})
```

Supply a local `Glob`, a Laravel `Disk` with `Directory`, or a custom `List` function returning `[]health.BackupFile`. A custom listing takes precedence and can fetch remote metadata in one request. `ParseModified` can derive timestamps from filenames instead of modification times.

Set `YoungestAfter` and `OldestBefore` to absolute timestamps for age limits. Equality does not pass either boundary. Compute relative timestamps inside a custom check's Run method rather than freezing them at application startup.

Use `MinimumCount` and `MaximumCount` pointers for optional limits, including zero. No files always fails. Set `OnlyFirstAndLast` to restrict the size check to the oldest and youngest backups.

As in PHP, the size requirement passes when **at least one** selected backup meets `MinimumBytes`. It does not require every file to meet that size. Use a custom check if your backup policy differs.
