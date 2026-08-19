package domain

import "time"

type Silence struct {
	ID        string    `json:"id"`
	StationID string    `json:"station_id"`
	Reason    string    `json:"reason"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	CreatedBy string    `json:"created_by"`
}

func NewSilence(id, station, reason, creator string, from, to time.Time) (Silence, error) {
	s := Silence{ID: id, StationID: station, Reason: CanonicalName(reason), CreatedBy: CanonicalName(creator), StartsAt: from.UTC(), EndsAt: to.UTC()}
	return s, ValidateSilence(s)
}
func ValidateSilence(s Silence) error {
	if s.ID == "" || s.StationID == "" || s.Reason == "" || s.CreatedBy == "" || !s.EndsAt.After(s.StartsAt) {
		return ErrInvalid
	}
	return nil
}
func (s Silence) Active(now time.Time) bool { return !now.Before(s.StartsAt) && now.Before(s.EndsAt) }
func Silenced(items []Silence, station string, now time.Time) bool {
	for _, s := range items {
		if s.StationID == station && s.Active(now) {
			return true
		}
	}
	return false
}
func CurrentSilences(items []Silence, now time.Time) []Silence {
	out := make([]Silence, 0)
	for _, s := range items {
		if s.Active(now) {
			out = append(out, s)
		}
	}
	return out
}
