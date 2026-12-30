package gcpgcs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"strings"

	"cloud.google.com/go/storage"
	"github.com/urfave/cli/v3"
	"google.golang.org/api/option"
)

var _ cli.ValueSource = &ValueSource{}

// ValueSource retrieves values from a Google Cloud Storage object.
// It implements the cli.ValueSource interface.
type ValueSource struct {
	Bucket  string
	Object  string
	Options []option.ClientOption
}

// Object creates a new ValueSource for the given bucket and object name.
// Optional Google Cloud client configuration options can be provided.
func Object(bucket, object string, opts ...option.ClientOption) *ValueSource {
	return &ValueSource{
		Bucket:  bucket,
		Object:  object,
		Options: opts,
	}
}

// Objects is a helper function to encapsulate a number of ValueSource
// together as a ValueSourceChain. It expects GCS URIs in the format gs://bucket/object.
func Objects(uris ...string) cli.ValueSourceChain {
	sources := make([]cli.ValueSource, 0, len(uris))
	for _, uri := range uris {
		u, err := url.Parse(uri)
		if err != nil || u.Scheme != "gs" {
			continue
		}
		bucket := u.Host
		object := strings.TrimPrefix(u.Path, "/")
		if bucket != "" && object != "" {
			sources = append(sources, Object(bucket, object))
		}
	}
	return cli.NewValueSourceChain(sources...)
}

// Lookup retrieves the object content from Google Cloud Storage.
// It returns the object content as a string and a boolean indicating whether retrieval succeeded.
// An error is logged as a warning, unless the name is empty.
func (f *ValueSource) Lookup() (string, bool) {
	value, err := f.Fetch(context.Background())
	if err != nil && f.Bucket != "" && f.Object != "" {
		slog.Warn("gcpgcs: the object has not been read", slog.Any("error", err))
	}

	return value, err == nil
}

// Fetch retrieves the object content from Google Cloud Storage, as Lookup does,
// within the context, and returns the error when retrieval fails.
func (f *ValueSource) Fetch(ctx context.Context) (string, error) {
	if f.Bucket == "" || f.Object == "" {
		return "", errors.New("gcpgcs: empty bucket or object name")
	}

	client, err := storage.NewClient(ctx, f.Options...)
	if err != nil {
		return "", fmt.Errorf("gcpgcs: create client: %w", err)
	}
	defer client.Close()

	reader, err := client.Bucket(f.Bucket).Object(f.Object).NewReader(ctx)
	if err != nil {
		return "", fmt.Errorf("gcpgcs: open %q: %w", f, err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("gcpgcs: read %q: %w", f, err)
	}

	return string(data), nil
}

// String returns a string representation of the ValueSource.
func (f *ValueSource) String() string {
	return fmt.Sprintf("gs://%s/%s", f.Bucket, f.Object)
}

// GoString returns a Go-syntax representation of the ValueSource.
func (f *ValueSource) GoString() string {
	return fmt.Sprintf("&ValueSource{Bucket:%[1]q, Object:%[2]q}", f.Bucket, f.Object)
}
