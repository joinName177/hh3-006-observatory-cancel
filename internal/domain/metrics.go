package domain

type Metrics struct {
	Open     int
	Critical int
	Warning  int
	Stations int
	Offline  int
}

func Summarize(alerts []Alert, stations []Station, health []Health) Metrics {
	m := Metrics{Stations: len(stations)}
	for _, a := range alerts {
		if a.State.Active() {
			m.Open++
			if a.Severity == Critical {
				m.Critical++
			}
			if a.Severity == Warning {
				m.Warning++
			}
		}
	}
	for _, h := range health {
		if !h.Online {
			m.Offline++
		}
	}
	return m
}
func (m Metrics) Attention() bool { return m.Critical > 0 || m.Offline > 0 }
func (m Metrics) Quiet() bool     { return m.Open == 0 && m.Offline == 0 }
func (m Metrics) Score() int      { return m.Critical*10 + m.Warning*3 + m.Offline*5 }
