// Package storage provides storage for validated telemetry envelopes.
// The Store interface abstracts the underlying storage mechanism.
// Implementations encode envelopes as compact JSON objects.
//
// MemoryStore serves tests and local development. GCSStore serves production
// behind the same interface, selected by StoreFromEnv.
package storage

import (
	"context"

	"github.com/peterhoward42/dxact-observe/internal/event"
)

// Store stores validated telemetry envelopes.
type Store interface {
	// Save stores a validated envelope under a new object name.
	// It must not overwrite an existing object.
	Save(ctx context.Context, envelope event.Envelope) error
	// ObjectNames returns every stored object name in lexicographical order.
	ObjectNames(ctx context.Context) ([]string, error)
	// ReadMany loads objects concurrently when the implementation supports it
	// and returns validated envelopes in the same order as names.
	ReadMany(ctx context.Context, names []string) ([]event.Envelope, error)
}
