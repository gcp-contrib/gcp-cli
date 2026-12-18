package gcppm_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPM(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "GCP PM Suite")
}
