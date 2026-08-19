package domain

import "sort"

func EventsFor(events []Event, alertID string) []Event {
	out := make([]Event, 0)
	for _, e := range events {
		if e.AlertID == alertID {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}
func Latest(events []Event) (Event, bool) {
	if len(events) == 0 {
		return Event{}, false
	}
	latest := events[0]
	for _, e := range events[1:] {
		if e.At.After(latest.At) {
			latest = e
		}
	}
	return latest, true
}
func ByActor(events []Event, actor string) []Event {
	out := make([]Event, 0)
	for _, e := range events {
		if e.Actor == actor {
			out = append(out, e)
		}
	}
	return out
}
