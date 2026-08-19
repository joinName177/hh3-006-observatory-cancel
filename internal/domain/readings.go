package domain

import "time"

type Reading struct {
	ID         string    `json:"id"`
	StationID  string    `json:"station_id"`
	Metric     string    `json:"metric"`
	Value      float64   `json:"value"`
	Unit       string    `json:"unit"`
	ObservedAt time.Time `json:"observed_at"`
}

func NewReading(id, station, metric, unit string, value float64, now time.Time) (Reading, error) {
	r := Reading{ID: id, StationID: station, Metric: CanonicalName(metric), Unit: CanonicalName(unit), Value: value, ObservedAt: now.UTC()}
	return r, ValidateReading(r)
}
func ValidateReading(r Reading) error {
	if r.ID == "" || r.StationID == "" || r.Metric == "" || r.Unit == "" || r.ObservedAt.IsZero() {
		return ErrInvalid
	}
	return nil
}
func LatestReading(items []Reading, station, metric string) (Reading, bool) {
	var best Reading
	found := false
	for _, r := range items {
		if r.StationID == station && r.Metric == metric && (!found || r.ObservedAt.After(best.ObservedAt)) {
			best = r
			found = true
		}
	}
	return best, found
}
func ReadingsSince(items []Reading, station string, since time.Time) []Reading {
	out := make([]Reading, 0)
	for _, r := range items {
		if r.StationID == station && !r.ObservedAt.Before(since) {
			out = append(out, r)
		}
	}
	return out
}
