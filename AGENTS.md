# Agent Instructions

<Overview>
Probe is a lightweight HTTP and gRPC health-check CLI for minimal Docker images, including `scratch`. It lets container health checks probe a service without bundling tools such as `curl`.
</Overview>

<TechStack>
- Go 1.26, as declared in `go.mod` and selected by CI.
- The CLI uses `cobra`; gRPC health checks use `google.golang.org/grpc`; HTTP checks use the standard library.
- `gomicro/trust` supplies CA certificates, and `golangci-lint` checks Go code.
- `gomicro/forge` runs build, test, and maintenance tasks; GitHub Actions and GoReleaser handle CI and releases.
</TechStack>

<BuildValidate>
```sh
forge fmt
```

```sh
forge vet
```

```sh
forge build
```

```sh
forge test
```

```sh
forge lint
```
</BuildValidate>

<RepositoryLayout>
| Directory | Purpose |
| --- | --- |
| `cmd/` | Cobra command setup and HTTP/gRPC probe behavior. |
| `fmt/` | Probe-specific output and verbose formatting. |
| `vendor/` | Vendored Go dependencies; regenerate through Go module tooling. |
</RepositoryLayout>

<ArchitectureNotes>
- `main.go` delegates to `cmd.Execute`; command configuration and probe behavior live in `cmd/`.
- HTTP probes succeed only for status `200`; gRPC probes require the health service to report `SERVING`.
- Unit tests are colocated with the packages they exercise.
- `forge deploy` publishes release artifacts; verify the prior release attempt did not publish the tag before retrying.
</ArchitectureNotes>

<KeyConventions>
- Keep CLI wiring and probe behavior in `cmd/`; keep `main.go` limited to startup.
- Preserve the HTTP `200` and gRPC `SERVING` success contracts.
- Keep Probe-specific probe and verbose output consistent with the formatting helpers in `fmt/`.
- Never edit `vendor/` by hand; regenerate it with `go mod vendor`.
- Define maintenance tasks in `forge.yaml` and keep CI aligned with those tasks.
</KeyConventions>

<UpdateProtocol>
When changes or conversations suggest durable repository-wide facts or conventions, propose the exact addition, update, or removal. Classify proposed conventions as hard rules or guidelines. Wait for explicit approval before editing this file, and remove stale guidance only within the approved scope.
</UpdateProtocol>
