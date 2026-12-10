package storage_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/peterhoward42/dxact-observe/internal/event"
	"github.com/peterhoward42/dxact-observe/internal/storage"
)

// GCSStore tests use MemoryBlobBucket so behaviour stays deterministic
// without cloud credentials.

func TestGCSStoreSaveStoresEncodedEnvelopeUnderObjectName(t *testing.T) {
	t.Parallel()

	eventID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	blobs := storage.NewMemoryBlobBucket()
	store := storage.NewGCSStore(blobs, fixedIDs(t, eventID))
	envelope := validEnvelope(t)
	wantName := storage.BuildObjectName(envelope.Time, eventID)
	wantBody, err := storage.EncodeEnvelope(envelope)
	if err != nil {
		t.Fatalf("EncodeEnvelope: %v", err)
	}

	if err := store.Save(context.Background(), envelope); err != nil {
		t.Fatalf("Save: %v", err)
	}

	gotBody, err := blobs.Read(context.Background(), wantName)
	if err != nil {
		t.Fatalf("Read blob: %v", err)
	}
	if string(gotBody) != string(wantBody) {
		t.Fatalf("stored body: got %s, want %s", gotBody, wantBody)
	}
	names, err := store.ObjectNames(context.Background())
	if err != nil {
		t.Fatalf("ObjectNames: %v", err)
	}
	if len(names) != 1 || names[0] != wantName {
		t.Fatalf("ObjectNames: got %v, want [%s]", names, wantName)
	}
}

func TestGCSStoreSaveRejectsDuplicateObjectName(t *testing.T) {
	t.Parallel()

	eventID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	store := storage.NewGCSStore(
		storage.NewMemoryBlobBucket(),
		fixedIDs(t, eventID, eventID),
	)
	envelope := validEnvelope(t)

	if err := store.Save(context.Background(), envelope); err != nil {
		t.Fatalf("Save first: %v", err)
	}
	err := store.Save(context.Background(), envelope)
	if err == nil {
		t.Fatal("Save second: accepted duplicate object name")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("error %q does not mention already exists", err.Error())
	}
}

func TestGCSStoreObjectNamesUsesPrefixAndIsLexicographic(t *testing.T) {
	t.Parallel()

	ids := []uuid.UUID{
		uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
		uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
	}
	blobs := storage.NewMemoryBlobBucket()
	store := storage.NewGCSStore(blobs, fixedIDs(t, ids...))
	envelope := validEnvelope(t)

	for _, when := range []string{
		"2026-11-26T10:00:00.000Z",
		"2026-11-28T09:00:00.000Z",
	} {
		env := envelope
		env.Time = mustParseTime(t, when)
		if err := store.Save(context.Background(), env); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	blobs.PutUnchecked("other/ignore.json", []byte(`{}`))
	// Console "folder" placeholder under the events prefix must not be listed.
	blobs.PutUnchecked(storage.EventsObjectPrefix+"/", nil)

	names, err := store.ObjectNames(context.Background())
	if err != nil {
		t.Fatalf("ObjectNames: %v", err)
	}
	if len(names) != 2 {
		t.Fatalf("name count: got %d, want 2", len(names))
	}
	for _, name := range names {
		if !storage.IsEventObjectName(name) {
			t.Fatalf("ObjectNames returned non-event name %q", name)
		}
	}
	if names[0] > names[1] {
		t.Fatalf("names not sorted: %v", names)
	}
}

func TestGCSStoreReadReturnsValidatedEnvelope(t *testing.T) {
	t.Parallel()

	eventID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	store := storage.NewGCSStore(
		storage.NewMemoryBlobBucket(),
		fixedIDs(t, eventID),
	)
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
}

func TestGCSStoreReadManyPreservesRequestedOrder(t *testing.T) {
	t.Parallel()

	ids := []uuid.UUID{
		uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
		uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
	}
	store := storage.NewGCSStore(
		storage.NewMemoryBlobBucket(),
		fixedIDs(t, ids...),
	)
	envelopes := []event.Envelope{validEnvelope(t), validEnvelope(t)}
	envelopes[1].Time = mustParseTime(t, "2026-11-25T08:45:12.345Z")
	for _, envelope := range envelopes {
		if err := store.Save(context.Background(), envelope); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	names := []string{
		storage.BuildObjectName(envelopes[1].Time, ids[1]),
		storage.BuildObjectName(envelopes[0].Time, ids[0]),
	}

	got, err := store.ReadMany(context.Background(), names)
	if err != nil {
		t.Fatalf("ReadMany: %v", err)
	}
	if len(got) != len(names) {
		t.Fatalf("event count: got %d, want %d", len(got), len(names))
	}
	if !got[0].Time.Equal(envelopes[1].Time) ||
		!got[1].Time.Equal(envelopes[0].Time) {
		t.Fatalf(
			"order: got [%s, %s], want requested order",
			got[0].Time,
			got[1].Time,
		)
	}
}

func TestGCSStoreReadMissingObject(t *testing.T) {
	t.Parallel()

	store := storage.NewGCSStore(
		storage.NewMemoryBlobBucket(),
		fixedIDs(t, uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")),
	)
	_, err := store.Read(
		context.Background(),
		"events-v1/2099-01-01/none.json",
	)
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Read missing: got %v, want ErrNotFound", err)
	}
}

func TestGCSStoreReadRejectsCorruptBody(t *testing.T) {
	t.Parallel()

	eventID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	blobs := storage.NewMemoryBlobBucket()
	store := storage.NewGCSStore(blobs, fixedIDs(t, eventID))
	envelope := validEnvelope(t)
	if err := store.Save(context.Background(), envelope); err != nil {
		t.Fatalf("Save: %v", err)
	}
	name := storage.BuildObjectName(envelope.Time, eventID)
	if !blobs.ReplaceBody(name, []byte(`{"time":`)) {
		t.Fatalf("ReplaceBody(%q): missing", name)
	}

	_, err := store.Read(context.Background(), name)
	if err == nil {
		t.Fatal("Read corrupt: expected error")
	}
}

func TestGCSStoreSaveHonoursCancelledContext(t *testing.T) {
	t.Parallel()

	store := storage.NewGCSStore(
		storage.NewMemoryBlobBucket(),
		fixedIDs(t, uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")),
	)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := store.Save(ctx, validEnvelope(t))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Save cancelled context: got %v, want context.Canceled", err)
	}
}
