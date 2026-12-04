package storage_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/peterhoward42/dxact-observe/internal/storage"
)

// This file pins BuildObjectName: events-v1/YYYY-MM-DD/<event-uuid>.json using
// the envelope's UTC calendar day, not the process local timezone.

// TestBuildObjectNameUsesUTCDateAndEventUUID checks the canonical name format
// for a straightforward UTC timestamp.
func TestBuildObjectNameUsesUTCDateAndEventUUID(t *testing.T) {
	t.Parallel()

	when := mustParseTime(t, "2026-11-24T08:45:12.345Z")
	id := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	got := storage.BuildObjectName(when, id)
	want := "events-v1/2026-11-24/550e8400-e29b-41d4-a716-446655440000.json"
	if got != want {
		t.Fatalf("BuildObjectName: got %q, want %q", got, want)
	}
}

func TestBuildObjectNameUsesUTCCalendarDayNotLocal(t *testing.T) {
	t.Parallel()

	// 2026-11-24 23:30 UTC+05:30 is still 2026-11-24 UTC.
	loc := time.FixedZone("UTC+5:30", 5*3600+30*60)
	when := time.Date(2026, 11, 25, 0, 30, 0, 0, loc)
	id := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	got := storage.BuildObjectName(when, id)
	want := "events-v1/2026-11-24/550e8400-e29b-41d4-a716-446655440000.json"
	if got != want {
		t.Fatalf("BuildObjectName: got %q, want %q", got, want)
	}
}

func TestIsEventObjectNameAcceptsBuildObjectName(t *testing.T) {
	t.Parallel()

	when := mustParseTime(t, "2026-11-24T08:45:12.345Z")
	id := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	name := storage.BuildObjectName(when, id)

	if !storage.IsEventObjectName(name) {
		t.Fatalf("IsEventObjectName(%q): got false, want true", name)
	}
}

func TestIsEventObjectNameRejectsNonEventNames(t *testing.T) {
	t.Parallel()

	rejects := []string{
		"events-v1/",
		"events-v1",
		"events-v1/2026-11-24/",
		"events-v1/not-a-date/550e8400-e29b-41d4-a716-446655440000.json",
		"events-v1/2026-11-24/not-a-uuid.json",
		"events-v1/2026-11-24/550e8400-e29b-41d4-a716-446655440000.txt",
		"other/2026-11-24/550e8400-e29b-41d4-a716-446655440000.json",
		"",
	}
	for _, name := range rejects {
		if storage.IsEventObjectName(name) {
			t.Fatalf("IsEventObjectName(%q): got true, want false", name)
		}
	}
}
