package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/peterhoward42/dxact-observe/internal/fixture/phase1"
	"github.com/peterhoward42/dxact-observe/internal/storage"
)

// This file pins GET /api/events: JSON payload, fixture-backed determinism,
// empty store, route separation from ingest and SPA fallback, and failures.

func TestGetEventsAPIReturnsFixtureBackedJSON(t *testing.T) {
	t.Parallel()

	store := storeWithPhase1Fixtures(t)
	application := newTestApp(t, store, testFrontend())

	rec := doRequest(t, application, http.MethodGet, "/api/events")

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type: got %q, want application/json", got)
	}

	var items []json.RawMessage
	if err := json.Unmarshal([]byte(readBody(t, rec)), &items); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	want, err := phase1.Events()
	if err != nil {
		t.Fatalf("phase1.Events: %v", err)
	}
	if len(items) != len(want) {
		t.Fatalf("item count: got %d, want %d", len(items), len(want))
	}
	for i, env := range want {
		encoded, err := storage.EncodeEnvelope(env)
		if err != nil {
			t.Fatalf("EncodeEnvelope %d: %v", i, err)
		}
		if string(items[i]) != string(encoded) {
			t.Fatalf("item %d: got %s, want %s", i, items[i], encoded)
		}
	}
}

func TestGetEventsAPIEmptyStoreReturnsEmptyArray(t *testing.T) {
	t.Parallel()

	application := newTestApp(
		t,
		storage.NewMemoryStore(uuid.NewRandom),
		testFrontend(),
	)
	rec := doRequest(t, application, http.MethodGet, "/api/events")

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusOK)
	}
	if got := readBody(t, rec); got != "[]" {
		t.Fatalf("body: got %q, want []", got)
	}
}

func TestEventsAPIRejectsNonGetMethods(t *testing.T) {
	t.Parallel()

	application := newTestApp(t, nil, testFrontend())

	rec := doRequest(t, application, http.MethodPost, "/api/events")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"status: got %d, want %d",
			rec.Code,
			http.StatusMethodNotAllowed,
		)
	}
	if got := rec.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("Allow: got %q, want GET", got)
	}
}

func TestPostRootStillIngestsAfterEventsAPIAdded(t *testing.T) {
	t.Parallel()

	store := storage.NewMemoryStore(uuid.NewRandom)
	application := newTestApp(t, store, testFrontend())
	body := mustMarshal(t, validPayload())

	rec := postJSON(t, application, "application/json", body)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusNoContent)
	}
	names, err := store.ObjectNames(context.Background())
	if err != nil {
		t.Fatalf("ObjectNames: %v", err)
	}
	if len(names) != 1 {
		t.Fatalf("stored objects: got %d, want 1", len(names))
	}
}

func TestEventsAPIDoesNotUseSPAFallback(t *testing.T) {
	t.Parallel()

	frontend := testFrontend()
	application := newTestApp(t, nil, frontend)
	rec := doRequest(t, application, http.MethodGet, "/api/events/extra")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusNotFound)
	}
	if got := readBody(t, rec); got == string(frontend["index.html"].Data) {
		t.Fatal("response must not be SPA index.html fallback")
	}
}

func TestGetEventsAPIReadFailureReturns500(t *testing.T) {
	t.Parallel()

	application := newTestApp(
		t,
		readFailingStore{err: errors.New("read failed")},
		testFrontend(),
	)
	rec := doRequest(t, application, http.MethodGet, "/api/events")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"status: got %d, want %d",
			rec.Code,
			http.StatusInternalServerError,
		)
	}
}