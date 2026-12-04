package storage

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// EventsObjectPrefix is the GCS object-name root for telemetry envelopes.
// Pete created this folder in the production bucket; the code matches it.
const EventsObjectPrefix = "events-v1"

const eventObjectDateLayout = "2006-01-02"

// BuildObjectName builds the storage object name for an event:
// events-v1/YYYY-MM-DD/<event-uuid>.json.
//
// The date is derived from the event time in UTC, not the save time.
// The caller must supply a fresh per-event UUID, not the proxy user ID.
func BuildObjectName(when time.Time, eventID uuid.UUID) string {
	date := when.UTC().Format(eventObjectDateLayout)
	return fmt.Sprintf(
		"%s/%s/%s.json",
		EventsObjectPrefix,
		date,
		eventID.String(),
	)
}

// IsEventObjectName reports whether name is a canonical event object path
// produced by BuildObjectName. Console "folder" placeholders such as
// events-v1/ and other prefix neighbours are rejected.
func IsEventObjectName(name string) bool {
	prefix := EventsObjectPrefix + "/"
	rest, ok := strings.CutPrefix(name, prefix)
	if !ok || rest == "" {
		return false
	}
	date, file, ok := strings.Cut(rest, "/")
	if !ok || date == "" || file == "" || strings.Contains(file, "/") {
		return false
	}
	idText, ok := strings.CutSuffix(file, ".json")
	if !ok || idText == "" {
		return false
	}
	when, err := time.Parse(eventObjectDateLayout, date)
	if err != nil {
		return false
	}
	id, err := uuid.Parse(idText)
	if err != nil {
		return false
	}
	return BuildObjectName(when, id) == name
}
