package storage

import "context"

// BlobBucket is the object-store surface GCSStore needs. Production wraps a
// GCS bucket; tests use an in-memory fake so GCS behaviour stays deterministic
// without cloud credentials.
type BlobBucket interface {
	// CreateExclusive writes body at object and fails when the name exists.
	CreateExclusive(ctx context.Context, object string, body []byte) error
	// List returns every object name under prefix, in any order.
	List(ctx context.Context, prefix string) ([]string, error)
	// Read returns the object body, or ErrNotFound when it is missing.
	Read(ctx context.Context, object string) ([]byte, error)
	// ReadMany returns bodies in the same order as objects.
	ReadMany(ctx context.Context, objects []string) ([][]byte, error)
}
