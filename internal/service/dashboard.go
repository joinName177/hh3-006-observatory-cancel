package service

import (
	"context"
	"github.com/joinName177/hh3-006-observatory-cancel/internal/domain"
)

func (o *Observatory) Dashboard(ctx context.Context) (domain.Dashboard, error) {
	state, err := o.store.Load(ctx)
	if err != nil {
		return domain.Dashboard{}, err
	}
	return domain.BuildDashboard(state.Alerts, state.Stations, state.Health, state.Silences, o.now()), nil
}
func (o *Observatory) CreateSilence(ctx context.Context, silence domain.Silence) error {
	if err := domain.ValidateSilence(silence); err != nil {
		return err
	}
	state, err := o.store.Load(ctx)
	if err != nil {
		return err
	}
	state.Silences = append(state.Silences, silence)
	return o.store.Save(ctx, state)
}
func (o *Observatory) AddHealth(ctx context.Context, health domain.Health) error {
	if err := domain.ValidateHealth(health); err != nil {
		return err
	}
	state, err := o.store.Load(ctx)
	if err != nil {
		return err
	}
	state.Health = append(state.Health, health)
	return o.store.Save(ctx, state)
}
