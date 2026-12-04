package storage

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/google/uuid"
)

// EventsBucketEnv names the environment variable that selects GCS persistence.
// When unset, StoreFromEnv uses MemoryStore for local development and tests.
// Cloud Run must set it to the production bucket name.
const EventsBucketEnv = "OBSERVE_EVENTS_BUCKET"

// StoreFromEnv wires production or local storage from the process environment.
// An empty OBSERVE_EVENTS_BUCKET selects MemoryStore, except on Cloud Run
// (K_SERVICE set), where a missing bucket is a configuration error.
func StoreFromEnv(
	ctx context.Context,
	newUUID func() (uuid.UUID, error),
) (Store, error) {
	bucket := strings.TrimSpace(os.Getenv(EventsBucketEnv))
	if bucket == "" {
		if os.Getenv("K_SERVICE") != "" {
			return nil, fmt.Errorf(
				"storage: %s is required on Cloud Run",
				EventsBucketEnv,
			)
		}
		return NewMemoryStore(newUUID), nil
	}
	blobs, err := OpenGCSBucket(ctx, bucket)
	if err != nil {
		return nil, err
	}
	return NewGCSStore(blobs, newUUID), nil
}
