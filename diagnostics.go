package health

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/load"
	"go.laravel.com/db"
)

type UsedDiskSpaceCheck struct {
	Path                 string
	WarnAbove, FailAbove float64
	Usage                func(context.Context, string) (float64, error)
}

func (c UsedDiskSpaceCheck) Run(ctx context.Context) (Result, error) {
	path := c.Path
	if path == "" {
		path = "."
	}
	measure := c.Usage
	if measure == nil {
		measure = func(ctx context.Context, path string) (float64, error) {
			u, err := disk.UsageWithContext(ctx, path)
			if err != nil {
				return 0, err
			}
			return math.Ceil(u.UsedPercent), nil
		}
	}
	warn, fail := c.WarnAbove, c.FailAbove
	if warn == 0 {
		warn = 70
	}
	if fail == 0 {
		fail = 90
	}
	return (ThresholdCheck{Measure: func(ctx context.Context) (float64, error) { return measure(ctx, path) }, WarnAbove: &warn, FailAbove: fail, Unit: "%"}).Run(ctx)
}

// CPULoadCheck requires an OS that supports load averages. Windows returns an error.
type CPULoadCheck struct {
	Period               time.Duration
	WarnAbove, FailAbove float64
}

func (c CPULoadCheck) Run(ctx context.Context) (Result, error) {
	period := c.Period
	if period == 0 {
		period = time.Minute
	}
	if period != time.Minute && period != 5*time.Minute && period != 15*time.Minute {
		return Result{}, fmt.Errorf("health: CPU load period must be 1, 5 or 15 minutes")
	}
	warn, fail := c.WarnAbove, c.FailAbove
	if warn == 0 {
		warn = 1
	}
	if fail == 0 {
		fail = 2
	}
	return (ThresholdCheck{WarnAbove: &warn, FailAbove: fail, Measure: func(ctx context.Context) (float64, error) {
		avg, err := load.AvgWithContext(ctx)
		if err != nil {
			return 0, err
		}
		switch period {
		case 5 * time.Minute:
			return avg.Load5, nil
		case 15 * time.Minute:
			return avg.Load15, nil
		default:
			return avg.Load1, nil
		}
	}}).Run(ctx)
}

// DatabaseSizeCheck reports rounded decimal GB from a MySQL or PostgreSQL database.
type DatabaseSizeCheck struct {
	Connection  string
	FailAboveGB float64
}

func (c DatabaseSizeCheck) Run(ctx context.Context) (Result, error) {
	if c.Connection != "" {
		ctx = db.Connection(ctx, c.Connection)
	}
	fail := c.FailAboveGB
	if fail == 0 {
		fail = 1
	}
	return (ThresholdCheck{Inclusive: true, FailAbove: fail, Unit: " GB", Measure: func(ctx context.Context) (float64, error) {
		conn := db.From(ctx)
		var query string
		switch conn.Dialect() {
		case db.MySQL, db.MariaDB:
			query = "SELECT COALESCE(SUM(data_length + index_length), 0) FROM information_schema.tables WHERE table_schema = DATABASE()"
		case db.Postgres:
			query = "SELECT pg_database_size(current_database())"
		default:
			return 0, fmt.Errorf("health: database size is unsupported for %s", conn.Dialect())
		}
		bytes, err := conn.SelectOne[float64](ctx, query)
		return math.Round(bytes/1024/1024/1000*100) / 100, err
	}}).Run(ctx)
}

type DatabaseConnectionCountCheck struct {
	Connection string
	WarnAbove  *float64
	FailAbove  float64
}

func (c DatabaseConnectionCountCheck) Run(ctx context.Context) (Result, error) {
	if c.Connection != "" {
		ctx = db.Connection(ctx, c.Connection)
	}
	fail := c.FailAbove
	if fail == 0 {
		fail = 50
	}
	return (ThresholdCheck{WarnAbove: c.WarnAbove, FailAbove: fail, Unit: " connections", Measure: func(ctx context.Context) (float64, error) {
		conn := db.From(ctx)
		switch conn.Dialect() {
		case db.MySQL, db.MariaDB:
			return conn.SelectOne[float64](ctx, "SELECT COUNT(*) FROM information_schema.PROCESSLIST")
		case db.Postgres:
			return conn.SelectOne[float64](ctx, "SELECT COUNT(*) FROM pg_stat_activity")
		default:
			return 0, fmt.Errorf("health: connection count is unsupported for %s", conn.Dialect())
		}
	}}).Run(ctx)
}

type DatabaseTableSizeCheck struct {
	Connection string
	Tables     map[string]float64
}

func (c DatabaseTableSizeCheck) Run(ctx context.Context) (Result, error) {
	if c.Connection != "" {
		ctx = db.Connection(ctx, c.Connection)
	}
	conn := db.From(ctx)
	r := Result{Status: OK, ShortSummary: "Table sizes are ok", Meta: map[string]any{}}
	for table, max := range c.Tables {
		var bytes float64
		var err error
		switch conn.Dialect() {
		case db.MySQL, db.MariaDB:
			bytes, err = conn.SelectOne[float64](ctx, "SELECT data_length + index_length FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?", table)
		case db.Postgres:
			bytes, err = conn.SelectOne[float64](ctx, "SELECT pg_total_relation_size(?)", table)
		default:
			return Result{}, fmt.Errorf("health: table size is unsupported for %s", conn.Dialect())
		}
		if err != nil {
			return Result{}, err
		}
		mb := bytes / 1024 / 1024
		r.Meta[table] = map[string]float64{"actualSize": mb, "maxSize": max}
		if mb > max {
			r.Status = Failed
			r.ShortSummary = "Tables are too big"
			r.NotificationMessage += fmt.Sprintf("`%s` (%g MB) exceeds %g MB. ", table, mb, max)
		}
	}
	return r, nil
}
