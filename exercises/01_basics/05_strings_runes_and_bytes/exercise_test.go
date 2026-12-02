package strings_runes_and_bytes

import "testing"

func TestRuneStatsAndReverse(t *testing.T) {
	s := "Go🚀سلام"
	bytesLen, runesLen := RuneStats(s)
	if bytesLen != 14 || runesLen != 7 {
		t.Fatalf("RuneStats(%q) = (%d, %d), want (14, 7)", s, bytesLen, runesLen)
	}
	if rev := ReverseRunes(s); rev != "مالس🚀oG" {
		t.Fatalf("ReverseRunes = %q", rev)
	}
}

func TestParseKeyValueAndJoinInts(t *testing.T) {
	k, v, ok := ParseKeyValue("  token = abc=123== ")
	if !ok || k != "token" || v != "abc=123==" {
		t.Fatalf("ParseKeyValue got (%q, %q, %v)", k, v, ok)
	}
	if _, _, ok := ParseKeyValue("noequals"); ok {
		t.Fatalf("expected false without '='")
	}
	if _, _, ok := ParseKeyValue(" = val"); ok {
		t.Fatalf("expected false with empty key")
	}
	if got := JoinInts([]int{10, 20, 30}, ":"); got != "10:20:30" {
		t.Fatalf("JoinInts = %q", got)
	}
	if got := JoinInts(nil, ","); got != "" {
		t.Fatalf("JoinInts(nil) = %q", got)
	}
}
