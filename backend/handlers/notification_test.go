package handlers

import (
	"testing"
	"time"
)

func TestParseFollowUpDateTime(t *testing.T) {
	if got := parseFollowUpDateTime("", ""); got != nil {
		t.Fatalf("expected nil for empty date, got %v", got)
	}

	got := parseFollowUpDateTime("2026-12-05", "14:30")
	if got == nil {
		t.Fatal("expected parsed time, got nil")
	}
	if got.Format("2006-01-02 15:04") != "2026-12-05 14:30" {
		t.Fatalf("expected 2026-12-05 14:30, got %s", got.Format("2006-01-02 15:04"))
	}

	gotDateOnly := parseFollowUpDateTime("2026-12-05", "")
	if gotDateOnly == nil {
		t.Fatal("expected parsed date-only time, got nil")
	}
	if gotDateOnly.Format("2006-01-02 15:04") != "2026-12-05 09:00" {
		t.Fatalf("expected 2026-12-05 09:00, got %s", gotDateOnly.Format("2006-01-02 15:04"))
	}

	if gotBad := parseFollowUpDateTime("not-a-date", ""); gotBad != nil {
		t.Fatalf("expected nil for invalid date, got %v", gotBad)
	}
}

func TestBuildFollowUpAlert(t *testing.T) {
	todayStr := "2026-12-02"

	overdue := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	nType, title, _ := buildFollowUpAlert("Budi", 2, "Prospect", overdue, todayStr)
	if nType != "urgent" || title != "Follow-up Terlewat (01 Dec 2026)" {
		t.Fatalf("unexpected overdue alert: type=%s title=%s", nType, title)
	}

	today := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	nType, title, _ = buildFollowUpAlert("Siti", 2, "Prospect", today, todayStr)
	if nType != "warning" || title != "Jadwal Follow-up Hari Ini (02 Dec 2026)" {
		t.Fatalf("unexpected today prospect alert: type=%s title=%s", nType, title)
	}

	nType, title, _ = buildFollowUpAlert("Andi", 3, "Hot Prospect", today, todayStr)
	if nType != "urgent" || title != "Hot Prospect • Jadwal Follow-up Hari Ini (02 Dec 2026)" {
		t.Fatalf("unexpected today hot prospect alert: type=%s title=%s", nType, title)
	}
}
