package health

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/storage"
)

// ResultStore is also the model replacement boundary. A replacement owns both
// writes and reads, so endpoints cannot accidentally query the default model.
type ResultStore interface {
	Save(context.Context, Snapshot) error
	Latest(context.Context) (*Snapshot, error)
}

type MemoryStore struct {
	mu   sync.RWMutex
	data []byte
}

func (s *MemoryStore) Save(ctx context.Context, snapshot Snapshot) error {
	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = data
	return nil
}
func (s *MemoryStore) Latest(ctx context.Context) (*Snapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.data) == 0 {
		return nil, nil
	}
	var snapshot Snapshot
	if err := json.Unmarshal(s.data, &snapshot); err != nil {
		return nil, err
	}
	return &snapshot, nil
}

type CacheStore struct{ Store, Key string }

func (s CacheStore) key() string {
	if s.Key != "" {
		return s.Key
	}
	return "health:results"
}
func (s CacheStore) Save(ctx context.Context, snapshot Snapshot) error {
	return cacheFor(ctx, s.Store).Put(ctx, s.key(), snapshot, 365*24*time.Hour)
}
func (s CacheStore) Latest(ctx context.Context) (*Snapshot, error) {
	snapshot, found, err := cacheFor(ctx, s.Store).Get[Snapshot](ctx, s.key())
	if !found || err != nil {
		return nil, err
	}
	return &snapshot, nil
}

// JSONFileStore uses any Laravel filesystem disk, including application drivers.
type JSONFileStore struct{ Disk, Path string }

func (s JSONFileStore) Save(ctx context.Context, snapshot Snapshot) error {
	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	return storage.Use(s.Disk).Put(ctx, s.Path, data)
}
func (s JSONFileStore) Latest(ctx context.Context) (*Snapshot, error) {
	disk := storage.Use(s.Disk)
	exists, err := disk.Exists(ctx, s.Path)
	if !exists || err != nil {
		return nil, err
	}
	data, err := disk.Get(ctx, s.Path)
	if err != nil {
		return nil, err
	}
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return nil, err
	}
	return &snapshot, nil
}

// HistoryItem keeps each completed run atomically in one row.
type HistoryItem struct {
	ID        int64     `json:"id"`
	Results   string    `json:"results"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (HistoryItem) TableName() string { return "health_check_result_history_items" }

func CreateHistoryTable(ctx context.Context) error {
	return schema.Create(ctx, HistoryItem{}.TableName(), func(table *schema.Blueprint) {
		table.ID()
		table.Text("results")
		table.Timestamps()
		table.Index("created_at")
	})
}

// ModelStore uses application model types without requiring embedding or inheritance.
// Encode and Decode adapt the application's own model fields.
type ModelStore[T any] struct {
	Connection  string
	KeepHistory time.Duration
	Encode      func(Snapshot) (T, error)
	Decode      func(T) (Snapshot, error)
}

func DatabaseStore(connection string) ModelStore[HistoryItem] {
	return ModelStore[HistoryItem]{Connection: connection, KeepHistory: 5 * 24 * time.Hour,
		Encode: func(s Snapshot) (HistoryItem, error) {
			data, err := json.Marshal(s)
			return HistoryItem{Results: string(data)}, err
		},
		Decode: func(item HistoryItem) (Snapshot, error) {
			var s Snapshot
			err := json.Unmarshal([]byte(item.Results), &s)
			return s, err
		},
	}
}

func (s ModelStore[T]) Save(ctx context.Context, snapshot Snapshot) error {
	if s.Encode == nil {
		return errors.New("health: model store requires Encode")
	}
	if s.Connection != "" {
		ctx = db.Connection(ctx, s.Connection)
	}
	item, err := s.Encode(snapshot)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &item); err != nil {
			return err
		}
		if s.KeepHistory > 0 {
			_, err := model.Query[T]().WhereLt("created_at", date.Now(ctx).Add(-s.KeepHistory)).Delete(ctx)
			return err
		}
		return nil
	})
}
func (s ModelStore[T]) Latest(ctx context.Context) (*Snapshot, error) {
	if s.Decode == nil {
		return nil, errors.New("health: model store requires Decode")
	}
	if s.Connection != "" {
		ctx = db.Connection(ctx, s.Connection)
	}
	item, err := model.Query[T]().OrderByDesc("id").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	snapshot, err := s.Decode(item)
	return &snapshot, err
}
