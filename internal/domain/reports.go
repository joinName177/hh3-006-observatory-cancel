package domain

import "time"

type Report struct {
	ID              string    `json:"id"`
	Zone            string    `json:"zone"`
	From            time.Time `json:"from"`
	To              time.Time `json:"to"`
	GeneratedAt     time.Time `json:"generated_at"`
	OpenAlerts      int       `json:"open_alerts"`
	CriticalAlerts  int       `json:"critical_alerts"`
	OfflineStations int       `json:"offline_stations"`
}

func NewReport(id, zone string, from, to, now time.Time, metrics Metrics) (Report, error) {
	r := Report{ID: id, Zone: zone, From: from.UTC(), To: to.UTC(), GeneratedAt: now.UTC(), OpenAlerts: metrics.Open, CriticalAlerts: metrics.Critical, OfflineStations: metrics.Offline}
	if r.ID == "" || r.Zone == "" || !r.To.After(r.From) {
		return Report{}, ErrInvalid
	}
	return r, nil
}
func (r Report) Attention() bool         { return r.CriticalAlerts > 0 || r.OfflineStations > 0 }
func (r Report) Duration() time.Duration { return r.To.Sub(r.From) }
func ReportsForZone(items []Report, zone string) []Report {
	out := make([]Report, 0)
	for _, r := range items {
		if r.Zone == zone {
			out = append(out, r)
		}
	}
	return out
}
func LatestReport(items []Report, zone string) (Report, bool) {
	var latest Report
	ok := false
	for _, r := range items {
		if r.Zone == zone && (!ok || r.GeneratedAt.After(latest.GeneratedAt)) {
			latest = r
			ok = true
		}
	}
	return latest, ok
}
