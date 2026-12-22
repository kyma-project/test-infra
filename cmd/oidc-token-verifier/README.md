# OIDC Token Verifier

The OIDC Token Verifier is a command-line tool designed to validate the OIDC token and its claim values. It is primarily used in the
oci-image-builder Azure DevOps pipeline to authenticate and ensure the integrity of the token passed to the pipeline.

The tool supports only the RS256 algorithm for verifying the token signature.
The trusted OIDC identity providers are provided by the caller in a JSON file.

## Usage

Run the OIDC Token Verifier passing a raw OIDC token in the `token` flag or in the **AUTHORIZATION** environment variable.
The token passed in the `token` flag takes precedence over the token passed in the **AUTHORIZATION** environment variable.
Pass the path to the trusted issuers file in the required `trusted-issuers-file` flag.

```bash
oidc-token-verifier verify --token "your-oidc-token" --trusted-issuers-file trusted-issuers.json
```

See all available [flags](https://github.com/kyma-project/test-infra/blob/main/cmd/oidc-token-verifier/main.go#L45-L55).

> [!IMPORTANT]
> If the trusted issuer issues a token, the tool validates the token against it.
> If the token is valid and the claims are as expected, the tool exits with the status code of `0`.
> Otherwise, it exits with the status code of `1`.

Apart from standard OIDC token validation, the tool validates the following claim values:

- **iss** - the issuer of the token
- **aud** - the audience of the token
- **job_workflow_ref** - the reference of the GitHub reusable workflow used in the calling GitHub workflow

## Trusted Issuers File

The trusted issuers file contains a JSON list of trusted OIDC issuers.
The tool rejects the file if the list is empty, contains unknown fields, duplicated issuer URLs, or an invalid issuer.

```json
[
  {
    "name": "github",
    "issuer_url": "https://token.actions.githubusercontent.com",
    "jwks_url": "https://token.actions.githubusercontent.com/.well-known/jwks",
    "expected_job_workflow_ref": "example-org/example-repo/.github/workflows/example.yml@refs/heads/main",
    "github_url": "https://github.com",
    "client_id": "example-client-id"
  }
]
```

| Field                       | Required | Description                                                                                       |
|-----------------------------|----------|---------------------------------------------------------------------------------------------------|
| `name`                      | Yes      | Human-readable name of the issuer.                                                                |
| `issuer_url`                | Yes      | OIDC issuer URL. It must use HTTPS and match the **iss** claim of the token.                      |
| `jwks_url`                  | Yes      | URL of the issuer public keys. It must use HTTPS.                                                 |
| `client_id`                 | Yes      | Expected **aud** claim value.                                                                     |
| `expected_job_workflow_ref` | No       | Expected **job_workflow_ref** claim value. If empty, the claim is not verified.                   |
| `github_url`                | No       | GitHub instance URL written to the output file. The verification fails if it's empty for the matched issuer. |

## How It Works

The OIDC Token Verifier is designed to validate the provided OIDC token and its claim values and provide a status code based on the validation
result.
The tool is not expected to be used as a long-running service but rather as a command-line tool that is run on demand as part of a larger
pipeline.
It reads the token issuer and verifies it against the trusted issuer. If the issuer is trusted, the tool proceeds to validate the token.
During the token validation, the tool uses the OIDC discovery to get the public key used to sign the token.
Once the token passes standard OIDC validation, the tool verifies the token claim values.
The tool verifies the following claim values:

- **job_workflow_ref** - the reference of GitHub reusable workflow used in the calling GitHub workflow;
  it must match the value in the **Issuer.ExpectedJobWorkflowRef** field of the trusted issuer.

If the token is valid and all claim values are as expected, the tool exits with the status code of `0`, indicating that the token is valid.
Otherwise, it exits with the status code of `1`, indicating that the token is invalid.

### Activity Diagram

![oidc-token-verifier-activity-diagram](oidc-token-verifier-activity-diagram.svg)

## Use Case

### oci-image-builder Pipeline

The tool was developed to be used in the oci-image-builder pipeline, where it authenticates and authorizes calls that trigger the pipeline.
By verifying the tokens and validating its claims against allowed values, it prevents unauthorized or malicious image builds.
This is done by ensuring that the token is issued by the trusted issuer and that the token is used in the context of the trusted GitHub
workflow reference.