package app_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/peterhoward42/dxact-observe/internal/app"
	"github.com/peterhoward42/dxact-observe/internal/event"
	"github.com/peterhoward42/dxact-observe/internal/storage"
)

// This file pins the POST / ingest contract for Application: CORS, body
// limits, content type, envelope and Phase 1 param validation, storage of
// the re-encoded envelope, and status codes. Tests drive Application with a
// memory Store; they do not start the Functions Framework.

const testDrawExactOrigin = "https://drawexact.click"

// TestPostAcceptsValidEnvelope checks the happy path end to end: 204, empty
// body, stored object name and compact JSON.
func TestPostAcceptsValidEnvelope(t *testing.T) {
	t.Parallel()

	// Fixed event UUID so the expected object name is deterministic.
	eventID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	store := storage.NewMemoryStore(func() (uuid.UUID, error) {
		return eventID, nil
	})
	application := app.NewApplication(app.Dependencies{
		Store:    store,
		Frontend: testFrontend(),
	})
	body := mustMarshal(t, validPayload())

	rec := postJSON(t, application, "application/json", body)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusNoContent)
	}
	if got := readBody(t, rec); got != "" {
		t.Fatalf("body: got %q, want empty", got)
	}

	envelope, err := event.Parse(body)
	if err != nil {
		t.Fatalf("Parse fixture: %v", err)
	}
	wantName := storage.BuildObjectName(envelope.Time, eventID)
	names, err := store.ObjectNames(context.Background())
	if err != nil {
		t.Fatalf("ObjectNames: %v", err)
	}
	if len(names) != 1 || names[0] != wantName {
		t.Fatalf("ObjectNames: got %v, want [%s]", names, wantName)
	}
	stored, ok := store.GetBody(wantName)
	if !ok {
		t.Fatalf("GetBody(%q): missing", wantName)
	}
	want, err := storage.EncodeEnvelope(envelope)
	if err != nil {
		t.Fatalf("EncodeEnvelope: %v", err)
	}
	if string(stored) != string(want) {
		t.Fatalf("stored body: got %s, want %s", stored, want)
	}
}

// TestPostAcceptsJSONContentTypeWithCharset checks that an optional
// charset=utf-8 suffix on application/json is still accepted.
func TestPostAcceptsJSONContentTypeWithCharset(t *testing.T) {
	t.Parallel()

	store := storage.NewMemoryStore(uuid.NewRandom)
	application := newTestApp(t, store, nil)
	body := mustMarshal(t, validPayload())

	rec := postJSON(
		t,
		application,
		"application/json; charset=utf-8",
		body,
	)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusNoContent)
	}
	names, err := store.ObjectNames(context.Background())
	if err != nil {
		t.Fatalf("ObjectNames: %v", err)
	}
	if got := len(names); got != 1 {
		t.Fatalf("stored objects: got %d, want 1", got)
	}
}

// TestPostRejectsWrongContentType checks that non-JSON media types return
// 415 and leave the store empty.
func TestPostRejectsWrongContentType(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		contentType string
	}{
		{name: "missing", contentType: ""},
		{name: "text plain", contentType: "text/plain"},
		{name: "json subtype", contentType: "application/jsonx"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			store := storage.NewMemoryStore(uuid.NewRandom)
			application := newTestApp(t, store, nil)
			body := mustMarshal(t, validPayload())

			rec := postJSON(t, application, tc.contentType, body)

			if rec.Code != http.StatusUnsupportedMediaType {
				t.Fatalf(
					"status: got %d, want %d",
					rec.Code,
					http.StatusUnsupportedMediaType,
				)
			}
			names, err := store.ObjectNames(context.Background())
			if err != nil {
				t.Fatalf("ObjectNames: %v", err)
			}
			if got := len(names); got != 0 {
				t.Fatalf("stored objects: got %d, want 0", got)
			}
		})
	}
}

