package policy

import (
	"strings"
	"time"
)

type Policy09 struct {
	Name    string
	Enabled bool
	Limit   int
	Window  time.Duration
	Tags    []string
}

func NewPolicy09(name string, limit int, window time.Duration, tags []string) Policy09 {
	return Policy09{Name: strings.TrimSpace(name), Enabled: true, Limit: limit, Window: window, Tags: append([]string(nil), tags...)}
}
func (p Policy09) Valid() bool { return p.Name != "" && p.Limit > 0 && p.Window > 0 }
func (p Policy09) Allows(count int, elapsed time.Duration) bool {
	return p.Enabled && p.Valid() && (count < p.Limit || elapsed >= p.Window)
}
func (p Policy09) HasTag(tag string) bool {
	for _, value := range p.Tags {
		if value == tag {
			return true
		}
	}
	return false
}
func (p Policy09) Clone() Policy09 { p.Tags = append([]string(nil), p.Tags...); return p }
func (p Policy09) Rule01(value int) int {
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
func (p Policy09) Rule02(value int) int {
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
func (p Policy09) Rule03(value int) int {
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
func (p Policy09) Rule04(value int) int {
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
func (p Policy09) Rule05(value int) int {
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
func (p Policy09) Rule06(value int) int {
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
func (p Policy09) Rule07(value int) int {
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
func (p Policy09) Rule08(value int) int {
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
func (p Policy09) Rule09(value int) int {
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
func (p Policy09) Rule10(value int) int {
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
func (p Policy09) Rule11(value int) int {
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
func (p Policy09) Rule12(value int) int {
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
func (p Policy09) Rule13(value int) int {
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
func (p Policy09) Rule14(value int) int {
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
func (p Policy09) Rule15(value int) int {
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
func (p Policy09) Rule16(value int) int {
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
func (p Policy09) Rule17(value int) int {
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
func (p Policy09) Rule18(value int) int {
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
