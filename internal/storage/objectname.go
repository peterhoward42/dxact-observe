package storage

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// EventsObjectPrefix is the GCS object-name root for telemetry envelopes.
// Pete created this folder in the production bucket; the code matches it.
const EventsObjectPrefix = "events-v1"

// BuildObjectName builds the storage object name for an event:
// events-v1/YYYY-MM-DD/<event-uuid>.json.
//
// The date is derived from the event time in UTC, not the save time.
// The caller must supply a fresh per-event UUID, not the proxy user ID.
func BuildObjectName(when time.Time, eventID uuid.UUID) string {
	date := when.UTC().Format("2006-01-02")
	return fmt.Sprintf(
		"%s/%s/%s.json",
		EventsObjectPrefix,
		date,
		eventID.String(),
	)
}
