package storage

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// MemoryBlobBucket is an in-memory BlobBucket for GCSStore tests. Production
// code uses the real GCS adapter instead.
type MemoryBlobBucket struct {
	mu      sync.Mutex
	objects map[string][]byte
}

// NewMemoryBlobBucket returns an empty in-memory BlobBucket.
func NewMemoryBlobBucket() *MemoryBlobBucket {
	return &MemoryBlobBucket{objects: make(map[string][]byte)}
}

// CreateExclusive stores body under object when the name is free.
func (m *MemoryBlobBucket) CreateExclusive(
	ctx context.Context,
	object string,
	body []byte,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.objects[object]; exists {
		return fmt.Errorf("object already exists: %s", object)
	}
	m.objects[object] = append([]byte(nil), body...)
	return nil
}

// List returns names that start with prefix.
func (m *MemoryBlobBucket) List(
	ctx context.Context,
	prefix string,
) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var names []string
	for name := range m.objects {
		if strings.HasPrefix(name, prefix) {
			names = append(names, name)
		}
	}
	return names, nil
}

// Read returns a copy of the object body, or ErrNotFound.
func (m *MemoryBlobBucket) Read(
	ctx context.Context,
	object string,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	body, ok := m.objects[object]
	if !ok {
		return nil, ErrNotFound
	}
	return append([]byte(nil), body...), nil
}

// ReadMany returns copies of object bodies in request order.
func (m *MemoryBlobBucket) ReadMany(
	ctx context.Context,
	objects []string,
) ([][]byte, error) {
	bodies := make([][]byte, len(objects))
	for i, object := range objects {
		body, err := m.Read(ctx, object)
		if err != nil {
			return nil, err
		}
		bodies[i] = body
	}
	return bodies, nil
}

// ReplaceBody overwrites an existing object for corrupt-body tests.
func (m *MemoryBlobBucket) ReplaceBody(name string, body []byte) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.objects[name]; !ok {
		return false
	}
	m.objects[name] = append([]byte(nil), body...)
	return true
}

// PutUnchecked stores an object without the exclusive-create check. Tests use
// it to place objects outside EventsObjectPrefix.
func (m *MemoryBlobBucket) PutUnchecked(name string, body []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objects[name] = append([]byte(nil), body...)
}
