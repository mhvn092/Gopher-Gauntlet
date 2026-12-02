// Package json_and_time_gotchas covers three silent bugs in encoding/json and time:
//  1. `json.Unmarshal` into `any` decodes ALL numbers as `float64`, corrupting large int64 IDs!
//     Fix: `dec := json.NewDecoder(...)` + `dec.UseNumber()`.
//  2. `omitempty` does NOT omit a zero `time.Time` or zero nested `struct`!
//     Fix: Go 1.24+ `omitzero` struct tag!
//  3. `t1 == t2` on `time.Time` compares location pointers AND monotonic clocks!
//     Fix: `t1.Equal(t2)` for instant equality, and `.Round(0).UTC()` for map keys.
package json_and_time_gotchas

import (
	"encoding/json"
	"strings"
	"time"
)

// DecodeExactInt64 extracts an int64 field named `field` from a JSON object string
// WITHOUT losing precision via float64 (e.g. 9007199254740993).
func DecodeExactInt64(jsonStr, field string) (int64, error) {
	dec := json.NewDecoder(strings.NewReader(jsonStr))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return 0, err
	}
	num, ok := m[field].(json.Number)
	if !ok {
		return 0, &json.UnmarshalTypeError{Value: "non-number"}
	}
	return num.Int64()
}

// AuditEvent demonstrates Go 1.24's `omitzero` tag:
// When UpdatedAt is the zero time.Time{}, it MUST be omitted from JSON output.
// Fix the struct tag on UpdatedAt!
type AuditEvent struct {
	ID        string    `json:"id"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

func MarshalAuditEvent(ev AuditEvent) (string, error) {
	b, err := json.Marshal(ev)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// SameInstant reports whether a and b represent the exact same instant in time,
// regardless of timezone Location pointer or monotonic clock reading.
func SameInstant(a, b time.Time) bool {
	return a.Equal(b)
}
