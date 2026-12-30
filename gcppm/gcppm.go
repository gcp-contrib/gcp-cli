package gcppm

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	parametermanager "cloud.google.com/go/parametermanager/apiv1"
	"cloud.google.com/go/parametermanager/apiv1/parametermanagerpb"
	"github.com/urfave/cli/v3"
	"google.golang.org/api/option"

	"github.com/gcp-contrib/gcp-cli/internal/gcp"
)

var _ cli.ValueSource = &ValueSource{}

// ValueSource retrieves values from Google Cloud Parameter Manager.
// It implements the cli.ValueSource interface.
type ValueSource struct {
	Name    string
	Options []option.ClientOption
}

// Parameter creates a new ValueSource for the given parameter identifier or resource name.
// Optional Google Cloud client configuration options can be provided.
func Parameter(name string, opts ...option.ClientOption) *ValueSource {
	return &ValueSource{
		Name:    name,
		Options: opts,
	}
}

// Parameters is a helper function to encapsulate a number of ValueSource
// together as a ValueSourceChain.
func Parameters(names ...string) cli.ValueSourceChain {
	sources := make([]cli.ValueSource, len(names))
	for i, name := range names {
		sources[i] = Parameter(name)
	}
	return cli.NewValueSourceChain(sources...)
}

// Lookup retrieves and renders the parameter value from Google Cloud Parameter Manager.
// It returns the rendered parameter payload and a boolean indicating whether retrieval succeeded.
// An error is logged as a warning, unless the name is empty.
func (f *ValueSource) Lookup() (string, bool) {
	value, err := f.Fetch(context.Background())
	if err != nil && f.Name != "" {
		slog.Warn("gcppm: the parameter has not been read", slog.Any("error", err))
	}

	return value, err == nil
}

// Fetch retrieves and renders the parameter value from Google Cloud Parameter
// Manager, as Lookup does, within the context, and returns the error when
// retrieval fails.
func (f *ValueSource) Fetch(ctx context.Context) (string, error) {
	resourceName, location, err := resolveParameterVersionName(ctx, f.Name, gcp.ResolveProjectID)
	if err != nil {
		return "", err
	}

	var opts []option.ClientOption
	if location != "" && location != "global" {
		opts = append(opts, option.WithEndpoint(fmt.Sprintf("parametermanager.%s.rep.googleapis.com:443", location)))
	}
	opts = append(opts, f.Options...)

	client, err := parametermanager.NewClient(ctx, opts...)
	if err != nil {
		return "", fmt.Errorf("gcppm: create client: %w", err)
	}
	defer client.Close()

	resp, err := client.RenderParameterVersion(ctx, &parametermanagerpb.RenderParameterVersionRequest{
		Name: resourceName,
	})
	if err != nil {
		return "", fmt.Errorf("gcppm: render %q: %w", resourceName, err)
	}

	if len(resp.GetRenderedPayload()) > 0 {
		return string(resp.GetRenderedPayload()), nil
	}
	if resp.GetPayload() != nil {
		return string(resp.GetPayload().GetData()), nil
	}

	return "", nil
}

// String returns a string representation of the ValueSource.
func (f *ValueSource) String() string {
	return fmt.Sprintf("parameter %[1]q", f.Name)
}

// GoString returns a Go-syntax representation of the ValueSource.
func (f *ValueSource) GoString() string {
	return fmt.Sprintf("&ValueSource{Name:%[1]q}", f.Name)
}

func resolveParameterVersionName(
	ctx context.Context,
	raw string,
	resolveProject func(context.Context) (string, error),
) (resourceName, location string, err error) {
	trimmed := strings.Trim(strings.TrimSpace(raw), "/")
	if trimmed == "" {
		return "", "", errors.New("gcppm: empty parameter name")
	}

	parts := strings.Split(trimmed, "/")
	if gcp.HasEmptySegment(parts) {
		return "", "", fmt.Errorf("gcppm: invalid parameter name %q", raw)
	}

	var project, param, version string

	switch parts[0] {
	case "projects":
		switch {
		case len(parts) == 8 && parts[2] == "locations" && parts[4] == "parameters" && parts[6] == "versions":
			project, location, param, version = parts[1], parts[3], parts[5], parts[7]
		case len(parts) == 6 && parts[2] == "locations" && parts[4] == "parameters":
			project, location, param, version = parts[1], parts[3], parts[5], "latest"
		case len(parts) == 6 && parts[2] == "parameters" && parts[4] == "versions":
			project, location, param, version = parts[1], "global", parts[3], parts[5]
		case len(parts) == 4 && parts[2] == "parameters":
			project, location, param, version = parts[1], "global", parts[3], "latest"
		default:
			return "", "", fmt.Errorf("gcppm: invalid parameter resource path %q", raw)
		}
	case "locations":
		switch {
		case len(parts) == 6 && parts[2] == "parameters" && parts[4] == "versions":
			location, param, version = parts[1], parts[3], parts[5]
		case len(parts) == 4 && parts[2] == "parameters":
			location, param, version = parts[1], parts[3], "latest"
		default:
			return "", "", fmt.Errorf("gcppm: invalid parameter location path %q", raw)
		}
	case "parameters":
		switch {
		case len(parts) == 4 && parts[2] == "versions":
			location, param, version = "global", parts[1], parts[3]
		case len(parts) == 2:
			location, param, version = "global", parts[1], "latest"
		default:
			return "", "", fmt.Errorf("gcppm: invalid parameter path %q", raw)
		}
	default:
		switch {
		case len(parts) == 1:
			location, param, version = "global", parts[0], "latest"
		case len(parts) == 3 && parts[1] == "versions":
			location, param, version = "global", parts[0], parts[2]
		default:
			return "", "", fmt.Errorf("gcppm: invalid parameter identifier %q", raw)
		}
	}

	if project == "" {
		project, err = resolveProject(ctx)
		if err != nil {
			return "", "", err
		}
	}

	return fmt.Sprintf(
		"projects/%s/locations/%s/parameters/%s/versions/%s",
		project, location, param, version,
	), location, nil
}
