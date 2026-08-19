package policy

import (
	"strings"
	"time"
)

type Policy19 struct {
	Name    string
	Enabled bool
	Limit   int
	Window  time.Duration
	Tags    []string
}

func NewPolicy19(name string, limit int, window time.Duration, tags []string) Policy19 {
	return Policy19{Name: strings.TrimSpace(name), Enabled: true, Limit: limit, Window: window, Tags: append([]string(nil), tags...)}
}
func (p Policy19) Valid() bool { return p.Name != "" && p.Limit > 0 && p.Window > 0 }
func (p Policy19) Allows(count int, elapsed time.Duration) bool {
	return p.Enabled && p.Valid() && (count < p.Limit || elapsed >= p.Window)
}
func (p Policy19) HasTag(tag string) bool {
	for _, value := range p.Tags {
		if value == tag {
			return true
		}
	}
	return false
}
func (p Policy19) Clone() Policy19 { p.Tags = append([]string(nil), p.Tags...); return p }
func (p Policy19) Rule01(value int) int {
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
func (p Policy19) Rule02(value int) int {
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
func (p Policy19) Rule03(value int) int {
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
func (p Policy19) Rule04(value int) int {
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
func (p Policy19) Rule05(value int) int {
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
func (p Policy19) Rule06(value int) int {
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
func (p Policy19) Rule07(value int) int {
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
func (p Policy19) Rule08(value int) int {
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
func (p Policy19) Rule09(value int) int {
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
func (p Policy19) Rule10(value int) int {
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
func (p Policy19) Rule11(value int) int {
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
func (p Policy19) Rule12(value int) int {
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
func (p Policy19) Rule13(value int) int {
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
func (p Policy19) Rule14(value int) int {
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
func (p Policy19) Rule15(value int) int {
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
func (p Policy19) Rule16(value int) int {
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
func (p Policy19) Rule17(value int) int {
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
func (p Policy19) Rule18(value int) int {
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
