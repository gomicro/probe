# Probe

[![Build](https://github.com/gomicro/probe/actions/workflows/build.yml/badge.svg?branch=main)](https://github.com/gomicro/probe/actions/workflows/build.yml?query=branch%3Amain)
[![Go Reference](https://pkg.go.dev/badge/github.com/gomicro/probe.svg)](https://pkg.go.dev/github.com/gomicro/probe)
[![Release](https://img.shields.io/github/v/release/gomicro/probe)](https://github.com/gomicro/probe/releases/latest)
[![License](https://img.shields.io/github/license/gomicro/probe)](LICENSE.md)

Probe checks HTTP and gRPC services without requiring a shell or tools such as
`curl` in the container.

## Primary Use Case

Scratch images contain only the files you add. Bundle Probe alongside your
application so a container health check can reach it without a larger base
image.

```text
scratch image
  |-- application
  `-- probe --> application health endpoint
```

## Example

Copy Probe into a scratch image alongside a statically linked Linux/amd64
application binary named `app` in the build context:

```dockerfile
FROM scratch

COPY --from=ghcr.io/gomicro/probe:latest /probe /probe
COPY app /app

ENTRYPOINT ["/app"]
```

Configure your container health check to invoke Probe against the application.

## Usage

Run `probe --help` for supported options.
