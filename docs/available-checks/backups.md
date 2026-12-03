---
title: Backups
weight: 2
---

Using a package like [spatie/laravel-backup-go](https://spatie.be/docs/laravel-backup-go) you can create backups of your application. The backups are stored as zip files in a directory.

`BackupsCheck` verifies whether your backups are up to date. It can check:

- the age of the youngest backup
- the age of the oldest backup
- the number of backups
- the size of the backups

## Usage

Here's how you can register the check. Set `Glob` to specify where the backups are stored.

```go
func backupCheck() health.Registration {
	return health.Register("Backups", health.BackupsCheck{Glob: "/path/to/backups/*.zip"})
}
```

### Check the number of the backups

Set `MinimumCount` and `MaximumCount` to check whether the number of backups is within a range. Both limits are optional.

```go
func backupCountCheck() health.Registration {
	minimum, maximum := 5, 10
	return health.Register("Backups", health.BackupsCheck{
		Glob:         "/path/to/backups/*.zip",
		MinimumCount: &minimum,
		MaximumCount: &maximum,
	})
}
```

### Check the age of the backups

Set `YoungestAfter` to require a recent backup and `OldestBefore` to require an older backup. Calculate relative dates inside a check so they move forward on each run.

```go
func backupAgeCheck() health.Registration {
	return health.Register("Backups", health.CheckFunc(func(ctx context.Context) (health.Result, error) {
		now := date.Now(ctx)
		return (health.BackupsCheck{
			Glob:          "/path/to/backups/*.zip",
			YoungestAfter: now.Add(-24 * time.Hour),
			OldestBefore:  now.Add(-7 * 24 * time.Hour),
		}).Run(ctx)
	}))
}
```

This example imports `go.laravel.com/date`. It requires a backup newer than one day and an oldest backup older than one week.

### Specify a minimum size

Set `MinimumBytes` to require a minimum backup size. The check passes this requirement when at least one selected backup meets that size.

### Check backups on external filesystems

Set `Disk` to any disk configured in your Laravel Go application and `Directory` to the backup directory.

```go
func remoteBackupCheck() health.Registration {
	return health.Register("Backups", health.BackupsCheck{
		Disk:             "backups",
		Directory:        "backups",
		MinimumBytes:     20 * 1024 * 1024,
		OnlyFirstAndLast: true,
	})
}
```

Set `OnlyFirstAndLast` to check sizes only on the oldest and youngest backups. `ParseModified` can derive timestamps from filenames. For remote listings that can supply all metadata at once, provide a `List` function returning `([]health.BackupFile, error)`.
