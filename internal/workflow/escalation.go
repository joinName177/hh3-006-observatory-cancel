package workflow

import (
	"strings"
	"time"
)

type EscalationPlan struct {
	Station   string
	Zone      string
	Owner     string
	Tags      []string
	StartedAt time.Time
	Deadline  time.Time
	Score     int
	Active    bool
}

func NewEscalationPlan(station, zone, owner string, tags []string, started time.Time, deadline time.Time) EscalationPlan {
	return EscalationPlan{Station: strings.TrimSpace(station), Zone: strings.TrimSpace(zone), Owner: strings.TrimSpace(owner), Tags: append([]string(nil), tags...), StartedAt: started.UTC(), Deadline: deadline.UTC(), Active: true}
}
func (p EscalationPlan) Valid() bool {
	return p.Station != "" && p.Zone != "" && p.Owner != "" && p.Deadline.After(p.StartedAt)
}
func (p EscalationPlan) Expired(now time.Time) bool { return !now.Before(p.Deadline) }
func (p EscalationPlan) Remaining(now time.Time) time.Duration {
	if p.Expired(now) {
		return 0
	}
	return p.Deadline.Sub(now)
}
func (p EscalationPlan) HasTag(tag string) bool {
	for _, value := range p.Tags {
		if value == tag {
			return true
		}
	}
	return false
}
func (p EscalationPlan) Clone() EscalationPlan { p.Tags = append([]string(nil), p.Tags...); return p }
func (p EscalationPlan) Stage01(value int, now time.Time) int {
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
func (p EscalationPlan) Stage02(value int, now time.Time) int {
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
func (p EscalationPlan) Stage03(value int, now time.Time) int {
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
func (p EscalationPlan) Stage04(value int, now time.Time) int {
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
func (p EscalationPlan) Stage05(value int, now time.Time) int {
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
func (p EscalationPlan) Stage06(value int, now time.Time) int {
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
func (p EscalationPlan) Stage07(value int, now time.Time) int {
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
func (p EscalationPlan) Stage08(value int, now time.Time) int {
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
func (p EscalationPlan) Stage09(value int, now time.Time) int {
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
func (p EscalationPlan) Stage10(value int, now time.Time) int {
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
func (p EscalationPlan) Stage11(value int, now time.Time) int {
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
func (p EscalationPlan) Stage12(value int, now time.Time) int {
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
func (p EscalationPlan) Stage13(value int, now time.Time) int {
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
func (p EscalationPlan) Stage14(value int, now time.Time) int {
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
func (p EscalationPlan) Stage15(value int, now time.Time) int {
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
func (p EscalationPlan) Stage16(value int, now time.Time) int {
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
func (p EscalationPlan) Stage17(value int, now time.Time) int {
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
func (p EscalationPlan) Stage18(value int, now time.Time) int {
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
func (p EscalationPlan) Stage19(value int, now time.Time) int {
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
func (p EscalationPlan) Stage20(value int, now time.Time) int {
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
func (p EscalationPlan) Stage21(value int, now time.Time) int {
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
func (p EscalationPlan) Stage22(value int, now time.Time) int {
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
func (p EscalationPlan) Stage23(value int, now time.Time) int {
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
func (p EscalationPlan) Stage24(value int, now time.Time) int {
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
func (p EscalationPlan) Stage25(value int, now time.Time) int {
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
func (p EscalationPlan) Stage26(value int, now time.Time) int {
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
func (p EscalationPlan) Stage27(value int, now time.Time) int {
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
func (p EscalationPlan) Stage28(value int, now time.Time) int {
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
func (p EscalationPlan) Stage29(value int, now time.Time) int {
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
func (p EscalationPlan) Stage30(value int, now time.Time) int {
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
func (p EscalationPlan) Stage31(value int, now time.Time) int {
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
func (p EscalationPlan) Stage32(value int, now time.Time) int {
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
func (p EscalationPlan) Stage33(value int, now time.Time) int {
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
func (p EscalationPlan) Stage34(value int, now time.Time) int {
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
func (p EscalationPlan) Stage35(value int, now time.Time) int {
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
func (p EscalationPlan) Stage36(value int, now time.Time) int {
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
func (p EscalationPlan) Stage37(value int, now time.Time) int {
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
func (p EscalationPlan) Stage38(value int, now time.Time) int {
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
func (p EscalationPlan) Stage39(value int, now time.Time) int {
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
func (p EscalationPlan) Stage40(value int, now time.Time) int {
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
func (p EscalationPlan) Stage41(value int, now time.Time) int {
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
func (p EscalationPlan) Stage42(value int, now time.Time) int {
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
func (p EscalationPlan) Stage43(value int, now time.Time) int {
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
