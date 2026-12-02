package encoding_regex_and_time

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSecretStringAndEnvelope(t *testing.T) {
	type cfg struct {
		Token SecretString `json:"token"`
	}
	var c cfg
	if err := json.Unmarshal([]byte(`{"token":"hunter2"}`), &c); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if string(c.Token) != "hunter2" {
		t.Fatalf("token = %q, want hunter2", c.Token)
	}
	b, _ := json.Marshal(c)
	if strings.Contains(string(b), "hunter2") || !strings.Contains(string(b), "***") {
		t.Fatalf("SecretString leaked in JSON: %s", b)
	}

	v, err := DecodeEnvelope([]byte(`{"kind":"metric","payload":{"count":7}}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope error: %v", err)
	}
	mp, ok := v.(MetricPayload)
	if !ok || mp.Count != 7 {
		t.Fatalf("got %#v", v)
	}
}

func TestRegexAndTime(t *testing.T) {
	got := ExtractMentions("hi @alice and @bob_42!")
	if !slices.Equal(got, []string{"alice", "bob_42"}) {
		t.Fatalf("mentions = %v", got)
	}
	ts, err := ParseWindow("2026-05-01T12:00:00+02:00", 90*time.Minute)
	if err != nil || ts != "2026-05-01T11:30:00Z" {
		t.Fatalf("ParseWindow = (%q, %v), want 2026-05-01T11:30:00Z", ts, err)
	}
}
