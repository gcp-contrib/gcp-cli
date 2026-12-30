package gcpsm_test

import (
	"context"
	"net"
	"os"

	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/urfave/cli/v3"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/gcp-contrib/gcp-cli/gcpsm"
)

type fakeSecretManagerServer struct {
	secretmanagerpb.UnimplementedSecretManagerServiceServer
	secrets map[string][]byte
}

func (s *fakeSecretManagerServer) AccessSecretVersion(
	_ context.Context,
	req *secretmanagerpb.AccessSecretVersionRequest,
) (*secretmanagerpb.AccessSecretVersionResponse, error) {
	val, ok := s.secrets[req.GetName()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "secret version %q not found", req.GetName())
	}
	return &secretmanagerpb.AccessSecretVersionResponse{
		Name: req.GetName(),
		Payload: &secretmanagerpb.SecretPayload{
			Data: val,
		},
	}, nil
}

var _ = Describe("ValueSource", func() {
	var source *gcpsm.ValueSource

	BeforeEach(func() {
		source = gcpsm.Secret("test-secret")
	})

	Context("Initialization", func() {
		It("should set the Name correctly", func() {
			Expect(source.Name).To(Equal("test-secret"))
		})
	})

	Context("String representation", func() {
		It("should return a correctly formatted String", func() {
			Expect(source.String()).To(Equal("secret \"test-secret\""))
		})

		It("should return a correctly formatted GoString", func() {
			Expect(source.GoString()).To(Equal("&ValueSource{Name:\"test-secret\"}"))
		})
	})

	Context("Secrets helper", func() {
		It("should create a ValueSourceChain with multiple secrets", func() {
			chain := gcpsm.Secrets("secret1", "secret2")
			Expect(chain).NotTo(BeNil())
		})
	})

	Context("Lookup", func() {
		var (
			lis    *bufconn.Listener
			srv    *grpc.Server
			fakeSM *fakeSecretManagerServer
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
			fakeSM = &fakeSecretManagerServer{
				secrets: map[string][]byte{
					"projects/my-proj/secrets/api-key/versions/3":                        []byte("secret-v3"),
					"projects/my-proj/secrets/api-key/versions/latest":                   []byte("secret-latest"),
					"projects/my-proj/locations/us-east1/secrets/reg-key/versions/latest": []byte("regional-secret"),
					"projects/env-proj/secrets/bare-key/versions/latest":                 []byte("bare-secret"),
					"projects/env-proj/secrets/bare-key/versions/2":                      []byte("bare-secret-v2"),
					"projects/env-proj/locations/us-east1/secrets/loc-key/versions/latest": []byte("loc-secret"),
				},
			}
			srv = grpc.NewServer()
			secretmanagerpb.RegisterSecretManagerServiceServer(srv, fakeSM)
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

		It("fetches a full secret version resource path", func() {
			vs := gcpsm.Secret("projects/my-proj/secrets/api-key/versions/3", newClientOpts()...)
			val, ok := vs.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("secret-v3"))
		})

		It("defaults omitted version to latest on project and regional paths", func() {
			vs := gcpsm.Secret("projects/my-proj/secrets/api-key", newClientOpts()...)
			val, ok := vs.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("secret-latest"))

			vsReg := gcpsm.Secret("projects/my-proj/locations/us-east1/secrets/reg-key", newClientOpts()...)
			val, ok = vsReg.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("regional-secret"))
		})

		It("resolves bare secret IDs and version fragments using GOOGLE_CLOUD_PROJECT", func() {
			vsBare := gcpsm.Secret("bare-key", newClientOpts()...)
			val, ok := vsBare.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("bare-secret"))

			vsBareV2 := gcpsm.Secret("bare-key/versions/2", newClientOpts()...)
			val, ok = vsBareV2.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("bare-secret-v2"))

			vsLoc := gcpsm.Secret("locations/us-east1/secrets/loc-key", newClientOpts()...)
			val, ok = vsLoc.Lookup()
			Expect(ok).To(BeTrue())
			Expect(val).To(Equal("loc-secret"))
		})

		It("returns false when secret is missing or path is malformed", func() {
			missing := gcpsm.Secret("does-not-exist", newClientOpts()...)
			val, ok := missing.Lookup()
			Expect(ok).To(BeFalse())
			Expect(val).To(BeEmpty())

			malformed := gcpsm.Secret("", newClientOpts()...)
			val, ok = malformed.Lookup()
			Expect(ok).To(BeFalse())
			Expect(val).To(BeEmpty())
		})

		It("fetches the value, or the error that stopped it", func(ctx SpecContext) {
			val, err := gcpsm.Secret("bare-key", newClientOpts()...).Fetch(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(val).To(Equal("bare-secret"))

			val, err = gcpsm.Secret("does-not-exist", newClientOpts()...).Fetch(ctx)
			Expect(status.Code(err)).To(Equal(codes.NotFound))
			Expect(err).To(MatchError(ContainSubstring("does-not-exist")))
			Expect(val).To(BeEmpty())

			_, err = gcpsm.Secret("", newClientOpts()...).Fetch(ctx)
			Expect(err).To(MatchError(ContainSubstring("gcpsm: ")))
		})

		It("stops fetching when the context is done", func(ctx SpecContext) {
			canceled, cancel := context.WithCancel(ctx)
			cancel()

			_, err := gcpsm.Secret("bare-key", newClientOpts()...).Fetch(canceled)
			Expect(err).To(HaveOccurred())
			Expect(status.Code(err)).To(Equal(codes.Canceled))
		})

		It("populates a urfave/cli/v3 flag via ValueSourceChain", func() {
			var resolved string
			cmd := &cli.Command{
				Name: "app",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name: "api-key",
						Sources: cli.NewValueSourceChain(
							gcpsm.Secret("missing-key", newClientOpts()...),
							gcpsm.Secret("bare-key", newClientOpts()...),
						),
					},
				},
				Action: func(_ context.Context, cmd *cli.Command) error {
					resolved = cmd.String("api-key")
					return nil
				},
			}

			Expect(cmd.Run(context.Background(), []string{"app"})).To(Succeed())
			Expect(resolved).To(Equal("bare-secret"))
		})
	})
})
