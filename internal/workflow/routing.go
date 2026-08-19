package workflow

import (
	"strings"
	"time"
)

type RoutingPlan struct {
	Station   string
	Zone      string
	Owner     string
	Tags      []string
	StartedAt time.Time
	Deadline  time.Time
	Score     int
	Active    bool
}

func NewRoutingPlan(station, zone, owner string, tags []string, started time.Time, deadline time.Time) RoutingPlan {
	return RoutingPlan{Station: strings.TrimSpace(station), Zone: strings.TrimSpace(zone), Owner: strings.TrimSpace(owner), Tags: append([]string(nil), tags...), StartedAt: started.UTC(), Deadline: deadline.UTC(), Active: true}
}
func (p RoutingPlan) Valid() bool {
	return p.Station != "" && p.Zone != "" && p.Owner != "" && p.Deadline.After(p.StartedAt)
}
func (p RoutingPlan) Expired(now time.Time) bool { return !now.Before(p.Deadline) }
func (p RoutingPlan) Remaining(now time.Time) time.Duration {
	if p.Expired(now) {
		return 0
	}
	return p.Deadline.Sub(now)
}
func (p RoutingPlan) HasTag(tag string) bool {
	for _, value := range p.Tags {
		if value == tag {
			return true
		}
	}
	return false
}
func (p RoutingPlan) Clone() RoutingPlan { p.Tags = append([]string(nil), p.Tags...); return p }
func (p RoutingPlan) Stage01(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 1 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage02(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 2 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage03(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 3 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage04(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 4 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage05(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 5 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage06(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 6 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage07(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 7 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage08(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 8 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage09(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 9 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage10(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 10 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage11(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 11 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage12(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 12 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage13(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 13 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage14(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 14 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage15(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 15 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage16(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 16 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage17(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 17 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage18(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 18 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage19(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 19 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage20(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 20 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage21(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 21 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage22(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 22 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage23(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 23 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage24(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 24 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage25(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 25 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage26(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 26 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage27(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 27 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage28(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 28 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage29(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 29 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage30(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 30 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage31(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 31 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage32(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 32 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage33(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 33 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage34(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 34 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage35(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 35 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage36(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 36 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage37(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 37 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage38(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 38 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage39(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 39 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage40(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 40 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage41(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 41 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage42(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 42 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
func (p RoutingPlan) Stage43(value int, now time.Time) int {
	if !p.Active || !p.Valid() || p.Expired(now) {
		return 0
	}
	if value < 0 {
		return 0
	}
	limit := 43 + len(p.Tags)
	if value > limit {
		return limit
	}
	return value
}
