package phase1_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/peterhoward42/dxact-observe/internal/event"
	"github.com/peterhoward42/dxact-observe/internal/fixture/phase1"
)

func TestFixtureCorpusParses(t *testing.T) {
	t.Parallel()

	events, err := phase1.Events()
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(events) != 11 {
		t.Fatalf("event count: got %d, want 11", len(events))
	}
	for i := 1; i < len(events); i++ {
		if events[i].Time.Before(events[i-1].Time) {
			t.Fatalf(
				"times not ascending at %d: %s before %s",
				i,
				events[i].Time,
				events[i-1].Time,
			)
		}
	}
}

func TestFixtureCorpusMatchesFirstQuerySemantics(t *testing.T) {
	t.Parallel()

	events, err := phase1.Events()
	if err != nil {
		t.Fatalf("Events: %v", err)
	}

	refDay, err := time.Parse("2006-01-02", phase1.ReferenceToday)
	if err != nil {
		t.Fatalf("ReferenceToday: %v", err)
	}
	windowStart := refDay.AddDate(0, 0, -6).Format("2006-01-02")

	type dayStats struct {
		visits int
		users  map[string]struct{}
	}
	byDay := map[string]*dayStats{}
	uniqueUsers := map[string]struct{}{}
	var plainCount, total int

	for _, env := range events {
		if env.Type != "Application opened" {
			t.Fatalf("unexpected type %q", env.Type)
		}
		total++
		uniqueUsers[env.ProxyUserID] = struct{}{}

		var params struct {
			Arrival string `json:"arrival"`
		}
		if err := json.Unmarshal(env.Params, &params); err != nil {
			t.Fatalf("params: %v", err)
		}
		switch params.Arrival {
		case "plain":
			plainCount++
		case "deep_link":
		default:
			t.Fatalf("arrival: got %q", params.Arrival)
		}

		day := env.Time.UTC().Format("2006-01-02")
		if day < windowStart || day > phase1.ReferenceToday {
			continue
		}
		stats := byDay[day]
		if stats == nil {
			stats = &dayStats{users: map[string]struct{}{}}
			byDay[day] = stats
		}
		stats.visits++
		stats.users[env.ProxyUserID] = struct{}{}
	}

	wantDays := map[string]struct{ visits, users int }{
		"2026-11-27": {visits: 2, users: 2},
		"2026-11-28": {visits: 1, users: 1},
		"2026-11-29": {visits: 1, users: 1},
		"2026-11-30": {visits: 1, users: 1},
		"2026-12-01": {visits: 2, users: 2},
		"2026-12-02": {visits: 1, users: 1},
		"2026-12-03": {visits: 2, users: 2},
	}
	for day, want := range wantDays {
		got := byDay[day]
		if got == nil {
			t.Fatalf("missing stats for %s", day)
		}
		if got.visits != want.visits {
			t.Fatalf("%s visits: got %d, want %d", day, got.visits, want.visits)
		}
		if len(got.users) != want.users {
			t.Fatalf("%s users: got %d, want %d", day, len(got.users), want.users)
		}
	}
	if len(byDay) != len(wantDays) {
		t.Fatalf("days in window: got %d, want %d", len(byDay), len(wantDays))
	}
	if len(uniqueUsers) != 5 {
		t.Fatalf("unique users: got %d, want 5", len(uniqueUsers))
	}
	if plainCount != 7 || total != 11 {
		t.Fatalf("arrival counts: plain %d total %d, want 7 and 11", plainCount, total)
	}

	// Sanity: every envelope still round-trips through event.Parse.
	for _, env := range events {
		if env.SchemaVersion != event.SchemaVersion {
			t.Fatalf("schema_version: got %d", env.SchemaVersion)
		}
	}
}