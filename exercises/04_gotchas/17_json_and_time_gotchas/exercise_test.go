package json_and_time_gotchas

import (
	"strings"
	"testing"
	"time"
)

func TestDecodeExactInt64PreservesPrecision(t *testing.T) {
	// 2^53 + 1 = 9007199254740993 cannot be represented accurately in float64!
	const bigID int64 = 9007199254740993
	raw := `{"user_id": 9007199254740993, "name": "ada"}`
	got, err := DecodeExactInt64(raw, "user_id")
	if err != nil {
		t.Fatalf("DecodeExactInt64 error: %v", err)
	}
	if got != bigID {
		t.Fatalf("got %d, want %d (float64 precision loss!)", got, bigID)
	}
}

func TestAuditEventOmitZeroTime(t *testing.T) {
	out, err := MarshalAuditEvent(AuditEvent{ID: "evt-1"})
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	if strings.Contains(out, "updated_at") {
		t.Fatalf("expected zero UpdatedAt to be omitted with omitzero, got %s", out)
	}

	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	out2, err := MarshalAuditEvent(AuditEvent{ID: "evt-2", UpdatedAt: ts})
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	if !strings.Contains(out2, "updated_at") {
		t.Fatalf("expected non-zero UpdatedAt to be present, got %s", out2)
	}
}

func TestSameInstantIgnoresMonotonicAndTimezone(t *testing.T) {
	now := time.Now()
	stripped := now.Round(0) // strips monotonic clock reading -> `now == stripped` is FALSE!
	if now == stripped {
		t.Skip("monotonic clock unavailable on this platform")
	}
	if !SameInstant(now, stripped) {
		t.Fatalf("SameInstant failed when monotonic clock differed")
	}

	utc := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	plus3 := utc.In(time.FixedZone("IRT", 3*3600))
	if !SameInstant(utc, plus3) {
		t.Fatalf("SameInstant failed across different timezones representing same instant")
	}
}
