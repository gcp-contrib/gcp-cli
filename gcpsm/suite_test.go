package gcpsm_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestSM(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "GCP SM Suite")
}
