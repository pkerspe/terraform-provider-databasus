# Repository guidance for agents

## Project and navigation

This repository implements `registry.terraform.io/pkerspe/databasus`, a Go Terraform provider built with the Terraform Plugin Framework.

- `internal/provider/`: provider configuration, resource/data-source schemas, Terraform lifecycle methods, and acceptance tests. Register new resources and data sources in `provider.go`.
- `internal/client/`: shared HTTP transport, authentication, API models, request serialization, and response-to-Terraform mappings. Resource-specific API code lives in `client_*_specs.go`.
- `examples/`: Terraform examples used by documentation generation and local testing.
- `internal/provider/provider.md`: embedded provider overview and compatibility table; this is the source for the generated provider introduction.
- `docs/`: generated Terraform Registry documentation.
- `tools/`: separate Go module containing documentation and copyright generators.

Use the Go version declared in `go.mod`; the README's minimum version may lag behind it. For build, lint, test, and generation commands, use the explicit targets in `GNUmakefile`.

## Implementation conventions

- Use Terraform Plugin Framework APIs and `terraform-plugin-testing` helpers. `.golangci.yml` disallows direct imports of the legacy Plugin SDK helpers.
- Keep HTTP behavior in `internal/client/` and Terraform diagnostics/state handling in `internal/provider/`. Extend the corresponding models and mappings together when changing a schema or API payload.
- Use framework `types` values and matching `tfsdk` tags for Terraform models. Preserve null/unknown semantics when converting values and choosing defaults.
- Append framework diagnostics and return on errors before making API calls or writing state. Follow neighboring implementations for configure-time type checks and import-state support.
- In resource `Read`, use `ErrorDetails.IsNotFound()` to distinguish missing remote objects, then remove them from Terraform state. Databasus can report a missing record through an error body rather than HTTP 404.
- Preserve existing Terraform attribute names and state behavior unless the task explicitly calls for a compatibility change. Verify computed IDs and server-populated fields are mapped into state.
- Keep authentication caching scoped to each provider instance and protected by its mutex; concurrent configuration must not repeatedly replace the session token.
- Add Go files with the surrounding copyright/SPDX header style and format changed Go files with `gofmt`.

## Validation

Run explicit targets rather than bare `make`: the default also installs the provider and regenerates files.

| Command | Purpose |
| --- | --- |
| `make build` | Compile all root-module packages. |
| `make lint` | Run the configured `golangci-lint` checks. |
| `make test` | Run Go tests with coverage; acceptance cases normally skip unless `TF_ACC=1`. |
| `go test ./internal/client` | Run focused API-contract tests without a live Databasus service. |
| `make testacc` | Run acceptance tests against live services with `TF_ACC=1`. |
| `make generate` | Update copyright headers, format examples, and regenerate provider docs. Requires Terraform CLI. |

- For client/API changes, add focused contract tests alongside `internal/client/client_api_contract_test.go`; use `httptest` for HTTP behavior and direct assertions for payload/mapping behavior.
- For Terraform behavior, extend the adjacent `*_resource_test.go` or `*_data_source_test.go` using the protocol-v6 factories in `internal/provider/test_helpers.go`. Cover the affected lifecycle and state behavior.
- Acceptance tests create and delete real resources. Use a disposable test instance, and verify the endpoint and credentials in `test_helpers.go` before enabling `TF_ACC`.
- Before acceptance testing, read `.github/workflows/test.yml` for CI service setup and `docker_compose/docker-compose.yml` for local setup. They differ in Databasus versions, ports, and initialization; the Compose stack is not automatically equivalent to CI.
- The local manual smoke-test directory is spelled `examples/provider-install-verfication/` (the spelling is intentional here to match the actual path).
- Report checks actually run and distinguish skipped acceptance tests from verified live-service behavior.

## Documentation and generated files

When changing provider configuration, resources, or data sources:

1. Update schema `MarkdownDescription` values, the corresponding Terraform example, and `internal/provider/provider.md` when relevant.
2. Run `make generate`; edit these sources rather than generated pages in `docs/`.
3. Inspect the resulting diff. Generation also updates copyright headers and formats all examples, so separate unrelated churn from the intended change.

CI reruns generation and expects no remaining diff. Treat `tools/go.mod` and `tools/go.sum` as a separate module when changing generator dependencies.

## Credentials and debugging

The Docker Compose configuration, bundled certificates, and sample credentials are development fixtures, not production configuration. Use disposable credentials for testing.

`TF_DATABASUS_DEBUG=1` (also enabled by `make testaccdebug`) logs API request and response bodies to stderr. These can contain passwords and other secrets; sanitize logs before sharing them.
