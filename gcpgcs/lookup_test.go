package gcpgcs_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/api/option"

	"github.com/gcp-contrib/gcp-cli/gcpgcs"
)

var _ = Describe("Lookup", func() {
	It("logs why the object has not been read, unless its name is empty", func() {
		logs := &bytes.Buffer{}
		logger := slog.Default()
		slog.SetDefault(slog.New(slog.NewTextHandler(logs, nil)))
		DeferCleanup(slog.SetDefault, logger)

		server := httptest.NewServer(http.NotFoundHandler())
		DeferCleanup(server.Close)
		lookup := func(name string) {
			_, ok := gcpgcs.Object(name, "fake-object", option.WithEndpoint(server.URL), option.WithoutAuthentication()).Lookup()
			Expect(ok).To(BeFalse())
		}

		lookup("")
		Expect(logs.String()).To(BeEmpty())

		lookup("fake-bucket")
		Expect(logs.String()).To(And(ContainSubstring("level=WARN"), ContainSubstring("gcpgcs: the object has not been read"), ContainSubstring("fake-object")))
	})
})
