package health

import (
	"context"
	"errors"
	"flag"
	"time"

	"go.laravel.com/console"
)

type RunCommand struct{ noStore, noNotification, fail bool }

func (*RunCommand) Name() string        { return "health:check" }
func (*RunCommand) Description() string { return "Run all health checks" }
func (c *RunCommand) Flags(f *flag.FlagSet) {
	f.BoolVar(&c.noStore, "do-not-store-results", false, "Do not store results")
	f.BoolVar(&c.noNotification, "no-notification", false, "Do not send notifications")
	f.BoolVar(&c.fail, "fail-command-on-failing-check", false, "Exit with an error when checks fail")
}
func (c *RunCommand) Run(ctx context.Context, out *console.Console) error {
	snapshot, err := From(ctx).Run(ctx, RunOptions{DoNotStoreResults: c.noStore, NoNotification: c.noNotification})
	if err != nil {
		return err
	}
	if snapshot == nil {
		out.Infof("Checks paused")
		return nil
	}
	for _, r := range snapshot.CheckResults {
		out.Infof("%s: %s - %s", r.Label, r.Status, r.Summary())
	}
	if c.fail && snapshot.CommandFailed() {
		return errors.New("health: checks failed")
	}
	return nil
}

type ListCommand struct{ fresh, noStore, noNotification, fail bool }

func (*ListCommand) Name() string        { return "health:list" }
func (*ListCommand) Description() string { return "List stored health results" }
func (c *ListCommand) Flags(f *flag.FlagSet) {
	f.BoolVar(&c.fresh, "fresh", false, "Run checks before listing results")
	f.BoolVar(&c.noStore, "do-not-store-results", false, "Do not store fresh results")
	f.BoolVar(&c.noNotification, "no-notification", false, "Do not send notifications for fresh results")
	f.BoolVar(&c.fail, "fail-command-on-failing-check", false, "Exit with an error when stored checks fail")
}
func (c *ListCommand) Run(ctx context.Context, out *console.Console) error {
	var snapshot *Snapshot
	var err error
	if c.fresh {
		snapshot, err = From(ctx).Run(ctx, RunOptions{DoNotStoreResults: c.noStore, NoNotification: c.noNotification})
		if err != nil {
			return err
		}
	}
	if snapshot == nil {
		snapshot, err = From(ctx).Latest(ctx)
		if err != nil {
			return err
		}
	}
	if snapshot == nil {
		out.Infof("No health results yet")
		return nil
	}
	for _, r := range snapshot.CheckResults {
		out.Infof("%s: %s - %s", r.Label, r.Status, r.Summary())
	}
	if c.fail && snapshot.CommandFailed() {
		return errors.New("health: stored checks failed")
	}
	return nil
}

type PauseCommand struct{ minutes int }

func (*PauseCommand) Name() string        { return "health:pause" }
func (*PauseCommand) Description() string { return "Pause health checks" }
func (c *PauseCommand) Flags(f *flag.FlagSet) {
	f.IntVar(&c.minutes, "minutes", 60, "Pause duration in minutes")
}
func (c *PauseCommand) Run(ctx context.Context, out *console.Console) error {
	return Pause(ctx, time.Duration(c.minutes)*time.Minute)
}

type ResumeCommand struct{}

func (*ResumeCommand) Name() string                                        { return "health:resume" }
func (*ResumeCommand) Description() string                                 { return "Resume health checks" }
func (*ResumeCommand) Run(ctx context.Context, out *console.Console) error { return Resume(ctx) }

type ScheduleHeartbeatCommand struct{}

func (*ScheduleHeartbeatCommand) Name() string        { return "health:schedule-check-heartbeat" }
func (*ScheduleHeartbeatCommand) Description() string { return "Record the scheduler heartbeat" }
func (*ScheduleHeartbeatCommand) Run(ctx context.Context, out *console.Console) error {
	return ScheduleHeartbeat(ctx)
}

type DispatchQueueJobsCommand struct{}

func (*DispatchQueueJobsCommand) Name() string        { return "health:queue-check-dispatch-jobs" }
func (*DispatchQueueJobsCommand) Description() string { return "Dispatch queue heartbeat jobs" }
func (*DispatchQueueJobsCommand) Run(ctx context.Context, out *console.Console) error {
	return DispatchQueueJobs(ctx)
}