// TestPostRejectsInvalidEnvelope checks that bad JSON or a bad envelope
// returns 400 and does not store anything. Detailed envelope rules live in
// internal/event tests; here we only sample that Application maps them to 400.
func TestPostRejectsInvalidEnvelope(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		body []byte
	}{
		{
			name: "malformed JSON",
			body: []byte(`{"time":`),
		},
		{
			name: "missing type",
			body: mustMarshal(t, func() map[string]any {
				payload := validPayload()
				delete(payload, "type")
				return payload
			}()),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			store := storage.NewMemoryStore(uuid.NewRandom)
			application := newTestApp(t, store, nil)

			rec := postJSON(t, application, "application/json", tc.body)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf(
					"status: got %d, want %d",
					rec.Code,
					http.StatusBadRequest,
				)
			}
			names, err := store.ObjectNames(context.Background())
			if err != nil {
				t.Fatalf("ObjectNames: %v", err)
			}
			if got := len(names); got != 0 {
				t.Fatalf("stored objects: got %d, want 0", got)
			}
		})
	}
}

// TestPostStorageFailureReturnsInternalServerError checks that a Store.Save
// error becomes HTTP 500.
func TestPostStorageFailureReturnsInternalServerError(t *testing.T) {
	t.Parallel()

	application := newTestApp(
		t,
		failingStore{err: errors.New("disk full")},
		nil,
	)
	body := mustMarshal(t, validPayload())

	rec := postJSON(t, application, "application/json", body)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"status: got %d, want %d",
			rec.Code,
			http.StatusInternalServerError,
		)
	}
}

// TestOptionsPreflightAllowedOrigin checks CORS preflight for an allowed
// DrawExact origin.
func TestOptionsPreflightAllowedOrigin(t *testing.T) {
	t.Parallel()

	application := newTestAppWithOrigins(
		t,
		nil,
		nil,
		[]string{testDrawExactOrigin},
	)
	rec := optionsRoot(t, application, testDrawExactOrigin)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusNoContent)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != testDrawExactOrigin {
		t.Fatalf("Allow-Origin: got %q, want %q", got, testDrawExactOrigin)
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Fatal("Allow-Methods: missing")
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); got == "" {
		t.Fatal("Allow-Headers: missing")
	}
}

// TestOptionsPreflightRejectsUnknownOrigin checks that preflight does not
// reflect arbitrary origins.
func TestOptionsPreflightRejectsUnknownOrigin(t *testing.T) {
	t.Parallel()

	application := newTestAppWithOrigins(
		t,
		nil,
		nil,
		[]string{testDrawExactOrigin},
	)
	rec := optionsRoot(t, application, "https://evil.example")

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusForbidden)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Allow-Origin: got %q, want empty", got)
	}
}

// TestPostRejectsMissingOrigin checks that POST without Origin is forbidden and
// does not reach storage.
func TestPostRejectsMissingOrigin(t *testing.T) {
	t.Parallel()

	store := storage.NewMemoryStore(uuid.NewRandom)
	application := newTestAppWithOrigins(
		t,
		store,
		nil,
		[]string{testDrawExactOrigin},
	)
	body := mustMarshal(t, validPayload())

	req := httptest.NewRequest(
		http.MethodPost,
		"/",
		strings.NewReader(string(body)),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	application.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusForbidden)
	}
	names, err := store.ObjectNames(context.Background())
	if err != nil {
		t.Fatalf("ObjectNames: %v", err)
	}
	if len(names) != 0 {
		t.Fatalf("stored objects: got %d, want 0", len(names))
	}
}

// TestPostRejectsDisallowedOrigin checks that POST from an unknown origin is
// forbidden and does not store.
func TestPostRejectsDisallowedOrigin(t *testing.T) {
	t.Parallel()

	store := storage.NewMemoryStore(uuid.NewRandom)
	application := newTestAppWithOrigins(
		t,
		store,
		nil,
		[]string{testDrawExactOrigin},
	)
	body := mustMarshal(t, validPayload())

	rec := postJSONWithOrigin(
		t,
		application,
		"application/json",
		body,
		"https://evil.example",
	)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusForbidden)
	}
	names, err := store.ObjectNames(context.Background())
	if err != nil {
		t.Fatalf("ObjectNames: %v", err)
	}
	if len(names) != 0 {
		t.Fatalf("stored objects: got %d, want 0", len(names))
	}
}

