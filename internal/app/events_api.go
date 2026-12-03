package app

import (
	"encoding/json"
	"net/http"

	"github.com/peterhoward42/dxact-observe/internal/event"
	"github.com/peterhoward42/dxact-observe/internal/storage"
)

// eventsAPIPath is the same-origin URL the Svelte application uses to load
// stored events. It carries validated envelopes only, with no query logic.
const eventsAPIPath = "/api/events"

// handleEventsAPI serves GET /api/events as a JSON array of validated event
// envelopes. Other methods are rejected.
func (a *Application) handleEventsAPI(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	events, err := a.LoadStoredEvents(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	body, err := encodeEventsJSON(events)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

// encodeEventsJSON returns a JSON array of event objects using the same compact
// field order as stored objects.
func encodeEventsJSON(events []event.Envelope) ([]byte, error) {
	if len(events) == 0 {
		return []byte("[]"), nil
	}
	items := make([]json.RawMessage, len(events))
	for i, env := range events {
		encoded, err := storage.EncodeEnvelope(env)
		if err != nil {
			return nil, err
		}
		items[i] = encoded
	}
	return json.Marshal(items)
}