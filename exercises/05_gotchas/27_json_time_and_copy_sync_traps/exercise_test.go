package json_time_and_copy_sync_traps

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestJSONInt64OmitZeroAndTimeEqual(t *testing.T) {
	const big int64 = 9007199254740993
	got, err := DecodeExactInt64(`{"id":9007199254740993}`, "id")
	if err != nil || got != big {
		t.Fatalf("DecodeExactInt64 = (%d, %v), want %d", got, err, big)
	}
	out, _ := MarshalAuditEvent(AuditEvent{ID: "1"})
	if strings.Contains(out, "updated_at") {
		t.Fatalf("zero UpdatedAt was not omitted: %s", out)
	}

	now := time.Now()
	if !SameInstant(now, now.Round(0)) {
		t.Fatalf("SameInstant failed with monotonic clock difference")
	}
	utc := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	if !SameInstant(utc, utc.In(time.FixedZone("Z+3", 10800))) {
		t.Fatalf("SameInstant failed across timezones")
	}
}

func TestBoundedQueueCond(t *testing.T) {
	q := NewBoundedQueue[int](4)
	var pwg, cwg sync.WaitGroup
	var count atomic.Int64
	for range 4 {
		pwg.Go(func() {
			for i := range 100 {
				q.Push(i)
			}
		})
		cwg.Go(func() {
			for {
				if _, ok := q.Pop(); !ok {
					return
				}
				count.Add(1)
			}
		})
	}
	pwg.Wait()
	q.Close()
	cwg.Wait()
	if count.Load() != 400 {
		t.Fatalf("consumed %d, want 400", count.Load())
	}
}
