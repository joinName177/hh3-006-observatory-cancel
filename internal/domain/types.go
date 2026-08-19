package domain

import "time"

type Severity string

const (
	Info     Severity = "info"
	Warning  Severity = "warning"
	Critical Severity = "critical"
)

func (s Severity) Valid() bool { return s == Info || s == Warning || s == Critical }
func (s Severity) Rank() int {
	if s == Critical {
		return 3
	}
	if s == Warning {
		return 2
	}
	return 1
}

type State string

const (
	Open         State = "open"
	Acknowledged State = "acknowledged"
	Closed       State = "closed"
)

func (s State) Active() bool { return s == Open || s == Acknowledged }

type Alert struct {
	ID        string    `json:"id"`
	StationID string    `json:"station_id"`
	Title     string    `json:"title"`
	Severity  Severity  `json:"severity"`
	State     State     `json:"state"`
	RaisedAt  time.Time `json:"raised_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Owner     string    `json:"owner,omitempty"`
}
type Station struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Zone      string    `json:"zone"`
	Enabled   bool      `json:"enabled"`
	UpdatedAt time.Time `json:"updated_at"`
}
type Subscription struct {
	ID         string    `json:"id"`
	Operator   string    `json:"operator"`
	StationIDs []string  `json:"station_ids"`
	ExpiresAt  time.Time `json:"expires_at"`
	Revision   int64     `json:"revision"`
}
type Snapshot struct {
	SubscriptionID string    `json:"subscription_id"`
	Alerts         []Alert   `json:"alerts"`
	GeneratedAt    time.Time `json:"generated_at"`
	Revision       int64     `json:"revision"`
}
type Event struct {
	ID      string    `json:"id"`
	AlertID string    `json:"alert_id"`
	Action  string    `json:"action"`
	Actor   string    `json:"actor"`
	At      time.Time `json:"at"`
}
type Health struct {
	StationID string    `json:"station_id"`
	Online    bool      `json:"online"`
	CheckedAt time.Time `json:"checked_at"`
	Detail    string    `json:"detail"`
}
