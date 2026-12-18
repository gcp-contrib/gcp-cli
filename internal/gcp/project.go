package gcp

import (
	"context"
	"errors"
	"os"
	"strings"

	"golang.org/x/oauth2/google"
)

var projectEnvVars = []string{
	"GOOGLE_CLOUD_PROJECT",
	"GCLOUD_PROJECT",
	"CLOUDSDK_CORE_PROJECT",
}

// ResolveProjectID determines the active GCP project ID from standard
// environment variables or Application Default Credentials.
func ResolveProjectID(ctx context.Context) (string, error) {
	for _, key := range projectEnvVars {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v, nil
		}
	}

	creds, err := google.FindDefaultCredentials(ctx)
	if err != nil {
		return "", err
	}
	if id := strings.TrimSpace(creds.ProjectID); id != "" {
		return id, nil
	}

	return "", errors.New("gcp: unable to resolve project ID")
}

// HasEmptySegment reports whether any element in parts is empty.
func HasEmptySegment(parts []string) bool {
	for _, p := range parts {
		if strings.TrimSpace(p) == "" {
			return true
		}
	}
	return false
}
