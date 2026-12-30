package gcppm_test

import (
	"bytes"
	"log/slog"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gcp-contrib/gcp-cli/gcppm"
)

var _ = Describe("Lookup", func() {
	It("logs why the parameter has not been read, unless its name is empty", func() {
		logs := &bytes.Buffer{}
		logger := slog.Default()
		slog.SetDefault(slog.New(slog.NewTextHandler(logs, nil)))
		DeferCleanup(slog.SetDefault, logger)

		// a malformed name fails before anything is asked of Google
		lookup := func(name string) {
			_, ok := gcppm.Parameter(name).Lookup()
			Expect(ok).To(BeFalse())
		}

		lookup("")
		Expect(logs.String()).To(BeEmpty())

		lookup("projects//fake-name")
		Expect(logs.String()).To(And(ContainSubstring("level=WARN"), ContainSubstring("gcppm: the parameter has not been read"), ContainSubstring("projects//fake-name")))
	})
})
