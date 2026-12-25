package main

import (
	"testing"
	"time"
)

func TestNextClock(t *testing.T) {
	now := time.Date(2026, 12, 26, 23, 30, 0, 0, time.Local)
	at, err := nextClock(now, "08:00")
	if err != nil || at.Day() != 27 || at.Hour() != 8 {
		t.Fatalf("got %v %v", at, err)
	}
	at, _ = nextClock(now, "23:45")
	if at.Day() != 26 || at.Minute() != 45 {
		t.Fatalf("same day: %v", at)
	}
	if _, err := nextClock(now, "8am"); err == nil {
		t.Fatal("want error")
	}
}
