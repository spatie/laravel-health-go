package health

import (
	"context"
	"errors"
	"io/fs"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type Config struct {
	Checks                   []Registration
	Stores                   []ResultStore
	Notifications            []Notifier
	NotificationsEnabled     bool
	OnlyOnFailure            bool
	NotificationThrottle     time.Duration
	SecretToken              string
	JSONFailureStatus        int
	TreatSkippedAsFailure    bool
	FreshResults             bool
	OhDearSecret, OhDearPath string
	// JobFactory must return a serializable job implementing Handle(context.Context) error.
	// The factory's zero-input result is registered with the actual queue worker.
	JobFactory func(HeartbeatJob) any
	// PageRenderer replaces the complete dashboard, including its theme and markup.
	PageRenderer func(context.Context, *Snapshot) (string, error)
}

type Package struct{ configure []func(*Config) }

func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }
func From(ctx context.Context) *Runner        { return laravel.ServicesOf[*Runner](ctx) }

func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		Stores:                []ResultStore{CacheStore{}},
		NotificationsEnabled:  env.Bool("HEALTH_NOTIFICATIONS_ENABLED", true),
		OnlyOnFailure:         env.Bool("HEALTH_ONLY_ON_FAILURE", false),
		NotificationThrottle:  time.Duration(env.Int("HEALTH_NOTIFICATION_THROTTLE_MINUTES", 60)) * time.Minute,
		SecretToken:           env.String("HEALTH_SECRET_TOKEN", ""),
		JSONFailureStatus:     env.Int("HEALTH_JSON_FAILURE_STATUS", 200),
		TreatSkippedAsFailure: env.Bool("HEALTH_TREAT_SKIPPED_AS_FAILURE", true),
		FreshResults:          env.Bool("HEALTH_FRESH_RESULTS", true),
		OhDearSecret:          env.String("OH_DEAR_HEALTH_CHECK_SECRET", ""),
		JobFactory:            func(j HeartbeatJob) any { return j },
		PageRenderer:          RenderPage,
	}
	for _, change := range p.configure {
		change(&cfg)
	}
	checks, err := validateChecks(cfg.Checks)
	if err != nil {
		return err
	}
	cfg.Checks = checks
	if cfg.JobFactory == nil || cfg.PageRenderer == nil {
		return errors.New("health: job factory and page renderer must not be nil")
	}
	if cfg.JSONFailureStatus < 100 || cfg.JSONFailureStatus > 599 {
		return errors.New("health: invalid JSON failure status")
	}
	if cfg.NotificationThrottle < 0 {
		return errors.New("health: notification throttle must not be negative")
	}
	files, err := fs.Sub(views, "views")
	if err != nil {
		return err
	}
	runner := &Runner{config: cfg}
	app.Services(runner)
	app.Views("health", files)
	app.Jobs(cfg.JobFactory(HeartbeatJob{}))
	app.Commands(&RunCommand{}, &ListCommand{}, &PauseCommand{}, &ResumeCommand{}, &ScheduleHeartbeatCommand{}, &DispatchQueueJobsCommand{})
	if cfg.OhDearPath != "" {
		if cfg.OhDearSecret == "" {
			return errors.New("health: Oh Dear endpoint requires a secret")
		}
		app.Bare(func(route *routing.Router, _ *config.Config) {
			route.Get(cfg.OhDearPath, func(r *web.Request) *web.Response { return OhDear(r) })
		})
	}
	return nil
}

var _ laravel.Package = (*Package)(nil)
