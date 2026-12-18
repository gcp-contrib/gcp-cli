package gcpgcs_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/urfave/cli/v3"
	"google.golang.org/api/option"

	"github.com/gcp-contrib/gcp-cli/gcpgcs"
)

var _ = Describe("ValueSource", func() {
	var source *gcpgcs.ValueSource

	BeforeEach(func() {
		source = gcpgcs.Object("test-bucket", "test-object")
	})

	Context("Initialization", func() {
		It("should set the Bucket and Object correctly", func() {
			Expect(source.Bucket).To(Equal("test-bucket"))
			Expect(source.Object).To(Equal("test-object"))
		})
	})

	Context("String representation", func() {
		It("should return a correctly formatted String", func() {
			Expect(source.String()).To(Equal("gs://test-bucket/test-object"))
		})

		It("should return a correctly formatted GoString", func() {
			Expect(source.GoString()).To(Equal("&ValueSource{Bucket:\"test-bucket\", Object:\"test-object\"}"))
		})
	})

	Context("Objects helper", func() {
		It("should create a ValueSourceChain from GCS URIs", func() {
			chain := gcpgcs.Objects("gs://b1/o1", "gs://b2/path/to/o2")
			Expect(chain).NotTo(BeNil())
		})

		It("should skip invalid URIs", func() {
			chain := gcpgcs.Objects("invalid-uri", "s3://wrong-scheme/key", "gs://bucket-only")
			Expect(chain).NotTo(BeNil())
		})
	})

	Context("Lookup", func() {
		var (
			ts      *httptest.Server
			objects map[string]string
		)

		BeforeEach(func() {
			objects = map[string]string{
				"my-bucket/path/to/config.json": `{"db_host":"localhost","db_port":5432}`,
			}

			ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path := strings.TrimPrefix(r.URL.EscapedPath(), "/")

				// Support both XML API (/{bucket}/{object}) and JSON API (/storage/v1/b/{bucket}/o/{object}).
				var key string
				switch {
				case strings.Contains(path, "/b/") && strings.Contains(path, "/o/"):
					idx := strings.Index(path, "/b/")
					rest := path[idx+3:]
					parts := strings.SplitN(rest, "/o/", 2)
					if len(parts) == 2 {
						obj, _ := url.PathUnescape(parts[1])
						key = parts[0] + "/" + obj
					}
				case strings.HasPrefix(path, "b/") && strings.Contains(path, "/o/"):
					rest := strings.TrimPrefix(path, "b/")
					parts := strings.SplitN(rest, "/o/", 2)
					if len(parts) == 2 {
						obj, _ := url.PathUnescape(parts[1])
						key = parts[0] + "/" + obj
					}
				default:
					unescaped, _ := url.PathUnescape(path)
					key = unescaped
				}

				content, ok := objects[key]
				if !ok {
					http.NotFound(w, r)
					return
				}
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(content))
			}))
		})

		AfterEach(func() {
			ts.Close()
		})

		It("fetches object contents from Google Cloud Storage", func() {
			vs := gcpgcs.Object(
				"my-bucket",
				"path/to/config.json",
				option.WithEndpoint(ts.URL+"/storage/v1/"),
				option.WithoutAuthentication(),
			)
			val, ok := vs.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal(`{"db_host":"localhost","db_port":5432}`))
		})

		It("returns false when object does not exist or bucket/object is empty", func() {
			missing := gcpgcs.Object(
				"my-bucket",
				"missing.json",
				option.WithEndpoint(ts.URL+"/storage/v1/"),
				option.WithoutAuthentication(),
			)
			val, ok := missing.Lookup()
			Expect(ok).To(BeFalse())
			Expect(val).To(BeEmpty())

			empty := gcpgcs.Object("", "config.json")
			val, ok = empty.Lookup()
			Expect(ok).To(BeFalse())
			Expect(val).To(BeEmpty())
		})

		It("populates a urfave/cli/v3 flag via ValueSourceChain", func() {
			var resolved string
			opts := []option.ClientOption{
				option.WithEndpoint(ts.URL + "/storage/v1/"),
				option.WithoutAuthentication(),
			}
			cmd := &cli.Command{
				Name: "app",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name: "config",
						Sources: cli.NewValueSourceChain(
							gcpgcs.Object("my-bucket", "missing.json", opts...),
							gcpgcs.Object("my-bucket", "path/to/config.json", opts...),
						),
					},
				},
				Action: func(_ context.Context, cmd *cli.Command) error {
					resolved = cmd.String("config")
					return nil
				},
			}

			Expect(cmd.Run(context.Background(), []string{"app"})).To(Succeed())
			Expect(resolved).To(Equal(`{"db_host":"localhost","db_port":5432}`))
		})
	})
})
