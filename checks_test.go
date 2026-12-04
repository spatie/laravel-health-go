package health_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	health "github.com/spatie/laravel-health-go"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"
	"go.laravel.com/queuetest"
)

func TestMissingRedisConnectionsReportFailure(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{})
	ctx := client.Context()
	result, err := (health.RedisCheck{Connection: "missing"}).Run(ctx)
	if err != nil || result.Status != health.Failed || result.Meta["connection_name"] != "missing" {
		t.Fatalf("missing Redis connection = %+v, %v", result, err)
	}
	if _, err := (health.RedisMemoryUsageCheck{Connection: "missing"}).Run(ctx); err == nil {
		t.Fatal("missing Redis memory connection should return an error")
	}
}

func TestDiskThresholdsAreStrictAndFailureWins(t *testing.T) {
	for _, tc := range []struct {
		value float64
		want  health.Status
	}{{70, health.OK}, {71, health.Warning}, {90, health.Warning}, {91, health.Failed}} {
		c := health.UsedDiskSpaceCheck{Usage: func(context.Context, string) (float64, error) { return tc.value, nil }}
		r, err := c.Run(t.Context())
		if err != nil || r.Status != tc.want {
			t.Fatalf("usage %g = %+v, %v", tc.value, r, err)
		}
	}
}

func TestPingRetriesRealHTTPAndPreservesMethodAndHeaders(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if r.Method != "POST" || r.Header.Get("X-Probe") != "yes" {
			t.Error("method or header lost")
		}
		if attempts == 1 {
			w.WriteHeader(503)
		} else {
			w.WriteHeader(204)
		}
	}))
	defer server.Close()
	client := newApp(t, func(c *health.Config) {})
	r, err := (health.PingCheck{URL: server.URL, Method: "POST", Attempts: 2, Headers: map[string]string{"X-Probe": "yes"}}).Run(client.Context())
	if err != nil || r.Status != health.OK || attempts != 2 {
		t.Fatalf("ping = %+v, %v, attempts %d", r, err, attempts)
	}
}

func TestReverbSignsAuthenticatedChannelListing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		signature := q.Get("auth_signature")
		q.Del("auth_signature")
		mac := hmac.New(sha256.New, []byte("test-signing-secret"))
		fmt.Fprintf(mac, "GET\n/apps/123/channels\n%s", q.Encode())
		if r.URL.Path != "/apps/123/channels" || !hmac.Equal([]byte(signature), []byte(hex.EncodeToString(mac.Sum(nil)))) {
			t.Error("incorrect signature")
			w.WriteHeader(403)
			return
		}
		fmt.Fprint(w, `{"channels": []}`)
	}))
	defer server.Close()
	client := newApp(t, func(c *health.Config) {})
	r, err := (health.ReverbCheck{URL: server.URL, AppID: "123", Key: "key", Secret: "test-signing-secret"}).Run(client.Context())
	if err != nil || r.Status != health.OK {
		t.Fatalf("reverb = %+v, %v", r, err)
	}
}

// This job has different serialized fields from the package job.
type replacementHeartbeat struct {
	CacheKey string
	Marker   string
}

func (j replacementHeartbeat) Handle(ctx context.Context) error {
	return (health.HeartbeatJob{Key: j.CacheKey}).Handle(ctx)
}

func TestReplacementQueueJobSurvivesSerializationAndExecutes(t *testing.T) {
	client := newApp(t, func(c *health.Config) {
		c.Checks = []health.Registration{health.Register("queue", health.QueueCheck{Queues: []string{"emails"}}), health.Register("schedule", health.ScheduleCheck{})}
		c.JobFactory = func(j health.HeartbeatJob) any { return replacementHeartbeat{CacheKey: j.Key, Marker: "custom"} }
	})
	queued := queuetest.New(client)
	if err := health.DispatchQueueJobs(client.Context()); err != nil {
		t.Fatal(err)
	}
	jobs := queued.Pushed[replacementHeartbeat]()
	if len(jobs) != 1 || jobs[0].Job.Marker != "custom" || jobs[0].Queue != "emails" {
		t.Fatalf("replacement jobs = %+v", jobs)
	}
	client.Attempt(jobs[0].Job).AssertSucceeded()
	if err := health.ScheduleHeartbeat(client.Context()); err != nil {
		t.Fatal(err)
	}
	if !run(t, client).AllChecksOK(true) {
		t.Fatal("replacement heartbeat not read by checks")
	}
	client.Travel(time.Minute + time.Second)
	s := run(t, client)
	if s.CheckResults[0].Status != health.OK || s.CheckResults[1].Status != health.Failed {
		t.Fatalf("heartbeat ages = %+v", s)
	}
}

