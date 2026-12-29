package providerusage

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ActivityRecord is a product-agnostic record snapshot used by ParseProviderUsage,
// ParseIntegration, and AggregateStoreActivity.
type ActivityRecord struct {
	ID        string
	Kind      string
	Title     string
	Body      string
	Props     map[string]any
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Prop returns a property value by key.
func (r ActivityRecord) Prop(key string) (any, bool) {
	if r.Props == nil {
		return nil, false
	}
	v, ok := r.Props[key]
	return v, ok
}

// StringProp returns a property as a string.
func (r ActivityRecord) StringProp(key string) string {
	v, ok := r.Prop(key)
	if !ok || v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	default:
		return fmt.Sprint(x)
	}
}

// IntProp returns a property as an int.
func (r ActivityRecord) IntProp(key string) int {
	v, ok := r.Prop(key)
	if !ok || v == nil {
		return 0
	}
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(x))
		return n
	default:
		return 0
	}
}

func truthy(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case int:
		return x != 0
	case int64:
		return x != 0
	case float64:
		return x != 0
	case string:
		switch strings.ToLower(strings.TrimSpace(x)) {
		case "1", "true", "yes", "on", "y":
			return true
		}
	}
	return false
}
