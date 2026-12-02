// Package encoding_regex_and_time covers custom JSON marshaling, json.RawMessage
// polymorphic envelopes, compiled regexp extraction, and time parsing/formatting.
package encoding_regex_and_time

import (
	"encoding/json"
	"time"
)

// SecretString masks its value as "***" when marshaled to JSON, while still
// unmarshaling normally from a JSON string.
type SecretString string

func (s SecretString) MarshalJSON() ([]byte, error) {
	// TODO: marshal as `"***"`
	return nil, nil
}

func (s *SecretString) UnmarshalJSON(data []byte) error {
	// TODO: unmarshal JSON string into *s
	return nil
}

type Envelope struct {
	Kind    string          `json:"kind"`
	Payload json.RawMessage `json:"payload"`
}

type UserPayload struct {
	Name string `json:"name"`
}

type MetricPayload struct {
	Count int `json:"count"`
}

// DecodeEnvelope decodes JSON into Envelope, then unmarshals Payload into
// UserPayload (if Kind=="user") or MetricPayload (if Kind=="metric").
func DecodeEnvelope(raw []byte) (any, error) {
	// TODO: unmarshal Envelope, switch on Kind, decode Payload
	return nil, nil
}

// ExtractMentions finds all `@username` handles (returning usernames without `@`).
func ExtractMentions(text string) []string {
	// TODO: use a compiled regexp `@([a-zA-Z0-9_]+)`
	return nil
}

// ParseWindow parses an RFC3339 timestamp string and returns the UTC timestamp
// shifted forward by `dur`, formatted back as time.RFC3339.
func ParseWindow(rfc3339 string, dur time.Duration) (string, error) {
	// TODO: parse with time.RFC3339, convert to UTC, add dur, format as time.RFC3339
	return "", nil
}
