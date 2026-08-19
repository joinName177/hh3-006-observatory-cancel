package service

import (
	"context"
	"github.com/joinName177/hh3-006-observatory-cancel/internal/domain"
	"github.com/joinName177/hh3-006-observatory-cancel/internal/storage"
	"path/filepath"
	"testing"
	"time"
)

type cancelAfterLoadStore struct {
	inner  storage.Store
	cancel context.CancelFunc
}

func (s cancelAfterLoadStore) Load(ctx context.Context) (storage.State, error) {
	state, err := s.inner.Load(ctx)
	s.cancel()
	return state, err
}
func (s cancelAfterLoadStore) Save(ctx context.Context, state storage.State) error {
	return s.inner.Save(ctx, state)
}
func (s cancelAfterLoadStore) SaveSnapshot(ctx context.Context, snapshot domain.Snapshot) error {
	return s.inner.SaveSnapshot(ctx, snapshot)
}

func TestBug06_CancelledRefreshDoesNotPersistSnapshot(t *testing.T) {
	ctx := context.Background()
	o := New(storage.NewJSON(filepath.Join(t.TempDir(), "state.json")))
	o.now = func() time.Time { return time.Date(2026, 8, 19, 1, 0, 0, 0, time.UTC) }
	if _, err := o.CreateSubscription(ctx, "sub-1", "Lin", []string{"station-a"}, time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := o.Raise(ctx, "alert-1", "station-a", "风机温度过高", domain.Critical); err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	o.store = cancelAfterLoadStore{inner: o.store, cancel: cancel}
	if _, err := o.Refresh(cancelled, "sub-1"); err == nil {
		t.Fatal("cancelled refresh must return context error")
	}
	if _, err := o.Snapshot(ctx, "sub-1"); err == nil {
		t.Fatal("cancelled refresh must not persist dashboard snapshot")
	}
}
func TestPersistenceReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	o := New(storage.NewJSON(path))
	if _, err := o.CreateSubscription(context.Background(), "s", "A", []string{"x"}, time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.NewJSON(path).Load(context.Background()); err != nil {
		t.Fatal(err)
	}
}
