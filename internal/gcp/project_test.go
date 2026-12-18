package gcp_test

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/gcp-contrib/gcp-cli/internal/gcp"
)

var _ = Describe("Project Resolution", func() {
	var savedEnv map[string]string
	envKeys := []string{
		"GOOGLE_CLOUD_PROJECT",
		"GCLOUD_PROJECT",
		"CLOUDSDK_CORE_PROJECT",
		"GOOGLE_APPLICATION_CREDENTIALS",
	}

	BeforeEach(func() {
		savedEnv = make(map[string]string, len(envKeys))
		for _, k := range envKeys {
			if v, ok := os.LookupEnv(k); ok {
				savedEnv[k] = v
			}
			_ = os.Unsetenv(k)
		}
	})

	AfterEach(func() {
		for _, k := range envKeys {
			_ = os.Unsetenv(k)
		}
		for k, v := range savedEnv {
			_ = os.Setenv(k, v)
		}
	})

	It("prefers GOOGLE_CLOUD_PROJECT over fallback environment variables", func() {
		Expect(os.Setenv("GOOGLE_CLOUD_PROJECT", "primary-proj")).To(Succeed())
		Expect(os.Setenv("GCLOUD_PROJECT", "secondary-proj")).To(Succeed())

		id, err := gcp.ResolveProjectID(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(id).To(Equal("primary-proj"))
	})

	It("falls back to GCLOUD_PROJECT and CLOUDSDK_CORE_PROJECT", func() {
		Expect(os.Setenv("CLOUDSDK_CORE_PROJECT", "sdk-proj")).To(Succeed())

		id, err := gcp.ResolveProjectID(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(id).To(Equal("sdk-proj"))
	})

	It("resolves project_id from GOOGLE_APPLICATION_CREDENTIALS JSON", func() {
		tmpDir := GinkgoT().TempDir()
		credFile := filepath.Join(tmpDir, "creds.json")
		credJSON := `{
			"type": "service_account",
			"project_id": "adc-file-proj",
			"private_key_id": "key-id",
			"client_email": "test@adc-file-proj.iam.gserviceaccount.com",
			"client_id": "123456789"
		}`
		Expect(os.WriteFile(credFile, []byte(credJSON), 0o600)).To(Succeed())
		Expect(os.Setenv("GOOGLE_APPLICATION_CREDENTIALS", credFile)).To(Succeed())

		id, err := gcp.ResolveProjectID(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(id).To(Equal("adc-file-proj"))
	})

	It("detects empty path segments", func() {
		Expect(gcp.HasEmptySegment([]string{"projects", "p", "secrets", "s"})).To(BeFalse())
		Expect(gcp.HasEmptySegment([]string{"projects", "", "secrets", "s"})).To(BeTrue())
	})
})
