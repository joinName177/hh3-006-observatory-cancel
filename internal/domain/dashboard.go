package domain

import "time"

type Dashboard struct {
	GeneratedAt    time.Time `json:"generated_at"`
	Metrics        Metrics   `json:"metrics"`
	Alerts         []Alert   `json:"alerts"`
	Stations       []Station `json:"stations"`
	Health         []Health  `json:"health"`
	ActiveSilences []Silence `json:"active_silences"`
}

func BuildDashboard(alerts []Alert, stations []Station, health []Health, silences []Silence, now time.Time) Dashboard {
	return Dashboard{GeneratedAt: now.UTC(), Metrics: Summarize(alerts, stations, health), Alerts: ActiveAlerts(alerts), Stations: append([]Station(nil), stations...), Health: append([]Health(nil), health...), ActiveSilences: CurrentSilences(silences, now)}
}
func (d Dashboard) Critical() []Alert {
	out := make([]Alert, 0)
	for _, a := range d.Alerts {
		if a.Severity == Critical {
			out = append(out, a)
		}
	}
	return out
}
func (d Dashboard) Offline() []Health {
	out := make([]Health, 0)
	for _, h := range d.Health {
		if !h.Online {
			out = append(out, h)
		}
	}
	return out
}
func (d Dashboard) Quiet() bool { return d.Metrics.Quiet() }
