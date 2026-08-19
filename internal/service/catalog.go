package service

import (
	"context"
	"github.com/joinName177/hh3-006-observatory-cancel/internal/domain"
)

func (o *Observatory) RegisterStation(ctx context.Context, station domain.Station) error {
	if err := domain.ValidateStation(station); err != nil {
		return err
	}
	state, err := o.store.Load(ctx)
	if err != nil {
		return err
	}
	for i := range state.Stations {
		if state.Stations[i].ID == station.ID {
			state.Stations[i] = station
			return o.store.Save(ctx, state)
		}
	}
	state.Stations = append(state.Stations, station)
	return o.store.Save(ctx, state)
}
func (o *Observatory) Stations(ctx context.Context) ([]domain.Station, error) {
	state, err := o.store.Load(ctx)
	if err != nil {
		return nil, err
	}
	return append([]domain.Station(nil), state.Stations...), nil
}
func (o *Observatory) RegisterRule(ctx context.Context, rule domain.Rule) error {
	if err := domain.ValidateRule(rule); err != nil {
		return err
	}
	state, err := o.store.Load(ctx)
	if err != nil {
		return err
	}
	state.Rules = append(state.Rules, rule)
	return o.store.Save(ctx, state)
}
func (o *Observatory) Rules(ctx context.Context, station string) ([]domain.Rule, error) {
	state, err := o.store.Load(ctx)
	if err != nil {
		return nil, err
	}
	return domain.RulesForStation(state.Rules, station), nil
}
