package health

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"go.laravel.com/storage"
)

type BackupFile struct {
	Path     string
	Size     int64
	Modified time.Time
}

// BackupsCheck accepts either a local glob, a Laravel disk directory, or an
// application-owned listing function. Listings can supply metadata in one call.
type BackupsCheck struct {
	Glob, Disk, Directory       string
	List                        func(context.Context) ([]BackupFile, error)
	ParseModified               func(BackupFile) (time.Time, error)
	YoungestAfter, OldestBefore time.Time
	MinimumBytes                int64
	OnlyFirstAndLast            bool
	MinimumCount, MaximumCount  *int
}

func (c BackupsCheck) Run(ctx context.Context) (Result, error) {
	files, err := c.files(ctx)
	if err != nil {
		return Result{}, err
	}
	for i := range files {
		if c.ParseModified != nil {
			files[i].Modified, err = c.ParseModified(files[i])
			if err != nil {
				return Result{}, err
			}
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Modified.Before(files[j].Modified) })
	r := Result{Status: Failed, Meta: map[string]any{"backup_count": len(files), "minimum_size": c.MinimumBytes}}
	switch {
	case len(files) == 0:
		r.NotificationMessage = "No backups found"
		return r, nil
	case c.MinimumCount != nil && len(files) < *c.MinimumCount:
		r.NotificationMessage = "Not enough backups found"
		return r, nil
	case c.MaximumCount != nil && len(files) > *c.MaximumCount:
		r.NotificationMessage = "Too many backups found"
		return r, nil
	}
	oldest, youngest := files[0], files[len(files)-1]
	r.Meta["youngest_backup"], r.Meta["oldest_backup"] = youngest.Modified, oldest.Modified
	if !c.YoungestAfter.IsZero() && !youngest.Modified.After(c.YoungestAfter) {
		r.NotificationMessage = "The youngest backup was too old"
		return r, nil
	}
	if !c.OldestBefore.IsZero() && !oldest.Modified.Before(c.OldestBefore) {
		r.NotificationMessage = "The oldest backup was too young"
		return r, nil
	}
	if c.OnlyFirstAndLast {
		files = []BackupFile{oldest, youngest}
	}
	// PHP accepts the set when at least one selected backup meets the size limit.
	for _, f := range files {
		if f.Size >= c.MinimumBytes {
			r.Status = OK
			return r, nil
		}
	}
	r.NotificationMessage = "Backups are not large enough"
	return r, nil
}

func (c BackupsCheck) files(ctx context.Context) ([]BackupFile, error) {
	if c.List != nil {
		return c.List(ctx)
	}
	files := []BackupFile{}
	if c.Disk != "" {
		disk := storage.Use(c.Disk)
		for path, err := range disk.Files(ctx, c.Directory) {
			if err != nil {
				return nil, err
			}
			size, err := disk.Size(ctx, path)
			if err != nil {
				return nil, err
			}
			modified, err := disk.LastModified(ctx, path)
			if err != nil {
				return nil, err
			}
			files = append(files, BackupFile{path, size, modified})
		}
		return files, nil
	}
	if c.Glob == "" {
		return nil, fmt.Errorf("health: backups require Glob, Disk or List")
	}
	paths, err := filepath.Glob(c.Glob)
	if err != nil {
		return nil, err
	}
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			files = append(files, BackupFile{path, info.Size(), info.ModTime()})
		}
	}
	return files, nil
}
