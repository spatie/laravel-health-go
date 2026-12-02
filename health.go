// Package health monitors application services with customizable checks and result stores.
package health

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/event"
)

type Status string

const (
	OK      Status = "ok"
	Warning Status = "warning"
	Failed  Status = "failed"
	Crashed Status = "crashed"
	Skipped Status = "skipped"
)

// Result is a check's outcome. The runner supplies Name, Label and EndedAt.
type Result struct {
	Name                string         `json:"name"`
	Label               string         `json:"label"`
	Status              Status         `json:"status"`
	NotificationMessage string         `json:"notificationMessage"`
	ShortSummary        string         `json:"shortSummary"`
	Meta                map[string]any `json:"meta"`
	EndedAt             time.Time      `json:"-"`
}

func (r Result) Summary() string {
	if r.ShortSummary != "" {
		return r.ShortSummary
	}
	return string(r.Status)
}

type Snapshot struct {
	FinishedAt   int64    `json:"finishedAt"`
	CheckResults []Result `json:"checkResults"`
}

func (s Snapshot) AllChecksOK(treatSkippedAsFailure bool) bool {
	for _, r := range s.CheckResults {
		if r.Status != OK && (treatSkippedAsFailure || r.Status != Skipped) {
			return false
		}
	}
	return true
}

func (s Snapshot) CommandFailed() bool {
	for _, r := range s.CheckResults {
		if r.Status == Warning || r.Status == Failed || r.Status == Crashed {
			return true
		}
	}
	return false
}

type Check interface {
	Run(context.Context) (Result, error)
}
type CheckFunc func(context.Context) (Result, error)

func (f CheckFunc) Run(ctx context.Context) (Result, error) { return f(ctx) }

// Registration gives a check its identity, schedule, conditions and failure grace period.
// Configure registrations before starting the application.
type Registration struct {
	Name       string
	Label      string
	Check      Check
	Cron       string
	Timezone   string
	Conditions []func(context.Context) bool
	FailAfter  time.Duration
	CacheStore string
	schedule   cron.Schedule
}

func Register(name string, check Check) Registration {
	return Registration{Name: name, Label: name, Check: check}
}

type CheckStarting struct{ Name, Label string }
type CheckEnded struct{ Result Result }
type Checked struct{ Snapshot Snapshot }

type RunOptions struct{ DoNotStoreResults, NoNotification bool }

// Runner serializes runs on an application instance. Shared cache coordinates
// pauses, grace periods and notification throttling across processes.
type Runner struct {
	mu       sync.Mutex
	checksMu sync.RWMutex
	config   Config
}

func (h *Runner) Checks() []Registration {
	h.checksMu.RLock()
	defer h.checksMu.RUnlock()
	return append([]Registration(nil), h.config.Checks...)
}

// Fake replaces a probe without changing its registration.
func (h *Runner) Fake(name string, replacement Check) error {
	h.checksMu.Lock()
	defer h.checksMu.Unlock()
	if replacement == nil {
		return errors.New("health: replacement check is nil")
	}
	for i := range h.config.Checks {
		if h.config.Checks[i].Name == name {
			h.config.Checks[i].Check = replacement
			return nil
		}
	}
	return fmt.Errorf("health: unknown check %q", name)
}

