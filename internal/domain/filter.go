package domain

type Filter struct {
	StationID     string
	State         State
	Minimum       Severity
	IncludeClosed bool
}

func (f Filter) Match(a Alert) bool {
	if f.StationID != "" && a.StationID != f.StationID {
		return false
	}
	if f.State != "" && a.State != f.State {
		return false
	}
	if !f.IncludeClosed && a.State == Closed {
		return false
	}
	return a.Severity.Rank() >= f.Minimum.Rank()
}
func Filtered(items []Alert, f Filter) []Alert {
	out := make([]Alert, 0, len(items))
	for _, a := range items {
		if f.Match(a) {
			out = append(out, a)
		}
	}
	SortAlerts(out)
	return out
}
func OpenFilter() Filter { return Filter{Minimum: Info} }
