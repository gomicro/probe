# Probe

[![Build](https://github.com/gomicro/probe/actions/workflows/build.yml/badge.svg?branch=main)](https://github.com/gomicro/probe/actions/workflows/build.yml?query=branch%3Amain)
[![Go Reference](https://pkg.go.dev/badge/github.com/gomicro/probe.svg)](https://pkg.go.dev/github.com/gomicro/probe)
[![Release](https://img.shields.io/github/v/release/gomicro/probe)](https://github.com/gomicro/probe/releases/latest)
[![License](https://img.shields.io/github/license/gomicro/probe)](LICENSE.md)

Probe provides lightweight health checks for services running in minimal containers.

## Primary Use Case

Scratch containers do not include tools such as `curl`. Probe can be bundled
with a container to check service health without adding those tools.

## Usage

Run `probe --help` for supported options.