func TestReplacementHeartbeatRunsOnDatabaseQueueWorker(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{health.New(func(c *health.Config) {
			c.Checks = []health.Registration{health.Register("queue", health.QueueCheck{Queues: []string{"emails"}})}
			c.JobFactory = func(j health.HeartbeatJob) any { return replacementHeartbeat{CacheKey: j.Key, Marker: "worker"} }
		})},
		Migrations: []db.Migration{{Name: "create_queue_tables", Run: queue.CreateTables}},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase, laraveltest.Queue("database"))
	if run(t, client).AllChecksOK(true) {
		t.Fatal("queue must fail before worker processes heartbeat")
	}
	if err := health.DispatchQueueJobs(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("jobs", 1)
	client.Command("queue:work --queue=emails --stop-when-empty").AssertSuccessful()
	client.AssertDatabaseCount("jobs", 0)
	client.AssertDatabaseCount("failed_jobs", 0)
	if !run(t, client).AllChecksOK(true) {
		t.Fatal("worker did not execute registered replacement job")
	}
}

func TestBackupsPreservePHPAnySizePolicyAndAgeBoundary(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	c := health.BackupsCheck{MinimumBytes: 100, YoungestAfter: now.Add(-time.Hour), List: func(context.Context) ([]health.BackupFile, error) {
		return []health.BackupFile{{Path: "new", Size: 1, Modified: now}, {Path: "old", Size: 100, Modified: now.Add(-2 * time.Hour)}}, nil
	}}
	r, err := c.Run(t.Context())
	if err != nil || r.Status != health.OK {
		t.Fatalf("one sufficient backup = %+v, %v", r, err)
	}
	c.YoungestAfter = now
	r, err = c.Run(t.Context())
	if err != nil || r.Status != health.Failed {
		t.Fatalf("equal age boundary = %+v, %v", r, err)
	}
}

func TestAppChecksUseFrameworkSettings(t *testing.T) {
	client := newApp(t, func(c *health.Config) {
		c.Checks = []health.Registration{health.Register("debug", health.DebugModeCheck{}), health.Register("env", health.EnvironmentCheck{}), health.Register("cache", health.CacheCheck{})}
	}, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_DEBUG": "false"}))
	if !run(t, client).AllChecksOK(true) {
		t.Fatal("framework configuration not used")
	}
}

func TestMeilisearchRequiresHealthyStatusAndSuccessfulHTTP(t *testing.T) {
	for _, tc := range []struct {
		body string
		code int
		want health.Status
	}{{`{"status":"available"}`, 200, health.OK}, {`{"status":"running"}`, 200, health.OK}, {`{"status":"broken"}`, 200, health.Failed}, {`{"status":"available"}`, 503, health.Failed}, {`not json`, 200, health.Failed}} {
		t.Run(fmt.Sprintf("%s/%d", tc.body, tc.code), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.code)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			client := newApp(t, func(*health.Config) {})
			r, err := (health.MeilisearchCheck{URL: server.URL}).Run(client.Context())
			if err != nil || r.Status != tc.want {
				t.Fatalf("Meilisearch = %+v, %v", r, err)
			}
		})
	}
}

func TestFlareCountsErrorsAndRejectsMissingCount(t *testing.T) {
	for _, tc := range []struct {
		body      string
		want      health.Status
		wantError bool
	}{{`{"count":500}`, health.OK, false}, {`{"count":501}`, health.Warning, false}, {`{"count":1001}`, health.Failed, false}, {`{}`, "", true}} {
		t.Run(tc.body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/projects/17/error-occurrence-count" || r.URL.Query().Get("api_token") != "test-token" || r.URL.Query().Get("start_date") == "" {
					t.Error("Flare request parameters missing")
				}
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			client := newApp(t, func(*health.Config) {})
			r, err := (health.FlareErrorOccurrenceCountCheck{ProjectID: 17, APIToken: "test-token", BaseURL: server.URL}).Run(client.Context())
			if (err != nil) != tc.wantError || r.Status != tc.want {
				t.Fatalf("Flare = %+v, %v", r, err)
			}
		})
	}
}
