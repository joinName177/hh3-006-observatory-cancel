package domain

import "time"

func NewSubscription(id, operator string, stations []string, now time.Time, ttl time.Duration) (Subscription, error) {
	s := Subscription{ID: id, Operator: CanonicalName(operator), StationIDs: append([]string(nil), stations...), ExpiresAt: now.Add(ttl).UTC(), Revision: 1}
	return s, ValidateSubscription(s, now)
}
func (s Subscription) Active(now time.Time) bool { return now.Before(s.ExpiresAt) }
func (s Subscription) Includes(station string) bool {
	for _, id := range s.StationIDs {
		if id == station {
			return true
		}
	}
	return false
}
func (s Subscription) Clone() Subscription {
	s.StationIDs = append([]string(nil), s.StationIDs...)
	return s
}
func Renew(s Subscription, now time.Time, ttl time.Duration) (Subscription, error) {
	s.ExpiresAt = now.Add(ttl).UTC()
	s.Revision++
	return s, ValidateSubscription(s, now)
}
func SnapshotFor(s Subscription, alerts []Alert, now time.Time) Snapshot {
	return Snapshot{SubscriptionID: s.ID, Alerts: CloneAlerts(AlertsForStations(ActiveAlerts(alerts), s.StationIDs)), GeneratedAt: now.UTC(), Revision: s.Revision}
}
func SnapshotClone(s Snapshot) Snapshot { s.Alerts = CloneAlerts(s.Alerts); return s }
func (s Snapshot) OpenCount() int {
	n := 0
	for _, a := range s.Alerts {
		if a.State.Active() {
			n++
		}
	}
	return n
}
