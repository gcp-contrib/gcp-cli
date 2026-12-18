# gcpgcs

The `gcpgcs` package provides `urfave/cli/v3` value sources backed by Google Cloud Storage. It fetches the contents of a GCS object to populate your CLI flags.

## Usage

```go
import (
    "github.com/gcp-contrib/gcp-cli/gcpgcs"
    "github.com/urfave/cli/v3"
)

// Fetch a single GCS object
&cli.StringFlag{
    Name: "config-file",
    Sources: cli.NewValueSourceChain(
        gcpgcs.Object("my-bucket", "path/to/config.json"),
    ),
}
```

### Fallbacks (Multiple GCS Objects)

If you have multiple GCS objects you want to check as fallbacks, use the `gcpgcs.Objects` helper using standard `gs://` URIs:

```go
&cli.StringFlag{
    Name: "config-file",
    Sources: gcpgcs.Objects("gs://my-bucket/path/to/config.json", "gs://default-bucket/default.json"),
}
```

### Custom GCP Configuration

You can pass standard `google.golang.org/api/option.ClientOption` values to configure the underlying Cloud Storage client (e.g., custom credentials or custom endpoint).

```go
import "google.golang.org/api/option"

gcpgcs.Object("my-bucket", "path/to/config.json", option.WithCredentialsFile("/path/to/sa.json"))
```
