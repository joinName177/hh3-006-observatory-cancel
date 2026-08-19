package domain

import "time"

type Shift struct {
	ID         string    `json:"id"`
	OperatorID string    `json:"operator_id"`
	Zone       string    `json:"zone"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
	Handoff    string    `json:"handoff"`
}

func NewShift(id, operatorID, zone string, starts, ends time.Time) (Shift, error) {
	value := Shift{ID: id, OperatorID: operatorID, Zone: zone, StartsAt: starts.UTC(), EndsAt: ends.UTC()}
	return value, ValidateShift(value)
}
func ValidateShift(value Shift) error {
	if value.ID == "" || value.OperatorID == "" || value.Zone == "" || !value.EndsAt.After(value.StartsAt) {
		return ErrInvalid
	}
	return nil
}
func (value Shift) Active(now time.Time) bool {
	return !now.Before(value.StartsAt) && now.Before(value.EndsAt)
}
func (value Shift) Overlaps(other Shift) bool {
	return value.Zone == other.Zone && value.StartsAt.Before(other.EndsAt) && other.StartsAt.Before(value.EndsAt)
}
func ActiveShift(items []Shift, operator, zone string, now time.Time) (Shift, bool) {
	for _, item := range items {
		if item.OperatorID == operator && item.Zone == zone && item.Active(now) {
			return item, true
		}
	}
	return Shift{}, false
}
func ShiftsForZone(items []Shift, zone string, from, to time.Time) []Shift {
	out := make([]Shift, 0)
	for _, item := range items {
		if item.Zone == zone && item.StartsAt.Before(to) && item.EndsAt.After(from) {
			out = append(out, item)
		}
	}
	return out
}
