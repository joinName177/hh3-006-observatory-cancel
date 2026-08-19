package domain

import (
	"sort"
	"strings"
	"time"
)

type Operator struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Zones     []string  `json:"zones"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

func NewOperator(id, name, email string, zones []string, now time.Time) (Operator, error) {
	operator := Operator{ID: strings.TrimSpace(id), Name: CanonicalName(name), Email: strings.ToLower(strings.TrimSpace(email)), Zones: uniqueStrings(zones), Active: true, CreatedAt: now.UTC()}
	return operator, ValidateOperator(operator)
}

func ValidateOperator(operator Operator) error {
	if operator.ID == "" || operator.Name == "" || !strings.Contains(operator.Email, "@") || len(operator.Zones) == 0 || operator.CreatedAt.IsZero() {
		return ErrInvalid
	}
	return nil
}

func (operator Operator) Covers(zone string) bool {
	for _, value := range operator.Zones {
		if value == zone {
			return operator.Active
		}
	}
	return false
}
func (operator *Operator) Deactivate() { operator.Active = false }
func (operator *Operator) Activate()   { operator.Active = true }
func (operator Operator) Clone() Operator {
	operator.Zones = append([]string(nil), operator.Zones...)
	return operator
}
func SortOperators(items []Operator) {
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
}
func OperatorsForZone(items []Operator, zone string) []Operator {
	out := make([]Operator, 0)
	for _, item := range items {
		if item.Covers(zone) {
			out = append(out, item.Clone())
		}
	}
	SortOperators(out)
	return out
}
func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	sort.Strings(out)
	return out
}
