package health_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	health "github.com/spatie/laravel-health-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
)

func newApp(t testing.TB, configure func(*health.Config), with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{health.New(configure)},
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/health", health.Simple)
			route.Get("/results", health.JSONResults)
			route.Get("/page", health.Page)
		}},
	}, with...)
}

func probe(status health.Status) health.CheckFunc {
	return func(context.Context) (health.Result, error) { return health.Result{Status: status}, nil }
}

func run(t *testing.T, client *laraveltest.Client) *health.Snapshot {
	t.Helper()
	s, err := health.From(client.Context()).Run(client.Context(), health.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if s == nil {
		t.Fatal("unexpected paused run")
	}
	return s
}

func TestRunPreservesOrderAndReportsCrashesAndSkips(t *testing.T) {
	boom := errors.New("probe broke")
	client := newApp(t, func(c *health.Config) {
		c.Checks = []health.Registration{
			health.Register("first", probe(health.OK)),
			{Name: "skipped", Check: probe(health.Failed), Conditions: []func(context.Context) bool{func(context.Context) bool { return false }}},
			health.Register("broken", health.CheckFunc(func(context.Context) (health.Result, error) { return health.Result{}, boom })),
		}
	})
	events := eventtest.New(client)
	s := run(t, client)
	for i, want := range []health.Status{health.OK, health.Skipped, health.Crashed} {
		if s.CheckResults[i].Status != want {
			t.Fatalf("result %d = %+v", i, s.CheckResults[i])
		}
	}
	client.AssertReported(boom)
	events.AssertDispatchedTimes[health.CheckStarting](2)
	events.AssertDispatchedTimes[health.CheckEnded](2)
	if s.AllChecksOK(false) || !s.CommandFailed() {
		t.Fatal("crash must fail health and command")
	}
	latest, err := health.From(client.Context()).Latest(client.Context())
	if err != nil || latest.CheckResults[2].Name != "broken" {
		t.Fatalf("stored results = %+v, %v", latest, err)
	}
}

func TestGraceBoundaryRecoveryAndPause(t *testing.T) {
	client := newApp(t, func(c *health.Config) {
		c.Checks = []health.Registration{{Name: "ping", Check: probe(health.Failed), FailAfter: 5 * time.Minute}}
	})
	client.Freeze()
	h := health.From(client.Context())
	if run(t, client).CheckResults[0].Status != health.Warning {
		t.Fatal("first failure must warn")
	}
	client.Travel(5*time.Minute - time.Nanosecond)
	if run(t, client).CheckResults[0].Status != health.Warning {
		t.Fatal("must warn before grace boundary")
	}
	client.Travel(time.Nanosecond)
	if run(t, client).CheckResults[0].Status != health.Failed {
		t.Fatal("must fail at grace boundary")
	}
	if err := h.Fake("ping", probe(health.OK)); err != nil {
		t.Fatal(err)
	}
	run(t, client)
	if err := h.Fake("ping", probe(health.Failed)); err != nil {
		t.Fatal(err)
	}
	if run(t, client).CheckResults[0].Status != health.Warning {
		t.Fatal("success must reset grace")
	}
	if err := health.Pause(client.Context(), time.Minute); err != nil {
		t.Fatal(err)
	}
	s, err := h.Run(client.Context(), health.RunOptions{})
	if err != nil || s != nil {
		t.Fatalf("paused run = %+v, %v", s, err)
	}
	if err := health.Resume(client.Context()); err != nil {
		t.Fatal(err)
	}
	run(t, client)
}

func TestScheduleUsesTimezoneAndConditionsAndSkippedPolicy(t *testing.T) {
	client := newApp(t, func(c *health.Config) {
		c.TreatSkippedAsFailure = false
		c.Checks = []health.Registration{
			{Name: "Brussels", Check: probe(health.OK), Cron: "0 2 * * *", Timezone: "Europe/Brussels"},
			{Name: "UTC", Check: probe(health.OK), Cron: "0 2 * * *"},
		}
	})
	client.TravelTo(time.Date(2026, 12, 2, 1, 0, 47, 0, time.UTC))
	s := run(t, client)
	if s.CheckResults[0].Status != health.OK || s.CheckResults[1].Status != health.Skipped {
		t.Fatalf("schedule = %+v", s)
	}
	if !s.AllChecksOK(false) || s.AllChecksOK(true) {
		t.Fatal("skipped policy ignored")
	}
	client.Get("/health").AssertOK().AssertJSONPath("healthy", true)
}

func TestEndpointsSecretsFailuresAndPageEscaping(t *testing.T) {
	client := newApp(t, func(c *health.Config) {
		c.SecretToken = "test-secret"
		c.OhDearPath, c.OhDearSecret = "/oh-dear", "oh-dear-secret"
		c.JSONFailureStatus = 503
		c.Checks = []health.Registration{health.Register("<script>alert(1)</script>", probe(health.Warning))}
	})
	client.Get("/results").AssertStatus(403)
	client.WithHeader("X-Secret-Token", "wrong").Get("/health").AssertStatus(403)
	client.WithHeader("X-Secret-Token", "test-secret").Get("/health").AssertStatus(503).AssertJSONPath("healthy", false)
	client.WithHeader("X-Secret-Token", "test-secret").Get("/results").AssertStatus(503).AssertJSONPath("checkResults.0.status", "warning")
	client.WithHeader("X-Secret-Token", "test-secret").Get("/page").AssertOK().AssertSee("&lt;script&gt;alert(1)&lt;/script&gt;")
	client.Get("/oh-dear").AssertStatus(403)
	client.WithHeader("oh-dear-health-check-secret", "oh-dear-secret").Get("/oh-dear").AssertStatus(503)
}

func TestCancellationDoesNotStorePartialResults(t *testing.T) {
	client := newApp(t, func(c *health.Config) { c.Checks = []health.Registration{health.Register("ok", probe(health.OK))} })
	ctx, cancel := context.WithCancel(client.Context())
	cancel()
	_, err := health.From(ctx).Run(ctx, health.RunOptions{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v", err)
	}
	latest, err := health.From(ctx).Latest(client.Context())
	if err != nil || latest != nil {
		t.Fatalf("partial results stored = %+v, %v", latest, err)
	}
}

func TestCommandsOptionsAndIsolatedRegistration(t *testing.T) {
	pkg := health.New(func(c *health.Config) {
		c.Checks = []health.Registration{health.Register("warning", probe(health.Warning))}
	})
	first := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pkg}})
	second := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pkg}})
	first.Command("health:check --do-not-store-results --no-notification --fail-command-on-failing-check").AssertFailed()
	latest, err := health.From(first.Context()).Latest(first.Context())
	if err != nil || latest != nil {
		t.Fatal("do-not-store-results ignored")
	}
	first.Command("health:check").AssertSuccessful()
	first.Command("health:list").AssertSuccessful().AssertErrorOutputContains("warning")
	first.Command("health:list --fresh --no-notification --do-not-store-results --fail-command-on-failing-check").AssertFailed().AssertErrorOutputContains("warning")
	latest, err = health.From(second.Context()).Latest(second.Context())
	if err != nil || latest != nil {
		t.Fatal("applications shared state")
	}
}

