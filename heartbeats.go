package health

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/queue"
)

type HeartbeatJob struct{ Key, Store string }

func (j HeartbeatJob) Handle(ctx context.Context) error {
	return cacheFor(ctx, j.Store).Put(ctx, j.Key, date.Now(ctx).UnixNano(), 365*24*time.Hour)
}

type ScheduleCheck struct {
	Key, Store, HeartbeatURL string
	MaxAge                   time.Duration
}

func (c ScheduleCheck) key() string {
	if c.Key != "" {
		return c.Key
	}
	return "health:schedule:heartbeat"
}
func (c ScheduleCheck) Run(ctx context.Context) (Result, error) {
	max := c.MaxAge
	if max == 0 {
		max = time.Minute
	}
	r, err := heartbeatResult(ctx, c.Store, c.key(), max, "schedule")
	if err == nil && r.Status == OK && c.HeartbeatURL != "" {
		r, err = (PingCheck{URL: c.HeartbeatURL}).Run(ctx)
	}
	return r, err
}

type QueueCheck struct {
	Key, Store string
	Queues     []string
	MaxAge     time.Duration
}

func (c QueueCheck) key(name string) string {
	key := c.Key
	if key == "" {
		key = "health:queue:heartbeat"
	}
	return key + "." + name
}
func (c QueueCheck) queues() []string {
	if len(c.Queues) == 0 {
		return []string{"default"}
	}
	return c.Queues
}
func (c QueueCheck) Run(ctx context.Context) (Result, error) {
	max := c.MaxAge
	if max == 0 {
		max = 5 * time.Minute
	}
	failures := []string{}
	for _, name := range c.queues() {
		r, err := heartbeatResult(ctx, c.Store, c.key(name), max, name+" queue")
		if err != nil {
			return Result{}, err
		}
		if r.Status != OK {
			failures = append(failures, r.NotificationMessage)
		}
	}
	r := Result{Status: OK, Meta: map[string]any{"failures": failures}}
	if len(failures) > 0 {
		r.Status = Failed
		r.NotificationMessage = "Queue jobs running failed. Check meta for more information."
	}
	return r, nil
}

func heartbeatResult(ctx context.Context, store, key string, max time.Duration, name string) (Result, error) {
	last, found, err := cacheFor(ctx, store).Get[int64](ctx, key)
	if err != nil {
		return Result{}, err
	}
	if !found {
		return Result{Status: Failed, NotificationMessage: "The " + name + " did not run yet."}, nil
	}
	age := date.Now(ctx).Sub(time.Unix(0, last))
	if age > max {
		return Result{Status: Failed, NotificationMessage: fmt.Sprintf("The last run of the %s was %.2f minutes ago.", name, age.Minutes())}, nil
	}
	return Result{Status: OK}, nil
}

func ScheduleHeartbeat(ctx context.Context) error {
	for _, registration := range From(ctx).Checks() {
		var check ScheduleCheck
		switch c := registration.Check.(type) {
		case ScheduleCheck:
			check = c
		case *ScheduleCheck:
			check = *c
		default:
			continue
		}
		if err := (HeartbeatJob{Key: check.key(), Store: check.Store}).Handle(ctx); err != nil {
			return err
		}
	}
	return nil
}

func DispatchQueueJobs(ctx context.Context) error {
	h := From(ctx)
	for _, registration := range h.Checks() {
		var check QueueCheck
		switch c := registration.Check.(type) {
		case QueueCheck:
			check = c
		case *QueueCheck:
			check = *c
		default:
			continue
		}
		for _, name := range check.queues() {
			job := h.config.JobFactory(HeartbeatJob{Key: check.key(name), Store: check.Store})
			if _, err := queue.OnQueue(name).Dispatch(ctx, job); err != nil {
				return err
			}
		}
	}
	return nil
}
