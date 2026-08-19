package storage

import (
	"context"
	"github.com/joinName177/hh3-006-observatory-cancel/internal/domain"
)

type Store interface {
	Load(context.Context) (State, error)
	Save(context.Context, State) error
	SaveSnapshot(context.Context, domain.Snapshot) error
}
type State struct {
	Alerts        []domain.Alert        `json:"alerts"`
	Stations      []domain.Station      `json:"stations"`
	Subscriptions []domain.Subscription `json:"subscriptions"`
	Events        []domain.Event        `json:"events"`
	Health        []domain.Health       `json:"health"`
	Rules         []domain.Rule         `json:"rules"`
	Silences      []domain.Silence      `json:"silences"`
	Snapshots     []domain.Snapshot     `json:"snapshots"`
}

func (s State) Clone() State {
	s.Alerts = domain.CloneAlerts(s.Alerts)
	s.Stations = append([]domain.Station(nil), s.Stations...)
	s.Subscriptions = append([]domain.Subscription(nil), s.Subscriptions...)
	s.Events = append([]domain.Event(nil), s.Events...)
	s.Health = append([]domain.Health(nil), s.Health...)
	s.Rules = append([]domain.Rule(nil), s.Rules...)
	s.Silences = append([]domain.Silence(nil), s.Silences...)
	s.Snapshots = append([]domain.Snapshot(nil), s.Snapshots...)
	return s
}