func TestConcurrentRunsAndFakes(t *testing.T) {
	client := newApp(t, func(c *health.Config) { c.Checks = []health.Registration{health.Register("ok", probe(health.OK))} })
	h := health.From(client.Context())
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			if err := h.Fake("ok", probe(health.OK)); err != nil {
				t.Error(err)
			}
			if _, err := h.Run(client.Context(), health.RunOptions{}); err != nil {
				t.Error(err)
			}
			if _, err := h.Latest(client.Context()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

func TestFreshListWithoutStorageUsesFreshResults(t *testing.T) {
	client := newApp(t, func(c *health.Config) {
		c.Checks = []health.Registration{health.Register("probe", probe(health.OK))}
	})
	run(t, client)
	if err := health.From(client.Context()).Fake("probe", probe(health.Failed)); err != nil {
		t.Fatal(err)
	}
	client.Command("health:list --fresh --do-not-store-results --no-notification --fail-command-on-failing-check").
		AssertFailed().AssertErrorOutputContains("failed")
	latest, err := health.From(client.Context()).Latest(client.Context())
	if err != nil || latest.CheckResults[0].Status != health.OK {
		t.Fatalf("stored results changed: %+v, %v", latest, err)
	}
}

func TestDashboardUsesApplicationViewOverride(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{health.New(func(c *health.Config) {
			c.Checks = []health.Registration{health.Register("<probe>", probe(health.OK))}
		})},
		Views: fstest.MapFS{"vendor/health/dashboard.html": &fstest.MapFile{
			Data: []byte(`<h1>{{config.App.Name}}</h1>{{range .CheckResults}}<p>{{.Label}}</p>{{end}}`),
		}},
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/health/page", health.Page)
		}},
	})
	client.Get("/health/page").AssertOK().AssertSee("&lt;probe&gt;").AssertDontSee("Application health")
}
