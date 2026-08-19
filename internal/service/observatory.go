package service

import (
	"context"
	"errors"
	"github.com/joinName177/hh3-006-observatory-cancel/internal/domain"
	"github.com/joinName177/hh3-006-observatory-cancel/internal/storage"
	"time"
)

var ErrNotFound = errors.New("record not found")

type Observatory struct {
	store storage.Store
	now   func() time.Time
}

func New(store storage.Store) *Observatory { return &Observatory{store: store, now: time.Now} }
func (o *Observatory) CreateSubscription(ctx context.Context, id, operator string, stations []string, ttl time.Duration) (domain.Subscription, error) {
	s, err := domain.NewSubscription(id, operator, stations, o.now(), ttl)
	if err != nil {
		return domain.Subscription{}, err
	}
	state, err := o.store.Load(ctx)
	if err != nil {
		return domain.Subscription{}, err
	}
	state.Subscriptions = append(state.Subscriptions, s)
	return s, o.store.Save(ctx, state)
}
func (o *Observatory) Raise(ctx context.Context, id, station, title string, sev domain.Severity) (domain.Alert, error) {
	a, err := domain.Raised(id, station, title, sev, o.now())
	if err != nil {
		return domain.Alert{}, err
	}
	state, err := o.store.Load(ctx)
	if err != nil {
		return domain.Alert{}, err
	}
	state.Alerts = append(state.Alerts, a)
	return a, o.store.Save(ctx, state)
}
func (o *Observatory) Refresh(ctx context.Context, subscriptionID string) (domain.Snapshot, error) {
	state, err := o.store.Load(ctx)
	if err != nil {
		return domain.Snapshot{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.Snapshot{}, err
	}
	for _, s := range state.Subscriptions {
		if s.ID == subscriptionID {
			if !s.Active(o.now()) {
				return domain.Snapshot{}, ErrNotFound
			}
			snap := domain.SnapshotFor(s, state.Alerts, o.now())
			if err := ctx.Err(); err != nil {
				return domain.Snapshot{}, err
			}
			if err := o.store.SaveSnapshot(ctx, snap); err != nil {
				return domain.Snapshot{}, err
			}
			return snap, nil
		}
	}
	return domain.Snapshot{}, ErrNotFound
}
func (o *Observatory) Snapshot(ctx context.Context, id string) (domain.Snapshot, error) {
	state, err := o.store.Load(ctx)
	if err != nil {
		return domain.Snapshot{}, err
	}
	for _, s := range state.Snapshots {
		if s.SubscriptionID == id {
			return domain.SnapshotClone(s), nil
		}
	}
	return domain.Snapshot{}, ErrNotFound
}
