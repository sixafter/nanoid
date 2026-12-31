# prng-chacha

[![License: Apache 2.0](https://img.shields.io/badge/license-Apache%202.0-blue?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/github/go-mod/go-version/sixafter/prng-chacha)](https://img.shields.io/github/go-mod/go-version/sixafter/prng-chacha)
[![Go Reference](https://pkg.go.dev/badge/github.com/sixafter/prng-chacha.svg)](https://pkg.go.dev/github.com/sixafter/prng-chacha)
[![Context7](https://img.shields.io/badge/Context7-docs-blue?style=flat-square)](https://context7.com/sixafter/prng-chacha)

---

## Status

### Build & Test

[![CI](https://github.com/sixafter/prng-chacha/workflows/ci/badge.svg)](https://github.com/sixafter/prng-chacha/actions)
[![GitHub issues](https://img.shields.io/github/issues/sixafter/prng-chacha)](https://github.com/sixafter/prng-chacha/issues)

### Quality

[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=six-after_prng-chacha&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=six-after_prng-chacha)
![CodeQL](https://github.com/sixafter/prng-chacha/actions/workflows/codeql-analysis.yaml/badge.svg)
[![Security Rating](https://sonarcloud.io/api/project_badges/measure?project=six-after_prng-chacha&metric=security_rating)](https://sonarcloud.io/summary/new_code?id=six-after_prng-chacha)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/sixafter/prng-chacha/badge)](https://scorecard.dev/viewer/?uri=github.com/sixafter/prng-chacha)

### Package and Deploy

[![Release](https://github.com/sixafter/prng-chacha/workflows/release/badge.svg)](https://github.com/sixafter/prng-chacha/actions)

---
## Overview 

The `prng` package provides a high-performance, cryptographically secure pseudo-random number generator (CSPRNG) that implements the `io.Reader` interface. Designed for concurrent use, it leverages the ChaCha20 cipher stream to efficiently generate random bytes.

Technically, this PRNG is not pseudo-random but is cryptographically random.

The package includes a global `Reader` and a `sync.Pool` to manage PRNG instances, ensuring low contention and optimized performance.

Please see the [godoc](https://pkg.go.dev/github.com/sixafter/prng-chacha) for detailed documentation.

The documentation is also indexed on [Context7](https://context7.com/sixafter/prng-chacha) for use with AI coding assistants. Use the library ID `/sixafter/prng-chacha` with the Context7 MCP server or any Context7-aware tool.

---

## Features

* **Cryptographic Security:** Utilizes the [ChaCha20](https://pkg.go.dev/golang.org/x/crypto/chacha20) cipher for secure random number generation. 
* **Concurrent Support:** Includes a thread-safe global `Reader` for concurrent access. 
    * Up to 98% faster when using the `prng.Reader` as a source for v4 UUID generation using Google's [UUID](https://pkg.go.dev/github.com/google/uuid) package as compared to using the default rand reader.
    * See the benchmark results [here](BENCHMARKS.md#uuid-generation).
* **Efficient Resource Management:** Uses a `sync.Pool` to manage PRNG instances, reducing the overhead on `crypto/rand.Reader`. 
* **Extensible API:** Allows users to create and manage custom PRNG instances via `NewReader`.
- **UUID Generation Source:** Can be used as the `io.Reader` source for UUID generation with the [`google/uuid`](https://pkg.go.dev/github.com/google/uuid) package and similar libraries, providing cryptographically secure, deterministic UUIDs using PRNG-CHACHA.

---

## Verify with Cosign

[Cosign](https://github.com/sigstore/cosign) is used to sign releases for integrity verification.

To verify the integrity of the release tarball, you can use Cosign to check the signature against the public key.

```sh
# Fetch the latest release tag from GitHub API (e.g., "v1.24.1")
TAG=$(curl -s https://api.github.com/repos/sixafter/prng-chacha/releases/latest | jq -r .tag_name)

# Remove leading "v" for filenames (e.g., "v1.24.1" -> "1.24.1")
VERSION=${TAG#v}

# ---------------------------------------------------------------------
# Verify the source archive using Sigstore bundles
# ---------------------------------------------------------------------

# Download the release tarball and its signature bundle
curl -LO "https://github.com/sixafter/prng-chacha/releases/download/${TAG}/prng-chacha-${VERSION}.tar.gz"
curl -LO "https://github.com/sixafter/prng-chacha/releases/download/${TAG}/prng-chacha-${VERSION}.tar.gz.sigstore.json"

# Verify the tarball with Cosign using the published public key
cosign verify-blob \
  --key "https://raw.githubusercontent.com/sixafter/prng-chacha/main/cosign.pub" \
  --bundle "prng-chacha-${VERSION}.tar.gz.sigstore.json" \
  "prng-chacha-${VERSION}.tar.gz"

# ---------------------------------------------------------------------
# Verify the checksums manifest using Sigstore bundles
# ---------------------------------------------------------------------

curl -LO "https://github.com/sixafter/prng-chacha/releases/download/${TAG}/checksums.txt"
curl -LO "https://github.com/sixafter/prng-chacha/releases/download/${TAG}/checksums.txt.sigstore.json"

cosign verify-blob \
  --key "https://raw.githubusercontent.com/sixafter/prng-chacha/main/cosign.pub" \
  --bundle "checksums.txt.sigstore.json" \
  "checksums.txt"

# ---------------------------------------------------------------------
# Confirm local artifact integrity
# ---------------------------------------------------------------------

shasum -a 256 -c checksums.txt
```

If valid, Cosign will output:

```shell
Verified OK
```

---

## Verify Go module

To validate that the Go module archive served by GitHub, go mod download, and the Go
proxy are all consistent, run the `module-verify` target. This performs a full cross-check
of the tag archive and module ZIPs to confirm they match byte-for-byte.

---

## Installation

```bash
go get -u github.com/sixafter/prng-chacha
```

---

## Usage

## Usage

Global Reader:

```go
package main

import (
  "fmt"
  
  "github.com/sixafter/prng-chacha"
)

func main() {
  buffer := make([]byte, 64)
  n, err := prng.Reader.Read(buffer)
  if err != nil {
      // Handle error
  }
  fmt.Printf("Read %d bytes of random data: %x\n", n, buffer)
}
```

Replacing default random reader for UUID Generation:

```go
package main

import (
  "fmt"

  "github.com/google/uuid"
  "github.com/sixafter/prng-chacha"
)

func main() {
  // Set the global random reader for UUID generation
  uuid.SetRand(prng.Reader)

  // Generate a new v4 UUID
  u := uuid.New()
  fmt.Printf("Generated UUID: %s\n", u)
}
```

---

## Performance Benchmarks

See [BENCHMARKS](BENCHMARKS.md) for raw random byte generation and UUID generation results.

---

## Contributing

Contributions are welcome. See [CONTRIBUTING](CONTRIBUTING.md)

---

## License

This project is licensed under the [Apache 2.0 License](https://choosealicense.com/licenses/apache-2.0/). See [LICENSE](LICENSE) file.
