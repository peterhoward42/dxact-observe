package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/peterhoward42/dxact-observe/internal/app"
	"github.com/peterhoward42/dxact-observe/internal/event"
	"github.com/peterhoward42/dxact-observe/internal/fixture/phase1"
	"github.com/peterhoward42/dxact-observe/internal/storage"
)

// This file pins Application.LoadStoredEvents: successful reads in ascending
// event-time order, list/read failures, and deterministic ordering when object
// names are not stored in event-time order.

func TestLoadStoredEventsReturnsPhase1FixturesInTimeOrder(t *testing.T) {
	t.Parallel()

	store := storeWithPhase1Fixtures(t)
	application := newTestApp(t, store, testFrontend())

	got, err := application.LoadStoredEvents(context.Background())
	if err != nil {
		t.Fatalf("LoadStoredEvents: %v", err)
	}
	want, err := phase1.Events()
	if err != nil {
		t.Fatalf("phase1.Events: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("event count: got %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Type != want[i].Type {
			t.Fatalf("event %d type: got %q, want %q", i, got[i].Type, want[i].Type)
		}
		if got[i].ProxyUserID != want[i].ProxyUserID {
			t.Fatalf(
				"event %d proxy_user_id: got %q, want %q",
				i,
				got[i].ProxyUserID,
				want[i].ProxyUserID,
			)
		}
		if !got[i].Time.Equal(want[i].Time) {
			t.Fatalf(
				"event %d time: got %s, want %s",
				i,
				got[i].Time,
				want[i].Time,
			)
		}
	}
}

func TestLoadStoredEventsOrdersByEventTimeNotObjectName(t *testing.T) {
	t.Parallel()

	early := event.Envelope{
		Time:          mustParseTime(t, "2026-11-24T08:00:00.000Z"),
		Type:          "Application opened",
		ProxyUserID:   "a0000001-0000-4000-8000-000000000001",
		SchemaVersion: event.SchemaVersion,
		Params:        []byte(`{"arrival":"plain","experience":"editor"}`),
	}
	late := early
	late.Time = mustParseTime(t, "2026-11-25T08:00:00.000Z")

	// Save the later event first under a lexicographically smaller object name
	// so listing by object name would disagree with event-time order.
	earlyID := uuid.MustParse("f0000000-0000-4000-8000-000000000001")
	lateID := uuid.MustParse("a0000000-0000-4000-8000-000000000001")
	store := storage.NewMemoryStore(fixedEventIDs(t, lateID, earlyID))
	if err := store.Save(context.Background(), late); err != nil {
		t.Fatalf("Save late: %v", err)
	}
	if err := store.Save(context.Background(), early); err != nil {
		t.Fatalf("Save early: %v", err)
	}

	application := app.NewApplication(app.Dependencies{
		Store:    store,
		Frontend: testFrontend(),
	})
	got, err := application.LoadStoredEvents(context.Background())
	if err != nil {
		t.Fatalf("LoadStoredEvents: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("event count: got %d, want 2", len(got))
	}
	if !got[0].Time.Equal(early.Time) || !got[1].Time.Equal(late.Time) {
		t.Fatalf(
			"order: got [%s, %s], want early then late",
			got[0].Time,
			got[1].Time,
		)
	}
}

func TestLoadStoredEventsPropagatesReadFailure(t *testing.T) {
	t.Parallel()

	application := newTestApp(
		t,
		readFailingStore{err: errors.New("decode failed")},
		testFrontend(),
	)
	_, err := application.LoadStoredEvents(context.Background())
	if err == nil {
		t.Fatal("LoadStoredEvents: expected error")
	}
}

func mustParseTime(t *testing.T, value string) time.Time {
	t.Helper()
	when, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		t.Fatalf("time.Parse: %v", err)
	}
	return when.UTC()
}

type readFailingStore struct {
	err error
}

func (s readFailingStore) Save(
	context.Context,
	event.Envelope,
) error {
	return nil
}

func (s readFailingStore) ObjectNames(
	context.Context,
) ([]string, error) {
	return []string{"events-v1/2026-11-24/a.json"}, nil
}

func (s readFailingStore) Read(
	context.Context,
	string,
) (event.Envelope, error) {
	return event.Envelope{}, s.err
}