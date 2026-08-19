package storage

import (
	"context"
	"encoding/json"
	"github.com/joinName177/hh3-006-observatory-cancel/internal/domain"
	"os"
	"path/filepath"
	"sync"
)

type JSONStore struct {
	path string
	mu   sync.Mutex
}

func NewJSON(path string) *JSONStore { return &JSONStore{path: path} }
func (s *JSONStore) Load(ctx context.Context) (State, error) {
	if err := ctx.Err(); err != nil {
		return State{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return State{}, nil
	}
	if err != nil {
		return State{}, err
	}
	var state State
	return state, json.Unmarshal(b, &state)
}
func (s *JSONStore) Save(ctx context.Context, state State) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.save(ctx, state)
}
func (s *JSONStore) SaveSnapshot(ctx context.Context, snap domain.Snapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	state, err := s.load()
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	replaced := false
	for i := range state.Snapshots {
		if state.Snapshots[i].SubscriptionID == snap.SubscriptionID {
			state.Snapshots[i] = domain.SnapshotClone(snap)
			replaced = true
		}
	}
	if !replaced {
		state.Snapshots = append(state.Snapshots, domain.SnapshotClone(snap))
	}
	return s.save(ctx, state)
}
func (s *JSONStore) load() (State, error) {
	b, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return State{}, nil
	}
	if err != nil {
		return State{}, err
	}
	var state State
	return state, json.Unmarshal(b, &state)
}
func (s *JSONStore) save(ctx context.Context, state State) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err = os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
