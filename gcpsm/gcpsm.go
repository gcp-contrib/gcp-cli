package gcpsm

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"github.com/urfave/cli/v3"
	"google.golang.org/api/option"

	"github.com/gcp-contrib/gcp-cli/internal/gcp"
)

var _ cli.ValueSource = &ValueSource{}

// ValueSource retrieves values from Google Cloud Secret Manager.
// It implements the cli.ValueSource interface.
type ValueSource struct {
	Name    string
	Options []option.ClientOption
}

// Secret creates a new ValueSource for the given secret identifier or resource name.
// Optional Google Cloud client configuration options can be provided.
func Secret(name string, opts ...option.ClientOption) *ValueSource {
	return &ValueSource{
		Name:    name,
		Options: opts,
	}
}

// Secrets is a helper function to encapsulate a number of ValueSource
// together as a ValueSourceChain.
func Secrets(names ...string) cli.ValueSourceChain {
	sources := make([]cli.ValueSource, len(names))
	for i, name := range names {
		sources[i] = Secret(name)
	}
	return cli.NewValueSourceChain(sources...)
}

// Lookup retrieves the secret value from Google Cloud Secret Manager.
// It returns the secret payload and a boolean indicating whether retrieval succeeded.
// An error is logged as a warning, unless the name is empty.
func (f *ValueSource) Lookup() (string, bool) {
	value, err := f.Fetch(context.Background())
	if err != nil && f.Name != "" {
		slog.Warn("gcpsm: the secret has not been read", slog.Any("error", err))
	}

	return value, err == nil
}

// Fetch retrieves the secret value from Google Cloud Secret Manager, as Lookup
// does, within the context, and returns the error when retrieval fails.
func (f *ValueSource) Fetch(ctx context.Context) (string, error) {
	resourceName, location, err := resolveSecretVersionName(ctx, f.Name, gcp.ResolveProjectID)
	if err != nil {
		return "", err
	}

	var opts []option.ClientOption
	if location != "" && location != "global" {
		opts = append(opts, option.WithEndpoint(fmt.Sprintf("secretmanager.%s.rep.googleapis.com:443", location)))
	}
	opts = append(opts, f.Options...)

	client, err := secretmanager.NewClient(ctx, opts...)
	if err != nil {
		return "", fmt.Errorf("gcpsm: create client: %w", err)
	}
	defer client.Close()

	resp, err := client.AccessSecretVersion(ctx, &secretmanagerpb.AccessSecretVersionRequest{
		Name: resourceName,
	})
	if err != nil {
		return "", fmt.Errorf("gcpsm: access %q: %w", resourceName, err)
	}
	if resp.GetPayload() == nil {
		return "", fmt.Errorf("gcpsm: access %q: no payload", resourceName)
	}

	return string(resp.GetPayload().GetData()), nil
}

// String returns a string representation of the ValueSource.
func (f *ValueSource) String() string {
	return fmt.Sprintf("secret %[1]q", f.Name)
}

// GoString returns a Go-syntax representation of the ValueSource.
func (f *ValueSource) GoString() string {
	return fmt.Sprintf("&ValueSource{Name:%[1]q}", f.Name)
}

func resolveSecretVersionName(
	ctx context.Context,
	raw string,
	resolveProject func(context.Context) (string, error),
) (resourceName, location string, err error) {
	trimmed := strings.Trim(strings.TrimSpace(raw), "/")
	if trimmed == "" {
		return "", "", errors.New("gcpsm: empty secret name")
	}

	parts := strings.Split(trimmed, "/")
	if gcp.HasEmptySegment(parts) {
		return "", "", fmt.Errorf("gcpsm: invalid secret name %q", raw)
	}

	var project, secret, version string

	switch parts[0] {
	case "projects":
		switch {
		case len(parts) == 8 && parts[2] == "locations" && parts[4] == "secrets" && parts[6] == "versions":
			project, location, secret, version = parts[1], parts[3], parts[5], parts[7]
		case len(parts) == 6 && parts[2] == "locations" && parts[4] == "secrets":
			project, location, secret, version = parts[1], parts[3], parts[5], "latest"
		case len(parts) == 6 && parts[2] == "secrets" && parts[4] == "versions":
			project, secret, version = parts[1], parts[3], parts[5]
		case len(parts) == 4 && parts[2] == "secrets":
			project, secret, version = parts[1], parts[3], "latest"
		default:
			return "", "", fmt.Errorf("gcpsm: invalid secret resource path %q", raw)
		}
	case "locations":
		switch {
		case len(parts) == 6 && parts[2] == "secrets" && parts[4] == "versions":
			location, secret, version = parts[1], parts[3], parts[5]
		case len(parts) == 4 && parts[2] == "secrets":
			location, secret, version = parts[1], parts[3], "latest"
		default:
			return "", "", fmt.Errorf("gcpsm: invalid secret location path %q", raw)
		}
	case "secrets":
		switch {
		case len(parts) == 4 && parts[2] == "versions":
			secret, version = parts[1], parts[3]
		case len(parts) == 2:
			secret, version = parts[1], "latest"
		default:
			return "", "", fmt.Errorf("gcpsm: invalid secret path %q", raw)
		}
	default:
		switch {
		case len(parts) == 1:
			secret, version = parts[0], "latest"
		case len(parts) == 3 && parts[1] == "versions":
			secret, version = parts[0], parts[2]
		default:
			return "", "", fmt.Errorf("gcpsm: invalid secret identifier %q", raw)
		}
	}

	if project == "" {
		project, err = resolveProject(ctx)
		if err != nil {
			return "", "", err
		}
	}

	if location != "" && location != "global" {
		return fmt.Sprintf(
			"projects/%s/locations/%s/secrets/%s/versions/%s",
			project, location, secret, version,
		), location, nil
	}

	return fmt.Sprintf(
		"projects/%s/secrets/%s/versions/%s",
		project, secret, version,
	), "", nil
}
