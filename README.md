# gcp-cli

> An extension for `urfave/cli/v3` that provides GCP-backed value sources for CLI flags, allowing you to automatically fetch configuration and secrets from Google Cloud services.

[![CI](https://github.com/gcp-contrib/gcp-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/gcp-contrib/gcp-cli/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Prerequisites

- [Go](https://go.dev/) 1.21+ (`go`)
- [urfave/cli](https://github.com/urfave/cli) v3

## Installation

```bash
go get github.com/gcp-contrib/gcp-cli
```

## Packages

The project is divided into modular subpackages, allowing you to only import the Google Cloud SDK dependencies you actually need.

| Package      | Description                    | Documentation                 |
| :----------- | :----------------------------- | :---------------------------- |
| **`gcppm`**  | Google Cloud Parameter Manager | [View Docs](gcppm/README.md)  |
| **`gcpsm`**  | Google Cloud Secret Manager    | [View Docs](gcpsm/README.md)  |
| **`gcpgcs`** | Google Cloud Storage Objects   | [View Docs](gcpgcs/README.md) |

## Usage Overview

You can use the provided value sources inside a `cli.NewValueSourceChain` when defining your application's flags.

```go
import (
    "github.com/gcp-contrib/gcp-cli/gcppm"
    "github.com/urfave/cli/v3"
)

func main() {
    cmd := &cli.Command{
        Flags: []cli.Flag{
            &cli.StringFlag{
                Name: "db-password",
                // Automatically fetches and renders the parameter from GCP when parsing flags
                Sources: cli.NewValueSourceChain(
                    gcppm.Parameter("prod-db-password"),
                ),
            },
        },
    }
}
```

For detailed examples, smart resource path formats, fallbacks, and configuring the Google Cloud SDK client, please see the individual package documentation linked above.

## Auto-Polling GCS Config

Value sources are fetched once, at flag-parsing time. If your Cloud Storage object holds dynamic configuration that should be reloaded without restarting the process, run a goroutine that ranges over `cmd.Flags`, casts each entry to `*cli.StringFlag`, and reads its sources again. A source with a `Fetch` method, as every one in this module has, is read with a time limit, and its error is logged; any other, such as an environment variable, is read with `Lookup()`. The polled JSON is unmarshaled into a `Config` value and published through `atomic.Pointer[Config]`, so readers see a consistent snapshot without locks. Polling stops when the action's context is cancelled.

See the runnable [polling example](examples/polling/main.go) for the complete implementation.

For multiple GCS-backed flags, key an `atomic.Pointer` per flag using `sf.Name`. The same pattern works with `gcppm` and `gcpsm` sources — each exposes a `Fetch()` method that is safe to call repeatedly.

## Testing

The project uses [Ginkgo](https://onsi.github.io/ginkgo/) and [Gomega](https://onsi.github.io/gomega/) for testing.

To run the tests, you can use the `go tool` command:

```bash
go tool ginkgo ./...
```

## License

[MIT](LICENSE)
