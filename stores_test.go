package health_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	health "github.com/spatie/laravel-health-go"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"
)

type customHistory struct {
	ID        int64     `json:"id"`
	Payload   string    `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (customHistory) TableName() string { return "custom_history" }

func TestCustomHistoryModelIsUsedForWritesReadsAndPruning(t *testing.T) {
	store := health.ModelStore[customHistory]{KeepHistory: time.Hour,
		Encode: func(s health.Snapshot) (customHistory, error) {
			data, err := json.Marshal(s)
			return customHistory{Payload: string(data)}, err
		},
		Decode: func(m customHistory) (health.Snapshot, error) {
			var s health.Snapshot
			err := json.Unmarshal([]byte(m.Payload), &s)
			return s, err
		},
	}
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{health.New(func(c *health.Config) {
			c.Stores = []health.ResultStore{store}
			c.Checks = []health.Registration{health.Register("custom", probe(health.OK))}
		})},
		Migrations: []db.Migration{{Name: "create_custom_history", Run: func(ctx context.Context) error {
			return schema.Create(ctx, "custom_history", func(t *schema.Blueprint) { t.ID(); t.Text("payload"); t.Timestamps() })
		}}},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	client.Freeze()
	run(t, client)
	client.Travel(2 * time.Hour)
	run(t, client)
	client.AssertDatabaseCount("custom_history", 1)
	latest, err := health.From(client.Context()).Latest(client.Context())
	if err != nil || latest.CheckResults[0].Name != "custom" {
		t.Fatalf("custom model read = %+v, %v", latest, err)
	}
}

func TestStoresRoundTripAndDoNotAliasInput(t *testing.T) {
	client := newApp(t, func(c *health.Config) {}, laraveltest.FakeDisk("local"))
	for _, store := range []health.ResultStore{&health.MemoryStore{}, health.CacheStore{}, health.JSONFileStore{Disk: "local", Path: "health.json"}} {
		t.Run(fmt.Sprintf("%T", store), func(t *testing.T) {
			s := health.Snapshot{FinishedAt: 123, CheckResults: []health.Result{{Name: "one", Status: health.Failed, Meta: map[string]any{"count": 7}}}}
			if err := store.Save(client.Context(), s); err != nil {
				t.Fatal(err)
			}
			s.CheckResults[0].Name = "mutated"
			latest, err := store.Latest(client.Context())
			if err != nil || latest.FinishedAt != 123 || latest.CheckResults[0].Name != "one" {
				t.Fatalf("round trip = %+v, %v", latest, err)
			}
		})
	}
}

func TestDatabaseStoreMigrationAndDefaultRetention(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{health.New(func(c *health.Config) {
			c.Stores = []health.ResultStore{health.DatabaseStore("")}
			c.Checks = []health.Registration{health.Register("database", health.DatabaseCheck{})}
		})},
		Migrations: []db.Migration{{Name: "create_health_history", Run: health.CreateHistoryTable}},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	client.Freeze()
	if !run(t, client).AllChecksOK(true) {
		t.Fatal("database connectivity failed")
	}
	client.Travel(5 * 24 * time.Hour)
	run(t, client)
	client.AssertDatabaseCount("health_check_result_history_items", 2)
	client.Travel(time.Second)
	run(t, client)
	client.AssertDatabaseCount("health_check_result_history_items", 2)
	latest, err := health.From(client.Context()).Latest(client.Context())
	if err != nil || latest == nil || latest.CheckResults[0].Name != "database" {
		t.Fatalf("database history = %+v, %v", latest, err)
	}
}
