package app_test

import (
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/google/uuid"
	"github.com/peterhoward42/dxact-observe/internal/app"
	"github.com/peterhoward42/dxact-observe/internal/event"
	"github.com/peterhoward42/dxact-observe/internal/fixture/phase1"
	"github.com/peterhoward42/dxact-observe/internal/storage"
)

// Shared helpers for Application HTTP tests in this package.

const defaultTestIngestOrigin = "https://drawexact.click"

// failingStore is a Store that always returns err from Save.
type failingStore struct {
	err error
}

func (s failingStore) Save(
	ctx context.Context,
	envelope event.Envelope,
) error {
	return s.err
}

func (s failingStore) ObjectNames(
	ctx context.Context,
) ([]string, error) {
	if s.err != nil {
		return nil, s.err
	}
	return nil, nil
}

func (s failingStore) ReadMany(
	ctx context.Context,
	names []string,
) ([]event.Envelope, error) {
	if s.err != nil {
		return nil, s.err
	}
	return nil, nil
}

// newTestApp builds an Application for tests.
// A nil store or frontend is replaced with a memory store or testFrontend().
func newTestApp(
	t *testing.T,
	store storage.Store,
	frontend fs.FS,
) *app.Application {
	t.Helper()
	return newTestAppWithOrigins(t, store, frontend, nil)
}

func newTestAppWithOrigins(
	t *testing.T,
	store storage.Store,
	frontend fs.FS,
	origins []string,
) *app.Application {
	t.Helper()
	if store == nil {
		store = storage.NewMemoryStore(uuid.NewRandom)
	}
	if frontend == nil {
		frontend = testFrontend()
	}
	deps := app.Dependencies{
		Store:    store,
		Frontend: frontend,
	}
	if origins != nil {
		deps.IngestOrigins = app.NewIngestOriginPolicy(origins)
	}
	return app.NewApplication(deps)
}

// testFrontend is a minimal built-UI tree for FileServer tests.
// storeWithPhase1Fixtures saves every Phase 1 fixture envelope into a memory
// store using fixed event UUIDs so tests stay deterministic.
func storeWithPhase1Fixtures(t *testing.T) *storage.MemoryStore {
	t.Helper()
	fixtures, err := phase1.Events()
	if err != nil {
		t.Fatalf("phase1.Events: %v", err)
	}
	ids := make([]uuid.UUID, len(fixtures))
	for i := range ids {
		ids[i] = uuid.MustParse(
			"a1000000-0000-4000-8000-" + formatHexID(i),
		)
	}
	store := storage.NewMemoryStore(fixedEventIDs(t, ids...))
	for _, env := range fixtures {
		if err := store.Save(context.Background(), env); err != nil {
			t.Fatalf("Save fixture: %v", err)
		}
	}
	return store
}

func fixedEventIDs(t *testing.T, ids ...uuid.UUID) func() (uuid.UUID, error) {
	t.Helper()
	var mu sync.Mutex
	next := 0
	return func() (uuid.UUID, error) {
		mu.Lock()
		defer mu.Unlock()
		if next >= len(ids) {
			t.Fatalf("fixedEventIDs: no more ids")
		}
		id := ids[next]
		next++
		return id, nil
	}
}

func formatHexID(n int) string {
	const digits = "0123456789abcdef"
	buf := make([]byte, 12)
	for i := 11; i >= 0; i-- {
		buf[i] = digits[n%16]
		n /= 16
	}
	return string(buf)
}

func testFrontend() fstest.MapFS {
	return fstest.MapFS{
		"index.html": &fstest.MapFile{
			Data: []byte("<!doctype html><title>Hello</title>"),
		},
		"assets/app.js": &fstest.MapFile{
			Data: []byte("console.log('hi')"),
		},
	}
}

// validPayload returns a new valid envelope map for one test to mutate.
func phase1FixtureEvents(t *testing.T) []event.Envelope {
	t.Helper()
	events, err := phase1.Events()
	if err != nil {
		t.Fatalf("phase1.Events: %v", err)
	}
	return events
}

func validPayload() map[string]any {
	return map[string]any{
		"time":           "2026-11-24T08:45:12.345Z",
		"type":           "Application opened",
		"proxy_user_id":  "8e6a4c1d-5f29-4e83-9e10-42bd735af0c2",
		"schema_version": event.SchemaVersion,
		"params": map[string]any{
			"experience": "editor",
			"arrival":    "plain",
		},
	}
}

func mustMarshal(t *testing.T, value any) []byte {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	return body
}

// postJSON issues POST / with the given Content-Type and body.
// An empty contentType omits the header so missing-type cases can be tested.
func postJSON(
	t *testing.T,
	handler http.Handler,
	contentType string,
	body []byte,
) *httptest.ResponseRecorder {
	t.Helper()
	return postJSONWithOrigin(
		t,
		handler,
		contentType,
		body,
		defaultTestIngestOrigin,
	)
}

func postJSONWithOrigin(
	t *testing.T,
	handler http.Handler,
	contentType string,
	body []byte,
	origin string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(
		http.MethodPost,
		"/",
		strings.NewReader(string(body)),
	)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func optionsRoot(
	t *testing.T,
	handler http.Handler,
	origin string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodOptions, "/", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// doRequest issues a body-less HTTP request of the given method and path.
func doRequest(
	t *testing.T,
	handler http.Handler,
	method, path string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func readBody(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	body, err := io.ReadAll(rec.Result().Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(body)
}
