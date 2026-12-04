package storage_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/peterhoward42/dxact-observe/internal/storage"
)

// This file pins MemoryStore.ObjectNames and MemoryStore.Read: lexicographic
// listing, validated decode, missing objects, cancelled context, and corrupt
// stored bodies.

func TestMemoryStoreObjectNamesIsLexicographic(t *testing.T) {
	t.Parallel()

	ids := []uuid.UUID{
		uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
		uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
		uuid.MustParse("7c9e6679-7425-40de-944b-e07fc1f90ae7"),
	}
	store := storage.NewMemoryStore(fixedIDs(t, ids...))
	envelope := validEnvelope(t)

	dates := []string{
		"2026-11-26T10:00:00.000Z",
		"2026-11-27T09:00:00.000Z",
		"2026-11-28T09:00:00.000Z",
	}
	for _, when := range dates {
		env := envelope
		env.Time = mustParseTime(t, when)
		if err := store.Save(context.Background(), env); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}

	names, err := store.ObjectNames(context.Background())
	if err != nil {
		t.Fatalf("ObjectNames: %v", err)
	}
	if len(names) != 3 {
		t.Fatalf("name count: got %d, want 3", len(names))
	}
	for i := 1; i < len(names); i++ {
		if names[i] < names[i-1] {
			t.Fatalf("names not sorted: %v", names)
		}
	}
}

func TestMemoryStoreReadReturnsValidatedEnvelope(t *testing.T) {
	t.Parallel()

	eventID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	store := storage.NewMemoryStore(fixedIDs(t, eventID))
	envelope := validEnvelope(t)
	if err := store.Save(context.Background(), envelope); err != nil {
		t.Fatalf("Save: %v", err)
	}
	name := storage.BuildObjectName(envelope.Time, eventID)

	got, err := store.Read(context.Background(), name)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got.Type != envelope.Type || got.ProxyUserID != envelope.ProxyUserID {
		t.Fatalf("Read envelope: got %+v, want type/proxy match", got)
	}
	if !got.Time.Equal(envelope.Time) {
		t.Fatalf("Read time: got %s, want %s", got.Time, envelope.Time)
	}
}

func TestMemoryStoreReadMissingObject(t *testing.T) {
	t.Parallel()

	store := storage.NewMemoryStore(fixedIDs(
		t,
		uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
	))
	_, err := store.Read(context.Background(), "events-v1/2099-01-01/none.json")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Read missing: got %v, want ErrNotFound", err)
	}
}

func TestMemoryStoreReadRejectsCorruptBody(t *testing.T) {
	t.Parallel()

	eventID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	store := storage.NewMemoryStore(fixedIDs(t, eventID))
	envelope := validEnvelope(t)
	if err := store.Save(context.Background(), envelope); err != nil {
		t.Fatalf("Save: %v", err)
	}
	name := storage.BuildObjectName(envelope.Time, eventID)

	if !store.ReplaceBody(name, []byte(`{"time":`)) {
		t.Fatalf("ReplaceBody(%q): missing", name)
	}

	_, err := store.Read(context.Background(), name)
	if err == nil {
		t.Fatal("Read corrupt: expected error")
	}
}

func TestMemoryStoreObjectNamesHonoursCancelledContext(t *testing.T) {
	t.Parallel()

	store := storage.NewMemoryStore(fixedIDs(
		t,
		uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
	))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := store.ObjectNames(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ObjectNames: got %v, want context.Canceled", err)
	}
}