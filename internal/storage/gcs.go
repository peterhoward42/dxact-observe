package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"cloud.google.com/go/storage"
	"cloud.google.com/go/storage/transfermanager"
	"github.com/google/uuid"
	"github.com/peterhoward42/dxact-observe/internal/event"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/iterator"
)

const gcsReadWorkers = 32

// GCSStore stores validated envelopes as one GCS object each under
// EventsObjectPrefix.
type GCSStore struct {
	bucket  BlobBucket
	newUUID func() (uuid.UUID, error)
}

// NewGCSStore returns a Store that reads and writes through bucket.
// newUUID must be non-nil; pass uuid.NewRandom for production.
func NewGCSStore(
	bucket BlobBucket,
	newUUID func() (uuid.UUID, error),
) *GCSStore {
	if bucket == nil {
		panic("storage: NewGCSStore bucket is nil")
	}
	if newUUID == nil {
		panic("storage: NewGCSStore newUUID is nil")
	}
	return &GCSStore{bucket: bucket, newUUID: newUUID}
}

// OpenGCSBucket creates a GCS client and returns a BlobBucket for bucketName.
// The caller does not close the client; it lives for the process lifetime.
func OpenGCSBucket(
	ctx context.Context,
	bucketName string,
) (BlobBucket, error) {
	bucketName = strings.TrimSpace(bucketName)
	if bucketName == "" {
		return nil, fmt.Errorf("storage: GCS bucket name is empty")
	}
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("storage: create GCS client: %w", err)
	}
	return &gcsBlobBucket{
		client:     client,
		bucketName: bucketName,
		handle:     client.Bucket(bucketName),
	}, nil
}

// Save encodes envelope and creates a new object under BuildObjectName.
func (g *GCSStore) Save(
	ctx context.Context,
	envelope event.Envelope,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	id, err := g.newUUID()
	if err != nil {
		return fmt.Errorf("mint event UUID: %w", err)
	}
	name := BuildObjectName(envelope.Time, id)
	body, err := EncodeEnvelope(envelope)
	if err != nil {
		return err
	}
	if err := g.bucket.CreateExclusive(ctx, name, body); err != nil {
		return err
	}
	return nil
}

// ObjectNames lists every object under EventsObjectPrefix in lexicographical
// order.
func (g *GCSStore) ObjectNames(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	prefix := EventsObjectPrefix + "/"
	listed, err := g.bucket.List(ctx, prefix)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(listed))
	for _, name := range listed {
		if IsEventObjectName(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}

// Read loads one object and returns its validated envelope.
func (g *GCSStore) Read(
	ctx context.Context,
	name string,
) (event.Envelope, error) {
	if err := ctx.Err(); err != nil {
		return event.Envelope{}, err
	}
	body, err := g.bucket.Read(ctx, name)
	if err != nil {
		return event.Envelope{}, err
	}
	envelope, err := event.Parse(body)
	if err != nil {
		return event.Envelope{}, fmt.Errorf(
			"decode stored object %s: %w",
			name,
			err,
		)
	}
	return envelope, nil
}

// ReadMany downloads and validates envelopes in request order.
func (g *GCSStore) ReadMany(
	ctx context.Context,
	names []string,
) ([]event.Envelope, error) {
	bodies, err := g.bucket.ReadMany(ctx, names)
	if err != nil {
		return nil, err
	}
	envelopes := make([]event.Envelope, len(names))
	for i, body := range bodies {
		envelope, err := event.Parse(body)
		if err != nil {
			return nil, fmt.Errorf(
				"decode stored object %s: %w",
				names[i],
				err,
			)
		}
		envelopes[i] = envelope
	}
	return envelopes, nil
}

type gcsBlobBucket struct {
	client     *storage.Client
	bucketName string
	handle     *storage.BucketHandle
}

func (b *gcsBlobBucket) CreateExclusive(
	ctx context.Context,
	object string,
	body []byte,
) error {
	writer := b.handle.Object(object).
		If(storage.Conditions{DoesNotExist: true}).
		NewWriter(ctx)
	writer.ContentType = "application/json"
	if _, err := writer.Write(body); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write GCS object %s: %w", object, err)
	}
	if err := writer.Close(); err != nil {
		if isPreconditionFailed(err) {
			return fmt.Errorf("object already exists: %s", object)
		}
		return fmt.Errorf("close GCS object %s: %w", object, err)
	}
	return nil
}

func (b *gcsBlobBucket) List(
	ctx context.Context,
	prefix string,
) ([]string, error) {
	it := b.handle.Objects(ctx, &storage.Query{Prefix: prefix})
	var names []string
	for {
		attrs, err := it.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("list GCS prefix %s: %w", prefix, err)
		}
		names = append(names, attrs.Name)
	}
	return names, nil
}

func (b *gcsBlobBucket) Read(
	ctx context.Context,
	object string,
) ([]byte, error) {
	reader, err := b.handle.Object(object).NewReader(ctx)
	if errors.Is(err, storage.ErrObjectNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("open GCS object %s: %w", object, err)
	}
	defer reader.Close()
	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read GCS object %s: %w", object, err)
	}
	return body, nil
}

func (b *gcsBlobBucket) ReadMany(
	ctx context.Context,
	objects []string,
) ([][]byte, error) {
	if len(objects) == 0 {
		return [][]byte{}, nil
	}

	downloader, err := transfermanager.NewDownloader(
		b.client,
		transfermanager.WithWorkers(gcsReadWorkers),
	)
	if err != nil {
		return nil, fmt.Errorf("create GCS downloader: %w", err)
	}

	buffers := make([]*transfermanager.DownloadBuffer, len(objects))
	for i, object := range objects {
		buffers[i] = transfermanager.NewDownloadBuffer(nil)
		if err := downloader.DownloadObject(
			ctx,
			&transfermanager.DownloadObjectInput{
				Bucket:      b.bucketName,
				Object:      object,
				Destination: buffers[i],
			},
		); err != nil {
			_, _ = downloader.WaitAndClose()
			return nil, fmt.Errorf("queue GCS object %s: %w", object, err)
		}
	}
	if _, err := downloader.WaitAndClose(); err != nil {
		return nil, err
	}

	bodies := make([][]byte, len(buffers))
	for i, buffer := range buffers {
		bodies[i] = buffer.Bytes()
	}
	return bodies, nil
}

func isPreconditionFailed(err error) bool {
	var apiErr *googleapi.Error
	return errors.As(err, &apiErr) &&
		apiErr.Code == http.StatusPreconditionFailed
}
