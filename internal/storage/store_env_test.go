package storage_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/peterhoward42/dxact-observe/internal/storage"
)

func TestStoreFromEnvUsesMemoryWhenBucketUnset(t *testing.T) {
	t.Setenv(storage.EventsBucketEnv, "")
	t.Setenv("K_SERVICE", "")

	store, err := storage.StoreFromEnv(
		context.Background(),
		fixedIDs(t, uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")),
	)
	if err != nil {
		t.Fatalf("StoreFromEnv: %v", err)
	}
	if _, ok := store.(*storage.MemoryStore); !ok {
		t.Fatalf("StoreFromEnv type: got %T, want *MemoryStore", store)
	}
}

func TestStoreFromEnvRequiresBucketOnCloudRun(t *testing.T) {
	t.Setenv(storage.EventsBucketEnv, "")
	t.Setenv("K_SERVICE", "dxact-observe-git")

	_, err := storage.StoreFromEnv(
		context.Background(),
		fixedIDs(t, uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")),
	)
	if err == nil {
		t.Fatal("StoreFromEnv: expected error when Cloud Run lacks bucket")
	}
	if !strings.Contains(err.Error(), storage.EventsBucketEnv) {
		t.Fatalf("error %q should name %s", err.Error(), storage.EventsBucketEnv)
	}
	if !strings.Contains(err.Error(), "Cloud Run") {
		t.Fatalf("error %q should mention Cloud Run", err.Error())
	}
}
