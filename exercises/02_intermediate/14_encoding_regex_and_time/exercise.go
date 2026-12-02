// Package encoding_regex_and_time covers custom JSON marshaling, json.RawMessage
// polymorphic envelopes, compiled regexp extraction, and time parsing/formatting.
package encoding_regex_and_time

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// SecretString masks its value as "***" when marshaled to JSON, while still
// unmarshaling normally from a JSON string.
type SecretString string

func (s SecretString) MarshalJSON() ([]byte, error) {
	return json.Marshal("***")
}

func (s *SecretString) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*s = SecretString(raw)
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
	var env Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	switch env.Kind {
	case "user":
		var u UserPayload
		if err := json.Unmarshal(env.Payload, &u); err != nil {
			return nil, err
		}
		return u, nil
	case "metric":
		var m MetricPayload
		if err := json.Unmarshal(env.Payload, &m); err != nil {
			return nil, err
		}
		return m, nil
	default:
		return nil, fmt.Errorf("unknown kind %q", env.Kind)
	}
}

var mentionRe = regexp.MustCompile(`@([a-zA-Z0-9_]+)`)

// ExtractMentions finds all `@username` handles (returning usernames without `@`).
func ExtractMentions(text string) []string {
	matches := mentionRe.FindAllStringSubmatch(text, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

// ParseWindow parses an RFC3339 timestamp string and returns the UTC timestamp
// shifted forward by `dur`, formatted back as time.RFC3339.
func ParseWindow(rfc3339 string, dur time.Duration) (string, error) {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(rfc3339))
	if err != nil {
		return "", err
	}
	return t.UTC().Add(dur).Format(time.RFC3339), nil
}
