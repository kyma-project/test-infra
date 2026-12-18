package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kyma-project/test-infra/cmd/oidc-token-verifier/mocks"
	tioidc "github.com/kyma-project/test-infra/pkg/oidc"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/zap"
)

var _ = Describe("Output", func() {
	var (
		logger         Logger
		issuerProvider *mainmocks.MockTrustedIssuerProvider
		issuer         tioidc.Issuer
		out            output
	)

	BeforeEach(func() {
		logger = zap.NewNop().Sugar()
		issuerProvider = &mainmocks.MockTrustedIssuerProvider{}
		issuer = tioidc.Issuer{
			Name:                   "test-issuer",
			IssuerURL:              "https://test-issuer.com",
			JWKSURL:                "https://test-issuer.com/jwks",
			ExpectedJobWorkflowRef: "test-workflow",
			GithubURL:              "https://github-test.com",
			ClientID:               "test-client-id",
		}
		out = output{}
	})

	Describe("setGithubURLOutput", func() {
		Context("when the Github URL is found in the tokenProcessor trusted issuer", func() {
			It("should set the Github URL in the output struct", func() {
				issuerProvider.On("GetIssuer").Return(issuer)

				err := out.setGithubURLOutput(logger, issuerProvider)
				Expect(err).NotTo(HaveOccurred(), "Expected no error, but got: %v", err)
				Expect(out.GithubURL).To(Equal(issuer.GithubURL), "Expected Github URL to be %s, but got %s", issuer.GithubURL, out.GithubURL)
			})
		})

		Context("when the Github URL is not found in the tokenProcessor trusted issuer", func() {
			It("should return an error", func() {
				issuer.GithubURL = ""
				issuerProvider.On("GetIssuer").Return(issuer)

				err := out.setGithubURLOutput(logger, issuerProvider)
				Expect(err).To(HaveOccurred(), "Expected an error, but got none")
				Expect(err).To(MatchError(fmt.Errorf("github URL not found in the tokenProcessor trusted issuer: %s", issuerProvider.GetIssuer())), "Expected error message to be 'github URL not found in the tokenProcessor trusted issuer', but got %s", err)
				Expect(out.GithubURL).To(BeEmpty(), "Expected Github URL to be empty, but got %v", out.GithubURL)
			})
		})
	})

	Describe("setClientIDOutput", func() {
		Context("when the Client ID is found in the tokenProcessor trusted issuer", func() {
			It("should set the Client ID in the output struct", func() {
				issuerProvider.On("GetIssuer").Return(issuer)

				err := out.setClientIDOutput(logger, issuerProvider)
				Expect(err).NotTo(HaveOccurred(), "Expected no error, but got: %v", err)
				Expect(out.ClientID).To(Equal(issuer.ClientID), "Expected Client ID to be %s, but got %s", issuer.ClientID, out.ClientID)
			})
		})

		Context("when the Client ID is not found in the tokenProcessor trusted issuer", func() {
			It("should return an error", func() {
				issuer.ClientID = ""
				issuerProvider.On("GetIssuer").Return(issuer)

				err := out.setClientIDOutput(logger, issuerProvider)
				Expect(err).To(HaveOccurred(), "Expected an error, but got none")
				Expect(err).To(MatchError(fmt.Errorf("client ID not found in the tokenProcessor trusted issuer: %s", issuerProvider.GetIssuer())), "Expected error message to be 'client ID not found in the tokenProcessor trusted issuer', but got %s", err)
				Expect(out.ClientID).To(BeEmpty(), "Expected Client ID to be empty, but got %v", out.ClientID)
			})
		})
	})

	Describe("writeOutputFile", func() {
		var filePath = "./output.json"

		BeforeEach(func() {
			// Verify if the path exists and is writable
			file, err := os.Create(filePath)
			Expect(err).NotTo(HaveOccurred(), "Expected no error creating the file, but got: %v", err)
			file.Close()
		})

		AfterEach(func() {
			// Remove created artifacts
			err := os.Remove(filePath)
			Expect(err).NotTo(HaveOccurred(), "Expected no error removing the file, but got: %v", err)
		})

		Context("when the output file is successfully written", func() {
			It("should write the output values to the json file", func() {
				out.GithubURL = issuer.GithubURL
				out.ClientID = issuer.ClientID

				err := out.writeOutputFile(logger, filePath)
				Expect(err).NotTo(HaveOccurred(), "Expected no error, but got: %v", err)

				file, err := os.Open(filePath)
				Expect(err).NotTo(HaveOccurred(), "Expected no error opening the file, but got: %v", err)
				defer file.Close()

				var writtenOutput output
				err = json.NewDecoder(file).Decode(&writtenOutput)
				Expect(err).NotTo(HaveOccurred(), "Expected no error decoding the file, but got: %v", err)
				Expect(writtenOutput).To(Equal(out), "Expected written output to be %v, but got %v", out, writtenOutput)
			})
		})

		Context("when there is an error creating the output file", func() {
			It("should return an error", func() {
				filePath := "/invalid-path/output.json"

				err := out.writeOutputFile(logger, filePath)
				Expect(err).To(HaveOccurred(), "Expected an error, but got none")
			})
		})
	})
})

