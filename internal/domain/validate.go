package domain

import (
	"errors"
	"strings"
	"time"
)

var ErrInvalid = errors.New("invalid observatory record")

func ValidateAlert(a Alert) error {
	if a.ID == "" || a.StationID == "" || strings.TrimSpace(a.Title) == "" || !a.Severity.Valid() || a.RaisedAt.IsZero() {
		return ErrInvalid
	}
	return nil
}
func ValidateStation(s Station) error {
	if s.ID == "" || strings.TrimSpace(s.Name) == "" || strings.TrimSpace(s.Zone) == "" {
		return ErrInvalid
	}
	return nil
}
func ValidateSubscription(s Subscription, now time.Time) error {
	if s.ID == "" || strings.TrimSpace(s.Operator) == "" || len(s.StationIDs) == 0 || !s.ExpiresAt.After(now) {
		return ErrInvalid
	}
	for _, id := range s.StationIDs {
		if id == "" {
			return ErrInvalid
		}
	}
	return nil
}
func ValidateEvent(e Event) error {
	if e.ID == "" || e.AlertID == "" || e.Action == "" || e.At.IsZero() {
		return ErrInvalid
	}
	return nil
}
func ValidateHealth(h Health) error {
	if h.StationID == "" || h.CheckedAt.IsZero() {
		return ErrInvalid
	}
	return nil
}
func CanonicalName(s string) string { return strings.Join(strings.Fields(strings.TrimSpace(s)), " ") }
