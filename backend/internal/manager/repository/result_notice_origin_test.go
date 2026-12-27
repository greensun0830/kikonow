package repository

import (
	"strings"
	"testing"
	"time"
)

func TestNotificationDisplayTimezone(t *testing.T) {
	cases := []struct{ date, zone, want string }{
		{"2026-12-27T07:29:00Z", "Asia/Shanghai", "2026-12-27 15:29:00"},
		{"2026-12-27T07:29:00Z", "America/New_York", "2026-12-27 02:29:00"},
		{"2026-07-27T07:29:00Z", "America/New_York", "2026-07-27 03:29:00"},
		{"2026-12-27T07:29:00Z", "UTC", "2026-12-27 07:29:00"},
		{"2026-12-27T07:29:00Z", "invalid", "2026-12-27 15:29:00"},
	}
	for _, c := range cases {
		at, err := time.Parse(time.RFC3339, c.date)
		if err != nil {
			t.Fatal(err)
		}
		got := displayNoticeTime(at, c.zone)
		if got != c.want || strings.Contains(got, "UTC") {
			t.Fatalf("timezone %s: got %q want %q", c.zone, got, c.want)
		}
	}
	if got := displayNoticeTime(time.Time{}, "Asia/Shanghai"); got != "" {
		t.Fatalf("zero timestamp %q", got)
	}
}
