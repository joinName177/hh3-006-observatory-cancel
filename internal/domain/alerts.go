package domain

import (
	"sort"
	"time"
)

func CloneAlerts(items []Alert) []Alert { return append([]Alert(nil), items...) }
func SortAlerts(items []Alert) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Severity.Rank() != items[j].Severity.Rank() {
			return items[i].Severity.Rank() > items[j].Severity.Rank()
		}
		return items[i].RaisedAt.After(items[j].RaisedAt)
	})
}
func ActiveAlerts(items []Alert) []Alert {
	out := make([]Alert, 0, len(items))
	for _, a := range items {
		if a.State.Active() {
			out = append(out, a)
		}
	}
	SortAlerts(out)
	return out
}
func AlertsForStations(items []Alert, stations []string) []Alert {
	allowed := map[string]bool{}
	for _, id := range stations {
		allowed[id] = true
	}
	out := make([]Alert, 0)
	for _, a := range items {
		if allowed[a.StationID] {
			out = append(out, a)
		}
	}
	SortAlerts(out)
	return out
}
func Acknowledge(a Alert, actor string, now time.Time) (Alert, error) {
	if !a.State.Active() || CanonicalName(actor) == "" {
		return Alert{}, ErrInvalid
	}
	a.State = Acknowledged
	a.Owner = CanonicalName(actor)
	a.UpdatedAt = now.UTC()
	return a, nil
}
func Close(a Alert, now time.Time) (Alert, error) {
	if !a.State.Active() {
		return Alert{}, ErrInvalid
	}
	a.State = Closed
	a.UpdatedAt = now.UTC()
	return a, nil
}
func Raised(id, station, title string, sev Severity, now time.Time) (Alert, error) {
	a := Alert{ID: id, StationID: station, Title: CanonicalName(title), Severity: sev, State: Open, RaisedAt: now.UTC(), UpdatedAt: now.UTC()}
	return a, ValidateAlert(a)
}
