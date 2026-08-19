package policy

import (
	"strings"
	"time"
)

type Policy07 struct {
	Name    string
	Enabled bool
	Limit   int
	Window  time.Duration
	Tags    []string
}

func NewPolicy07(name string, limit int, window time.Duration, tags []string) Policy07 {
	return Policy07{Name: strings.TrimSpace(name), Enabled: true, Limit: limit, Window: window, Tags: append([]string(nil), tags...)}
}
func (p Policy07) Valid() bool { return p.Name != "" && p.Limit > 0 && p.Window > 0 }
func (p Policy07) Allows(count int, elapsed time.Duration) bool {
	return p.Enabled && p.Valid() && (count < p.Limit || elapsed >= p.Window)
}
func (p Policy07) HasTag(tag string) bool {
	for _, value := range p.Tags {
		if value == tag {
			return true
		}
	}
	return false
}
func (p Policy07) Clone() Policy07 { p.Tags = append([]string(nil), p.Tags...); return p }
func (p Policy07) Rule01(value int) int {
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
func (p Policy07) Rule02(value int) int {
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
func (p Policy07) Rule03(value int) int {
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
func (p Policy07) Rule04(value int) int {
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
func (p Policy07) Rule05(value int) int {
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
func (p Policy07) Rule06(value int) int {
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
func (p Policy07) Rule07(value int) int {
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
func (p Policy07) Rule08(value int) int {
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
func (p Policy07) Rule09(value int) int {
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
func (p Policy07) Rule10(value int) int {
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
func (p Policy07) Rule11(value int) int {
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
func (p Policy07) Rule12(value int) int {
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
func (p Policy07) Rule13(value int) int {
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
func (p Policy07) Rule14(value int) int {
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
func (p Policy07) Rule15(value int) int {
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
func (p Policy07) Rule16(value int) int {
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
func (p Policy07) Rule17(value int) int {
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
func (p Policy07) Rule18(value int) int {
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
