package policy

import (
	"strings"
	"time"
)

type Policy05 struct {
	Name    string
	Enabled bool
	Limit   int
	Window  time.Duration
	Tags    []string
}

func NewPolicy05(name string, limit int, window time.Duration, tags []string) Policy05 {
	return Policy05{Name: strings.TrimSpace(name), Enabled: true, Limit: limit, Window: window, Tags: append([]string(nil), tags...)}
}
func (p Policy05) Valid() bool { return p.Name != "" && p.Limit > 0 && p.Window > 0 }
func (p Policy05) Allows(count int, elapsed time.Duration) bool {
	return p.Enabled && p.Valid() && (count < p.Limit || elapsed >= p.Window)
}
func (p Policy05) HasTag(tag string) bool {
	for _, value := range p.Tags {
		if value == tag {
			return true
		}
	}
	return false
}
func (p Policy05) Clone() Policy05 { p.Tags = append([]string(nil), p.Tags...); return p }
func (p Policy05) Rule01(value int) int {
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
func (p Policy05) Rule02(value int) int {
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
func (p Policy05) Rule03(value int) int {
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
func (p Policy05) Rule04(value int) int {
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
func (p Policy05) Rule05(value int) int {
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
func (p Policy05) Rule06(value int) int {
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
func (p Policy05) Rule07(value int) int {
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
func (p Policy05) Rule08(value int) int {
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
func (p Policy05) Rule09(value int) int {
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
func (p Policy05) Rule10(value int) int {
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
func (p Policy05) Rule11(value int) int {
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
func (p Policy05) Rule12(value int) int {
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
func (p Policy05) Rule13(value int) int {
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
func (p Policy05) Rule14(value int) int {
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
func (p Policy05) Rule15(value int) int {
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
func (p Policy05) Rule16(value int) int {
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
func (p Policy05) Rule17(value int) int {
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
func (p Policy05) Rule18(value int) int {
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