// TestPostReflectsAllowedOrigin sets Access-Control-Allow-Origin on success.
func TestPostReflectsAllowedOrigin(t *testing.T) {
	t.Parallel()

	application := newTestAppWithOrigins(
		t,
		nil,
		nil,
		[]string{testDrawExactOrigin},
	)
	body := mustMarshal(t, validPayload())

	rec := postJSONWithOrigin(
		t,
		application,
		"application/json",
		body,
		testDrawExactOrigin,
	)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusNoContent)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != testDrawExactOrigin {
		t.Fatalf("Allow-Origin: got %q, want %q", got, testDrawExactOrigin)
	}
}

// TestPostRejectsOversizedBody checks the ingest request size limit.
func TestPostRejectsOversizedBody(t *testing.T) {
	t.Parallel()

	store := storage.NewMemoryStore(uuid.NewRandom)
	application := newTestApp(t, store, nil)
	payload := validPayload()
	payload["proxy_user_id"] = strings.Repeat("a", 20_000)
	body := mustMarshal(t, payload)

	rec := postJSON(t, application, "application/json", body)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf(
			"status: got %d, want %d",
			rec.Code,
			http.StatusRequestEntityTooLarge,
		)
	}
	names, err := store.ObjectNames(context.Background())
	if err != nil {
		t.Fatalf("ObjectNames: %v", err)
	}
	if len(names) != 0 {
		t.Fatalf("stored objects: got %d, want 0", len(names))
	}
}

// TestPostRejectsUnknownEventType checks Phase 1 ingest contract validation.
func TestPostRejectsUnknownEventType(t *testing.T) {
	t.Parallel()

	store := storage.NewMemoryStore(uuid.NewRandom)
	application := newTestApp(t, store, nil)
	payload := validPayload()
	payload["type"] = "Visit ended"
	body := mustMarshal(t, payload)

	rec := postJSON(t, application, "application/json", body)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

// TestPostRejectsInvalidApplicationOpenedParams checks arrival and experience.
func TestPostRejectsInvalidApplicationOpenedParams(t *testing.T) {
	t.Parallel()

	store := storage.NewMemoryStore(uuid.NewRandom)
	application := newTestApp(t, store, nil)
	payload := validPayload()
	params := payload["params"].(map[string]any)
	params["arrival"] = "link"
	body := mustMarshal(t, payload)

	rec := postJSON(t, application, "application/json", body)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

// TestPostAcceptsPhase1FixtureCorpus checks every shared fixture envelope.
func TestPostAcceptsPhase1FixtureCorpus(t *testing.T) {
	t.Parallel()

	store := storage.NewMemoryStore(uuid.NewRandom)
	application := newTestApp(t, store, nil)

	for _, env := range phase1FixtureEvents(t) {
		body, err := storage.EncodeEnvelope(env)
		if err != nil {
			t.Fatalf("EncodeEnvelope: %v", err)
		}
		rec := postJSON(t, application, "application/json", body)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status for %s: got %d", env.Type, rec.Code)
		}
	}
}

// TestPostOutsideRootIsMethodNotAllowed checks that ingest is POST / only.
// A POST to another path is 405 with Allow listing GET and HEAD (not POST).
func TestPostOutsideRootIsMethodNotAllowed(t *testing.T) {
	t.Parallel()

	application := newTestApp(t, nil, nil)
	body := mustMarshal(t, validPayload())
	req := httptest.NewRequest(
		http.MethodPost,
		"/events",
		strings.NewReader(string(body)),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	application.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"status: got %d, want %d",
			rec.Code,
			http.StatusMethodNotAllowed,
		)
	}
	if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
		t.Fatalf("Allow: got %q, want %q", got, "GET, HEAD")
	}
}