// Run returns nil while paused, leaving stored results untouched.
// Probe errors become crashed results. Cancellation and infrastructure errors propagate.
func (h *Runner) Run(ctx context.Context, options RunOptions) (*Snapshot, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	paused, err := cache.Has(ctx, "health:paused")
	if err != nil || paused {
		return nil, err
	}
	snapshot := &Snapshot{CheckResults: make([]Result, 0, len(h.config.Checks))}
	for _, check := range h.Checks() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		now := date.Now(ctx)
		due := true
		if check.schedule != nil {
			due = check.schedule.Next(now.Truncate(time.Minute).Add(-time.Nanosecond)).Equal(now.Truncate(time.Minute))
		}
		for _, condition := range check.Conditions {
			if !condition(ctx) {
				due = false
				break
			}
		}
		result := Result{Status: Skipped}
		if due {
			if err := event.Dispatch(ctx, CheckStarting{check.Name, check.Label}); err != nil {
				return nil, err
			}
			result, err = check.Check.Run(ctx)
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if err != nil {
				laravel.Report(ctx, fmt.Errorf("health: check %s: %w", check.Name, err))
				result = Result{Status: Crashed, ShortSummary: "Check did not complete"}
			}
			if result.Status == "" {
				result.Status = OK
			}
			switch result.Status {
			case OK, Warning, Failed, Crashed, Skipped:
			default:
				return nil, fmt.Errorf("health: check %s returned invalid status %q", check.Name, result.Status)
			}
			if err := applyGrace(ctx, check, &result); err != nil {
				return nil, err
			}
		}
		result.Name, result.Label, result.EndedAt = check.Name, check.Label, date.Now(ctx)
		if result.Meta == nil {
			result.Meta = map[string]any{}
		}
		if result.ShortSummary == "" {
			result.ShortSummary = result.Summary()
		}
		if due {
			if err := event.Dispatch(ctx, CheckEnded{result}); err != nil {
				return nil, err
			}
		}
		snapshot.CheckResults = append(snapshot.CheckResults, result)
	}
	snapshot.FinishedAt = date.Now(ctx).Unix()
	if !options.NoNotification {
		if err := h.notify(ctx, *snapshot); err != nil {
			return nil, err
		}
	}
	if !options.DoNotStoreResults {
		for _, store := range h.config.Stores {
			if err := store.Save(ctx, *snapshot); err != nil {
				return nil, fmt.Errorf("health: save results: %w", err)
			}
		}
	}
	if err := event.Dispatch(ctx, Checked{*snapshot}); err != nil {
		return nil, err
	}
	return snapshot, nil
}

func applyGrace(ctx context.Context, check Registration, result *Result) error {
	if check.FailAfter <= 0 {
		return nil
	}
	store := cacheFor(ctx, check.CacheStore)
	key := "health:first-failure:" + check.Name
	if result.Status == OK {
		return store.Forget(ctx, key)
	}
	if result.Status != Failed {
		return nil
	}
	now := date.Now(ctx).UnixNano()
	if _, err := store.Add(ctx, key, now, 365*24*time.Hour); err != nil {
		return err
	}
	first, _, err := store.Get[int64](ctx, key)
	if err != nil {
		return err
	}
	if time.Duration(now-first) < check.FailAfter {
		result.Status = Warning
	}
	return nil
}

func (h *Runner) Latest(ctx context.Context) (*Snapshot, error) {
	if len(h.config.Stores) == 0 {
		return nil, nil
	}
	return h.config.Stores[0].Latest(ctx)
}

func Pause(ctx context.Context, duration time.Duration) error {
	if duration <= 0 {
		return errors.New("health: pause duration must be positive")
	}
	return cache.Put(ctx, "health:paused", true, duration)
}
func Resume(ctx context.Context) error { return cache.Forget(ctx, "health:paused") }

func cacheFor(ctx context.Context, name string) *cache.Cache {
	if name == "" {
		name = config.From(ctx).Cache.Store
	}
	return cache.Named(ctx, name)
}

func validateChecks(checks []Registration) ([]Registration, error) {
	checks = append([]Registration(nil), checks...)
	names := map[string]bool{}
	for i := range checks {
		c := &checks[i]
		if strings.TrimSpace(c.Name) == "" || c.Check == nil {
			return nil, errors.New("health: checks require a name and probe")
		}
		if names[c.Name] {
			return nil, fmt.Errorf("health: duplicate check name %q", c.Name)
		}
		names[c.Name] = true
		if c.Label == "" {
			c.Label = c.Name
		}
		if c.Timezone != "" {
			if _, err := time.LoadLocation(c.Timezone); err != nil {
				return nil, err
			}
		}
		if c.Cron != "" {
			zone := c.Timezone
			if zone == "" {
				zone = "UTC"
			}
			expr := "CRON_TZ=" + zone + " " + c.Cron
			schedule, err := cron.ParseStandard(expr)
			if err != nil {
				return nil, fmt.Errorf("health: %s schedule: %w", c.Name, err)
			}
			c.schedule = schedule
		}
	}
	return checks, nil
}
