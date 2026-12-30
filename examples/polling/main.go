package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"sync/atomic"
	"time"

	"github.com/gcp-contrib/gcp-cli/gcpgcs"
	"github.com/urfave/cli/v3"
)

type Config struct {
	DBHost   string `json:"db_host"`
	DBPort   int    `json:"db_port"`
	LogLevel string `json:"log_level"`
}

// Fetcher is a value source that takes a context and says why a read failed.
type Fetcher interface {
	Fetch(ctx context.Context) (string, error)
}

func main() {
	cmd := &cli.Command{
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name: "config",
				Sources: cli.NewValueSourceChain(
					gcpgcs.Object("my-bucket", "config.json"),
				),
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			var current atomic.Pointer[Config]

			var cfg Config
			if err := json.Unmarshal([]byte(cmd.String("config")), &cfg); err != nil {
				return err
			}
			current.Store(&cfg)

			go poll(ctx, cmd, &current, time.Minute)

			// Use current.Load() wherever the latest config is needed.
			return nil
		},
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

func poll(ctx context.Context, cmd *cli.Command, current *atomic.Pointer[Config], every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for _, f := range cmd.Flags {
				sf, ok := f.(*cli.StringFlag)
				if !ok {
					continue
				}
				raw, ok := lookup(ctx, sf.Sources)
				if !ok {
					continue
				}
				var next Config
				if err := json.Unmarshal([]byte(raw), &next); err != nil {
					log.Printf("refresh %s: %v", sf.Name, err)
					continue
				}
				current.Store(&next)
			}
		}
	}
}

// lookup returns the value of the first source that has one, as the chain's own
// Lookup does. A source that is a Fetcher is given a time limit, and its error
// is logged.
func lookup(ctx context.Context, sources cli.ValueSourceChain) (string, bool) {
	for _, source := range sources.Chain {
		fetcher, ok := source.(Fetcher)
		if !ok {
			if value, ok := source.Lookup(); ok {
				return value, true
			}
			continue
		}

		value, err := fetch(ctx, fetcher)
		if err != nil {
			log.Printf("fetch %s: %v", source, err)
			continue
		}
		return value, true
	}
	return "", false
}

func fetch(ctx context.Context, fetcher Fetcher) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	return fetcher.Fetch(ctx)
}
