package health

import (
	"context"
	"crypto/rand"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/redis"
)

type DebugModeCheck struct{ Expected bool }

func (c DebugModeCheck) Run(ctx context.Context) (Result, error) {
	actual := config.From(ctx).App.Debug
	r := Result{Status: OK, ShortSummary: strconv.FormatBool(actual), Meta: map[string]any{"actual": actual, "expected": c.Expected}}
	if actual != c.Expected {
		r.Status = Failed
		r.NotificationMessage = fmt.Sprintf("The debug mode was expected to be `%t`, but actually was `%t`", c.Expected, actual)
	}
	return r, nil
}

type EnvironmentCheck struct{ Expected string }

func (c EnvironmentCheck) Run(ctx context.Context) (Result, error) {
	expected := c.Expected
	if expected == "" {
		expected = "production"
	}
	actual := string(config.From(ctx).App.Env)
	r := Result{Status: OK, ShortSummary: actual, Meta: map[string]any{"actual": actual, "expected": expected}}
	if actual != expected {
		r.Status = Failed
		r.NotificationMessage = fmt.Sprintf("The environment was expected to be `%s`, but actually was `%s`", expected, actual)
	}
	return r, nil
}

type CacheCheck struct{ Store string }

func (c CacheCheck) Run(ctx context.Context) (Result, error) {
	store := cacheFor(ctx, c.Store)
	value := rand.Text()
	key := "health:probe:" + value
	r := Result{Status: Failed, Meta: map[string]any{"driver": c.Store}}
	if err := store.Put(ctx, key, value, 10*time.Second); err != nil {
		r.NotificationMessage = "Could not write an application cache value."
		return r, nil
	}
	actual, found, err := store.Get[string](ctx, key)
	cleanup := store.Forget(ctx, key)
	if err != nil || cleanup != nil || !found || actual != value {
		r.NotificationMessage = "Could not set or retrieve an application cache value."
		return r, nil
	}
	r.Status = OK
	return r, nil
}

type DatabaseCheck struct{ Connection string }

func (c DatabaseCheck) Run(ctx context.Context) (Result, error) {
	if c.Connection != "" {
		ctx = db.Connection(ctx, c.Connection)
	}
	r := Result{Status: OK, Meta: map[string]any{"connection_name": c.Connection}}
	_, err := db.From(ctx).SelectOne[int](ctx, "SELECT 1")
	if err != nil {
		r.Status = Failed
		r.NotificationMessage = "Could not connect to the database."
	}
	return r, nil
}

type RedisCheck struct{ Connection string }

func (c RedisCheck) Run(ctx context.Context) (Result, error) {
	name := c.Connection
	if name == "" {
		name = "default"
	}
	client, err := redis.Manager(ctx).Client(name)
	r := Result{Status: Failed, Meta: map[string]any{"connection_name": name}, NotificationMessage: "Could not connect to Redis."}
	if err != nil {
		return r, nil
	}
	if err := client.Ping(ctx).Err(); err != nil {
		return r, nil
	}
	r.Status, r.NotificationMessage = OK, ""
	return r, nil
}

type RedisMemoryUsageCheck struct {
	Connection               string
	WarnAboveMB, FailAboveMB float64
}

func (c RedisMemoryUsageCheck) Run(ctx context.Context) (Result, error) {
	name := c.Connection
	if name == "" {
		name = "default"
	}
	client, err := redis.Manager(ctx).Client(name)
	if err != nil {
		return Result{}, err
	}
	info, err := client.Info(ctx, "memory").Result()
	if err != nil {
		return Result{}, err
	}
	for _, line := range strings.Split(info, "\n") {
		if value, ok := strings.CutPrefix(line, "used_memory:"); ok {
			bytes, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			if err != nil {
				return Result{}, err
			}
			mb := math.Round(bytes/1024/1024*100) / 100
			fail := c.FailAboveMB
			if fail == 0 {
				fail = 500
			}
			r := Result{Status: OK, ShortSummary: fmt.Sprintf("%g MB used", mb), Meta: map[string]any{"connection_name": name, "memory_usage": mb}}
			if mb >= fail {
				r.Status = Failed
			} else if c.WarnAboveMB > 0 && mb >= c.WarnAboveMB {
				r.Status = Warning
			}
			if r.Status != OK {
				r.NotificationMessage = "Redis memory usage is " + r.ShortSummary
			}
			return r, nil
		}
	}
	return Result{}, fmt.Errorf("health: Redis INFO did not contain used_memory")
}

type PingCheck struct {
	URL, Method, FailureMessage string
	Timeout                     time.Duration
	Attempts                    int
	Headers                     map[string]string
}

func (c PingCheck) Run(ctx context.Context) (Result, error) {
	if c.URL == "" {
		return Result{Status: Failed, ShortSummary: "URL is not set"}, nil
	}
	method := c.Method
	if method == "" {
		method = "GET"
	}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = time.Second
	}
	attempts := c.Attempts
	if attempts <= 0 {
		attempts = 1
	}
	for range attempts {
		res, err := httpclient.Timeout(timeout).Headers(c.Headers).Send(ctx, method, c.URL)
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		if err == nil && res.Successful() {
			return Result{Status: OK, ShortSummary: "Reachable"}, nil
		}
	}
	message := c.FailureMessage
	if message == "" {
		message = "Pinging " + c.URL + " failed."
	}
	return Result{Status: Failed, ShortSummary: "Unreachable", NotificationMessage: message}, nil
}

type MeilisearchCheck struct {
	URL, Token string
	Timeout    time.Duration
}

func (c MeilisearchCheck) Run(ctx context.Context) (Result, error) {
	url := c.URL
	if url == "" {
		url = "http://127.0.0.1:7700/health"
	}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = time.Second
	}
	client := httpclient.Timeout(timeout).AcceptJSON()
	if c.Token != "" {
		client = client.Token(c.Token)
	}
	res, err := client.Get(ctx, url)
	if err != nil {
		return Result{Status: Failed, ShortSummary: "Unreachable", NotificationMessage: "Could not reach Meilisearch."}, nil
	}
	body, err := res.JSON[struct {
		Status string `json:"status"`
	}]()
	if err != nil || !res.Successful() || (body.Status != "available" && body.Status != "running") {
		return Result{Status: Failed, ShortSummary: "Invalid response", NotificationMessage: "Meilisearch did not report an available or running status."}, nil
	}
	return Result{Status: OK, ShortSummary: body.Status}, nil
}

// ThresholdCheck adapts service metrics without fixing their source or transport.
// Inclusive matches database-size and Redis-memory boundaries in the PHP package.
type ThresholdCheck struct {
	Measure   func(context.Context) (float64, error)
	WarnAbove *float64
	FailAbove float64
	Inclusive bool
	Unit      string
}

func (c ThresholdCheck) Run(ctx context.Context) (Result, error) {
	value, err := c.Measure(ctx)
	if err != nil {
		return Result{}, err
	}
	r := Result{Status: OK, ShortSummary: fmt.Sprintf("%g%s", value, c.Unit), Meta: map[string]any{"value": value}}
	above := func(limit float64) bool { return value > limit || (c.Inclusive && value == limit) }
	if above(c.FailAbove) {
		r.Status = Failed
	} else if c.WarnAbove != nil && above(*c.WarnAbove) {
		r.Status = Warning
	}
	if r.Status != OK {
		r.NotificationMessage = "Threshold exceeded: " + r.ShortSummary
	}
	return r, nil
}
