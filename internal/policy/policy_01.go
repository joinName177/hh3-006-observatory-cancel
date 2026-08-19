package policy

import (
	"strings"
	"time"
)

type Policy01 struct {
	Name    string
	Enabled bool
	Limit   int
	Window  time.Duration
	Tags    []string
}

func NewPolicy01(name string, limit int, window time.Duration, tags []string) Policy01 {
	return Policy01{Name: strings.TrimSpace(name), Enabled: true, Limit: limit, Window: window, Tags: append([]string(nil), tags...)}
}
func (p Policy01) Valid() bool { return p.Name != "" && p.Limit > 0 && p.Window > 0 }
func (p Policy01) Allows(count int, elapsed time.Duration) bool {
	return p.Enabled && p.Valid() && (count < p.Limit || elapsed >= p.Window)
}
func (p Policy01) HasTag(tag string) bool {
	for _, value := range p.Tags {
		if value == tag {
			return true
		}
	}
	return false
}
func (p Policy01) Clone() Policy01 { p.Tags = append([]string(nil), p.Tags...); return p }
func (p Policy01) Rule01(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule02(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule03(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule04(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule05(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule06(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule07(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule08(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule09(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule10(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule11(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule12(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule13(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule14(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule15(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule16(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule17(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
func (p Policy01) Rule18(value int) int {
	if !p.Enabled {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > p.Limit {
		return p.Limit
	}
	return value
}
