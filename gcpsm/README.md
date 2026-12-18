# gcpsm

The `gcpsm` package provides `urfave/cli/v3` value sources backed by Google Cloud Secret Manager.

## Usage

```go
import (
    "github.com/gcp-contrib/gcp-cli/gcpsm"
    "github.com/urfave/cli/v3"
)

// Fetch a single secret (defaults to active project and "latest" version)
&cli.StringFlag{
    Name: "api-key",
    Sources: cli.NewValueSourceChain(
        gcpsm.Secret("my-app-api-key"),
    ),
}
```

### Resource Identifiers

`gcpsm.Secret` accepts either full GCP resource paths or shorthand fragments:

- Bare secret ID: `"my-app-api-key"` (resolves project from `GOOGLE_CLOUD_PROJECT` / ADC, version `"latest"`)
- Bare ID with version: `"my-app-api-key/versions/2"`
- Regional fragment: `"locations/us-central1/secrets/my-app-api-key"`
- Project path without version: `"projects/my-project/secrets/my-app-api-key"`
- Full resource path: `"projects/my-project/secrets/my-app-api-key/versions/latest"` or `"projects/my-project/locations/us-central1/secrets/my-app-api-key/versions/2"`

When a regional location (other than `"global"`) is specified, `gcpsm` automatically configures the regional Secret Manager endpoint (`secretmanager.<location>.rep.googleapis.com:443`).

### Fallbacks (Multiple Secrets)

If you have multiple secrets you want to check as fallbacks, use the `gcpsm.Secrets` helper:

```go
&cli.StringFlag{
    Name: "api-key",
    Sources: gcpsm.Secrets("my-app-api-key", "legacy-app-api-key"),
}
```

### Custom GCP Configuration

You can pass standard `google.golang.org/api/option.ClientOption` values to configure the underlying Secret Manager client (e.g., custom credentials or custom endpoint).

```go
import "google.golang.org/api/option"

gcpsm.Secret("my-secret", option.WithCredentialsFile("/path/to/sa.json"))
```