var _ = Describe("loadTrustedIssuers", func() {
	const validIssuersJSON = `[{"name":"test-issuer","issuer_url":"https://test-issuer.com",` +
		`"jwks_url":"https://test-issuer.com/jwks","github_url":"https://github-test.com","client_id":"test-client-id"}]`

	var logger Logger

	BeforeEach(func() {
		logger = zap.NewNop().Sugar()
	})

	It("should load trusted issuers from a valid JSON file", func() {
		trustedIssuersPath := filepath.Join(GinkgoT().TempDir(), "trusted-issuers.json")
		Expect(os.WriteFile(trustedIssuersPath, []byte(validIssuersJSON+"\n"), 0o600)).To(Succeed())

		trustedIssuers, err := loadTrustedIssuers(logger, trustedIssuersPath)
		Expect(err).NotTo(HaveOccurred())
		Expect(trustedIssuers.Names()).To(Equal([]string{"test-issuer"}))
	})

	It("should return an error when the file does not exist", func() {
		_, err := loadTrustedIssuers(logger, filepath.Join(GinkgoT().TempDir(), "missing.json"))
		Expect(err).To(MatchError(ContainSubstring("open trusted issuers file")))
	})

	It("should return an error when the file contains malformed JSON", func() {
		trustedIssuersPath := filepath.Join(GinkgoT().TempDir(), "trusted-issuers.json")
		Expect(os.WriteFile(trustedIssuersPath, []byte(`[{"name":`), 0o600)).To(Succeed())

		_, err := loadTrustedIssuers(logger, trustedIssuersPath)
		Expect(err).To(MatchError(ContainSubstring("decode trusted issuers file")))
	})

	It("should return an error when the file contains unknown fields", func() {
		trustedIssuersPath := filepath.Join(GinkgoT().TempDir(), "trusted-issuers.json")
		Expect(os.WriteFile(trustedIssuersPath, []byte(`[{"name":"test-issuer","unknown":"value"}]`), 0o600)).To(Succeed())

		_, err := loadTrustedIssuers(logger, trustedIssuersPath)
		Expect(err).To(MatchError(ContainSubstring(`unknown field "unknown"`)))
	})

	DescribeTable("should return an error when the file contains data after the issuer list",
		func(fileContent string) {
			trustedIssuersPath := filepath.Join(GinkgoT().TempDir(), "trusted-issuers.json")
			Expect(os.WriteFile(trustedIssuersPath, []byte(fileContent), 0o600)).To(Succeed())

			_, err := loadTrustedIssuers(logger, trustedIssuersPath)
			Expect(err).To(MatchError(ContainSubstring("unexpected data after issuer list")))
		},
		Entry("trailing malformed data", validIssuersJSON+` garbage`),
		Entry("second JSON value", validIssuersJSON+` [{"name":"second-issuer"}]`),
		Entry("trailing closing bracket", validIssuersJSON+` ]`),
	)

	It("should return an error when the file contains invalid issuers", func() {
		trustedIssuersPath := filepath.Join(GinkgoT().TempDir(), "trusted-issuers.json")
		Expect(os.WriteFile(trustedIssuersPath, []byte(`[]`), 0o600)).To(Succeed())

		_, err := loadTrustedIssuers(logger, trustedIssuersPath)
		Expect(err).To(MatchError(ContainSubstring("trusted issuers list is empty")))
	})
})
