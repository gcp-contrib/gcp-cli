# gcppm

The `gcppm` package provides `urfave/cli/v3` value sources backed by Google Cloud Parameter Manager. It uses `RenderParameterVersion` so embedded Secret Manager references are automatically resolved.

## Usage

```go
import (
    "github.com/gcp-contrib/gcp-cli/gcppm"
    "github.com/urfave/cli/v3"
)

// Fetch a single parameter (defaults to active project, "global" location, and "latest" version)
&cli.StringFlag{
    Name: "db-config",
    Sources: cli.NewValueSourceChain(
        gcppm.Parameter("prod-db-config"),
    ),
}
```

### Resource Identifiers

`gcppm.Parameter` accepts either full GCP resource paths or shorthand fragments:

- Bare parameter ID: `"prod-db-config"` (resolves project from `GOOGLE_CLOUD_PROJECT` / ADC, location `"global"`, version `"latest"`)
- Bare ID with version: `"prod-db-config/versions/v2"`
- Regional fragment: `"locations/us-central1/parameters/prod-db-config"`
- Project path without location/version: `"projects/my-project/parameters/prod-db-config"`
- Full resource path: `"projects/my-project/locations/us-central1/parameters/prod-db-config/versions/v2"`

When a regional location (other than `"global"`) is specified, `gcppm` automatically configures the regional Parameter Manager endpoint (`parametermanager.<location>.rep.googleapis.com:443`).

### Fallbacks (Multiple Parameters)

If you have multiple parameters you want to check as fallbacks, use the `gcppm.Parameters` helper:

```go
&cli.StringFlag{
    Name: "db-config",
    Sources: gcppm.Parameters("prod-db-config", "fallback-db-config"),
}
```

### Fetching with an Error

`Lookup` only says whether the parameter was read, and logs why a read failed as a warning, with `log/slog`. To set a timeout, or to get the error, call `Fetch`, for example to read the parameter again while the application runs:

```go
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()

value, err := gcppm.Parameter("prod-db-password").Fetch(ctx)
```

### Custom GCP Configuration

You can pass standard `google.golang.org/api/option.ClientOption` values to configure the underlying Parameter Manager client (e.g., custom credentials or custom endpoint).

```go
import "google.golang.org/api/option"

gcppm.Parameter("prod-db-config", option.WithCredentialsFile("/path/to/sa.json"))
```
