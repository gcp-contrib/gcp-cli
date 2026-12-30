package gcppm_test

import (
	"context"
	"net"
	"os"

	"cloud.google.com/go/parametermanager/apiv1/parametermanagerpb"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/urfave/cli/v3"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/gcp-contrib/gcp-cli/gcppm"
)

type fakeParameterManagerServer struct {
	parametermanagerpb.UnimplementedParameterManagerServer
	values map[string][]byte
}

func (s *fakeParameterManagerServer) RenderParameterVersion(
	_ context.Context,
	req *parametermanagerpb.RenderParameterVersionRequest,
) (*parametermanagerpb.RenderParameterVersionResponse, error) {
	val, ok := s.values[req.GetName()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "parameter version %q not found", req.GetName())
	}
	return &parametermanagerpb.RenderParameterVersionResponse{
		ParameterVersion: req.GetName(),
		RenderedPayload:  val,
	}, nil
}

var _ = Describe("ValueSource", func() {
	var source *gcppm.ValueSource

	BeforeEach(func() {
		source = gcppm.Parameter("test-parameter")
	})

	Context("Initialization", func() {
		It("should set the Name correctly", func() {
			Expect(source.Name).To(Equal("test-parameter"))
		})
	})

	Context("String representation", func() {
		It("should return a correctly formatted String", func() {
			Expect(source.String()).To(Equal("parameter \"test-parameter\""))
		})

		It("should return a correctly formatted GoString", func() {
			Expect(source.GoString()).To(Equal("&ValueSource{Name:\"test-parameter\"}"))
		})
	})

	Context("Parameters helper", func() {
		It("should create a ValueSourceChain with multiple parameters", func() {
			chain := gcppm.Parameters("param1", "param2")
			Expect(chain).NotTo(BeNil())
		})
	})

	Context("Lookup", func() {
		var (
			lis    *bufconn.Listener
			srv    *grpc.Server
			fakePM *fakeParameterManagerServer
			oldEnv string
			hadEnv bool
		)

		newClientOpts := func() []option.ClientOption {
			conn, err := grpc.NewClient(
				"passthrough:///bufnet",
				grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
					return lis.Dial()
				}),
				grpc.WithTransportCredentials(insecure.NewCredentials()),
			)
			Expect(err).NotTo(HaveOccurred())
			return []option.ClientOption{
				option.WithGRPCConn(conn),
				option.WithoutAuthentication(),
			}
		}

		BeforeEach(func() {
			oldEnv, hadEnv = os.LookupEnv("GOOGLE_CLOUD_PROJECT")
			Expect(os.Setenv("GOOGLE_CLOUD_PROJECT", "env-proj")).To(Succeed())

			lis = bufconn.Listen(1024 * 1024)
			fakePM = &fakeParameterManagerServer{
				values: map[string][]byte{
					"projects/my-proj/locations/global/parameters/db-host/versions/v1":          []byte("db.internal"),
					"projects/my-proj/locations/global/parameters/db-host/versions/latest":      []byte("db-latest.internal"),
					"projects/my-proj/locations/us-central1/parameters/regional/versions/latest": []byte("regional-val"),
					"projects/env-proj/locations/global/parameters/bare-param/versions/latest":  []byte("bare-val"),
					"projects/env-proj/locations/global/parameters/bare-param/versions/v2":      []byte("bare-v2-val"),
					"projects/env-proj/locations/europe-west1/parameters/eu-param/versions/latest": []byte("eu-val"),
				},
			}
			srv = grpc.NewServer()
			parametermanagerpb.RegisterParameterManagerServer(srv, fakePM)
			go func() {
				_ = srv.Serve(lis)
			}()
		})

		AfterEach(func() {
			srv.Stop()
			_ = lis.Close()
			if hadEnv {
				_ = os.Setenv("GOOGLE_CLOUD_PROJECT", oldEnv)
			} else {
				_ = os.Unsetenv("GOOGLE_CLOUD_PROJECT")
			}
		})

		It("fetches a full parameter version resource path", func() {
			vs := gcppm.Parameter(
				"projects/my-proj/locations/global/parameters/db-host/versions/v1",
				newClientOpts()...,
			)
			val, ok := vs.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("db.internal"))
		})

		It("defaults omitted location to global and omitted version to latest", func() {
			vs := gcppm.Parameter("projects/my-proj/parameters/db-host", newClientOpts()...)
			val, ok := vs.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("db-latest.internal"))
		})

		It("supports regional parameter paths while defaulting version to latest", func() {
			vs := gcppm.Parameter(
				"projects/my-proj/locations/us-central1/parameters/regional",
				newClientOpts()...,
			)
			val, ok := vs.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("regional-val"))
		})

		It("resolves bare parameter IDs and version fragments using GOOGLE_CLOUD_PROJECT", func() {
			vsLatest := gcppm.Parameter("bare-param", newClientOpts()...)
			val, ok := vsLatest.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("bare-val"))

			vsV2 := gcppm.Parameter("bare-param/versions/v2", newClientOpts()...)
			val, ok = vsV2.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("bare-v2-val"))

			vsRegional := gcppm.Parameter("locations/europe-west1/parameters/eu-param", newClientOpts()...)
			val, ok = vsRegional.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("eu-val"))
		})

		It("returns false when parameter is missing or path is malformed", func() {
			missing := gcppm.Parameter("unknown-param", newClientOpts()...)
			val, ok := missing.Lookup()
			Expect(ok).To(BeFalse())
			Expect(val).To(BeEmpty())

			malformed := gcppm.Parameter("projects//parameters/foo", newClientOpts()...)
			val, ok = malformed.Lookup()
			Expect(ok).To(BeFalse())
			Expect(val).To(BeEmpty())
		})

		It("fetches the value, or the error that stopped it", func(ctx SpecContext) {
			val, err := gcppm.Parameter("bare-param", newClientOpts()...).Fetch(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(val).To(Equal("bare-val"))

			val, err = gcppm.Parameter("does-not-exist", newClientOpts()...).Fetch(ctx)
			Expect(status.Code(err)).To(Equal(codes.NotFound))
			Expect(err).To(MatchError(ContainSubstring("does-not-exist")))
			Expect(val).To(BeEmpty())

			_, err = gcppm.Parameter("projects//parameters/foo", newClientOpts()...).Fetch(ctx)
			Expect(err).To(MatchError(ContainSubstring("gcppm: ")))
		})

		It("stops fetching when the context is done", func(ctx SpecContext) {
			canceled, cancel := context.WithCancel(ctx)
			cancel()

			_, err := gcppm.Parameter("bare-param", newClientOpts()...).Fetch(canceled)
			Expect(err).To(HaveOccurred())
			Expect(status.Code(err)).To(Equal(codes.Canceled))
		})

		It("populates a urfave/cli/v3 flag via ValueSourceChain", func() {
			var resolved string
			cmd := &cli.Command{
				Name: "app",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name: "db-host",
						Sources: cli.NewValueSourceChain(
							gcppm.Parameter("missing-param", newClientOpts()...),
							gcppm.Parameter("bare-param", newClientOpts()...),
						),
					},
				},
				Action: func(_ context.Context, cmd *cli.Command) error {
					resolved = cmd.String("db-host")
					return nil
				},
			}

			Expect(cmd.Run(context.Background(), []string{"app"})).To(Succeed())
			Expect(resolved).To(Equal("bare-val"))
		})
	})
})
