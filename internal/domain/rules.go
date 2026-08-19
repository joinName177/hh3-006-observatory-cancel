package domain

import (
	"strings"
	"time"
)

type Rule struct {
	ID        string    `json:"id"`
	StationID string    `json:"station_id"`
	Metric    string    `json:"metric"`
	Threshold float64   `json:"threshold"`
	Severity  Severity  `json:"severity"`
	Enabled   bool      `json:"enabled"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewRule(id, station, metric string, threshold float64, severity Severity, now time.Time) (Rule, error) {
	r := Rule{ID: id, StationID: station, Metric: strings.TrimSpace(metric), Threshold: threshold, Severity: severity, Enabled: true, UpdatedAt: now.UTC()}
	return r, ValidateRule(r)
}
func ValidateRule(r Rule) error {
	if r.ID == "" || r.StationID == "" || r.Metric == "" || r.Threshold <= 0 || !r.Severity.Valid() || r.UpdatedAt.IsZero() {
		return ErrInvalid
	}
	return nil
}
func (r Rule) Triggered(value float64) bool { return r.Enabled && value >= r.Threshold }
func (r *Rule) Disable(now time.Time)       { r.Enabled = false; r.UpdatedAt = now.UTC() }
func (r *Rule) Enable(now time.Time)        { r.Enabled = true; r.UpdatedAt = now.UTC() }
func RulesForStation(items []Rule, station string) []Rule {
	out := make([]Rule, 0)
	for _, r := range items {
		if r.StationID == station {
			out = append(out, r)
		}
	}
	return out
}
