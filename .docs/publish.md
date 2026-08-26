# Publishing the Troott Common Go Package

This document defines how to structure, publish, version, verify, and consume the `troott-common-go` module.

## Package Identity

Repository:

```text
https://github.com/thetroott/troott-common-go
```

Module path:

```go
module github.com/thetroott/troott-common-go
```

The repository URL and the `module` directive in `go.mod` must continue to match. Consumers use the module path when installing and importing packages.

## Required Project Structure

Public packages should remain directly under the module root:

```text
troott-common-go/
├── .docs/
│   └── publish.md
├── auth/
├── broker/
│   ├── nats/
│   └── rabbitmq/
├── crypto/
├── middleware/
├── random/
├── tests/
├── types/
├── utils/
├── .gitignore
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```

### Do Not Add a `src/` Directory

Go modules do not need a `src/` wrapper. Placing public packages under `src/` produces unnecessary import paths:

```go
// Avoid this.
import "github.com/thetroott/troott-common-go/src/utils"
```

Keep public packages at the module root instead:

```go
import "github.com/thetroott/troott-common-go/utils"
```

### Do Not Put Public Packages Under `internal/`

Go enforces special visibility rules for directories named `internal`. Packages outside the parent tree cannot import them.

For example, this package would not be available to external developers:

```text
troott-common-go/internal/utils
```

Use `internal/` only for implementation details that consumers must never import directly. All documented public packages must remain outside it.

### Do Not Add `main.go`

This repository is a library, not an executable application. A `main.go` file with `package main` creates an executable entry point and is not an equivalent of TypeScript's `index.ts`.

Go exports identifiers from each package directly. Developers import the package containing the functionality they need:

```go
import (
	"github.com/thetroott/troott-common-go/auth"
	"github.com/thetroott/troott-common-go/crypto"
	"github.com/thetroott/troott-common-go/utils"
)
```

An identifier is public when its name begins with an uppercase letter:

```go
func DateToday() {} // Exported.
func dateToday() {} // Private to its package.
```

## Initial Publication

### 1. Confirm the Module Path

From the repository root:

```bash
head -n 1 go.mod
```

Expected output:

```text
module github.com/thetroott/troott-common-go
```

### 2. Normalize Dependencies

```bash
go mod tidy
```

Commit both `go.mod` and `go.sum`. Do not add `go.sum` to `.gitignore`.

### 3. Format and Verify the Source

```bash
gofmt -w .
go test ./...
go test -race ./...
go vet ./...
```

Do not publish a version if any command fails.

Tests are stored under `tests/` and import the public packages as consumers would. This ensures tests do not rely on private package internals.

### 4. Review the Pending Release

```bash
git status
git diff
git diff --stat
```

Confirm that:

- no credentials or `.env` files are included;
- no generated binaries or coverage files are included;
- `README.md` documents new public APIs;
- exported functions, types, methods, and constants have stable names;
- breaking changes are identified before selecting a version number.

### 5. Commit and Push the Source

The current default branch is `master`:

```bash
git add .
git commit -m "Initial common Go package"
git push origin master
```

### 6. Create the First Version Tag

Go modules use semantic Git tags. Create an annotated tag:

```bash
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

Confirm that the tag is publicly visible:

```bash
git ls-remote --tags origin refs/tags/v1.0.0
```

Confirm that the tagged commit contains the correct module path:

```bash
git show v1.0.0:go.mod | head -n 1
```

### 7. Verify Direct Resolution

```bash
GOPROXY=direct \
go list -m github.com/thetroott/troott-common-go@v1.0.0
```

Expected output:

```text
github.com/thetroott/troott-common-go v1.0.0
```

### 8. Register the Version With the Public Go Proxy

```bash
GOPROXY=https://proxy.golang.org \
go list -m github.com/thetroott/troott-common-go@v1.0.0
```

The first request makes the Go proxy discover and cache the version. If the repository was recently changed from private to public, the proxy may temporarily retain an earlier `404`. Verify with `GOPROXY=direct`, wait, and retry instead of recreating the same tag.

### 9. Verify Package Documentation

Open:

```text
https://pkg.go.dev/github.com/thetroott/troott-common-go
```

Package documentation is generated from exported Go identifiers and package comments. It can take several minutes to appear after the proxy discovers a new version.

## Installing the Package

Install a specific stable version:

```bash
go get github.com/thetroott/troott-common-go@v1.0.0
```

Import only the packages required by the application:

```go
import (
	"github.com/thetroott/troott-common-go/broker/rabbitmq"
	commoncrypto "github.com/thetroott/troott-common-go/crypto"
	"github.com/thetroott/troott-common-go/utils"
)
```

After adding imports, consumers should run:

```bash
go mod tidy
go test ./...
```

## Publishing Source-Code Changes

Every published change requires a new version. Never move, overwrite, delete, and recreate a version tag that consumers may already have downloaded.

Go verifies downloaded module content using checksums. Reusing a tag with different source can cause security and checksum errors for consumers.

### 1. Make Changes on a Branch

```bash
git switch -c feat/descriptive-change
```

Implement the change, add tests, and update `README.md` when the public API changes.

### 2. Run the Release Checks

```bash
gofmt -w .
go mod tidy
go test ./...
go test -race ./...
go vet ./...
```

### 3. Select the New Version

Use semantic versioning in the form:

```text
vMAJOR.MINOR.PATCH
```

#### Patch Release

Increment `PATCH` for backward-compatible bug fixes or internal improvements that do not alter the public contract.

```text
v1.0.0 -> v1.0.1
```

Examples:

- fixing incorrect date parsing;
- correcting an error message;
- improving internal performance without changing behavior;
- adding tests or documentation only.

#### Minor Release

Increment `MINOR` for backward-compatible functionality.

```text
v1.0.1 -> v1.1.0
```

Examples:

- adding a new exported function;
- adding a new optional configuration field;
- adding a new package;
- supporting another broker capability without breaking existing callers.

Reset `PATCH` to zero when incrementing `MINOR`.

#### Major Release

Increment `MAJOR` for breaking changes.

```text
v1.4.2 -> v2.0.0
```

Examples:

- removing or renaming an exported function;
- changing argument or return types incompatibly;
- changing established behavior that consumers depend on;
- moving public packages to different import paths.

For Go modules version 2 and later, the module path must include the major-version suffix:

```go
module github.com/thetroott/troott-common-go/v2
```

Consumers then import version 2 through paths such as:

```go
import "github.com/thetroott/troott-common-go/v2/utils"
```

Do not add `/v1` to the module path for version 1.

### 4. Merge and Push the Release Commit

After review, merge the branch into `master` and push it:

```bash
git switch master
git pull origin master
git merge --no-ff feat/descriptive-change
git push origin master
```

### 5. Create a New Tag

For a patch release:

```bash
git tag -a v1.0.1 -m "Release v1.0.1"
git push origin v1.0.1
```

For a minor release:

```bash
git tag -a v1.1.0 -m "Release v1.1.0"
git push origin v1.1.0
```

For a major release after updating `go.mod` to include `/v2`:

```bash
git tag -a v2.0.0 -m "Release v2.0.0"
git push origin v2.0.0
```

### 6. Verify the New Version

Replace the example version with the version just published:

```bash
GOPROXY=direct \
go list -m github.com/thetroott/troott-common-go@v1.0.1

GOPROXY=https://proxy.golang.org \
go list -m github.com/thetroott/troott-common-go@v1.0.1
```

For version 2:

```bash
GOPROXY=https://proxy.golang.org \
go list -m github.com/thetroott/troott-common-go/v2@v2.0.0
```

### 7. Upgrade a Consuming Project

Upgrade to an exact version:

```bash
go get github.com/thetroott/troott-common-go@v1.0.1
go mod tidy
go test ./...
```

List available versions:

```bash
go list -m -versions github.com/thetroott/troott-common-go
```

Inspect the selected version:

```bash
go list -m github.com/thetroott/troott-common-go
```

## Pre-Release Versions

Use pre-release tags when a version is not ready for general use:

```bash
git tag -a v1.1.0-beta.1 -m "Release v1.1.0 beta 1"
git push origin v1.1.0-beta.1
```

Consumers must request it explicitly:

```bash
go get github.com/thetroott/troott-common-go@v1.1.0-beta.1
```

Publish the stable release using a new tag after validation:

```bash
git tag -a v1.1.0 -m "Release v1.1.0"
git push origin v1.1.0
```

## Handling a Bad Release

Do not change an existing published tag. Fix the problem and publish another patch version.

If `v1.0.1` contains a defect:

```bash
# Fix and commit the defect first.
git tag -a v1.0.2 -m "Release v1.0.2"
git push origin v1.0.2
```

If a version must be formally withdrawn, add a `retract` directive to `go.mod`:

```go
retract v1.0.1 // Contains a critical defect.
```

Commit that directive and publish a newer version containing it. Retraction warns consumers; it does not erase the old immutable version.

## Troubleshooting

### Public Proxy Returns `404`

Confirm public anonymous access:

```bash
GIT_TERMINAL_PROMPT=0 \
git -c credential.helper= \
ls-remote https://github.com/thetroott/troott-common-go.git
```

Confirm repository metadata:

```bash
gh repo view thetroott/troott-common-go \
  --json nameWithOwner,visibility,url
```

Confirm the remote tag:

```bash
git ls-remote --tags origin refs/tags/v1.0.0
```

If direct resolution succeeds while the public proxy fails, wait for the earlier `404` cache to expire and retry:

```bash
GOPROXY=direct \
go list -m github.com/thetroott/troott-common-go@v1.0.0
```

### Tagged Module Path Is Incorrect

Inspect the tag:

```bash
git show v1.0.0:go.mod | head -n 1
```

Do not rewrite a published tag. Correct `go.mod`, commit the correction, and publish a new patch version.

### Consumer Cannot Find a Package

Confirm that the package directory contains at least one non-test `.go` file and that its exported names begin with uppercase letters:

```bash
go list ./...
```

Confirm the consumer imports the package path rather than only the module root:

```go
import "github.com/thetroott/troott-common-go/utils"
```

## Official References

- [Publishing a Go module](https://go.dev/doc/modules/publishing)
- [Go module release and versioning workflow](https://go.dev/doc/modules/release-workflow)
- [Go module reference](https://go.dev/ref/mod)
- [Semantic import versioning](https://go.dev/blog/v2-go-modules)
- [Go package documentation](https://pkg.go.dev/about)
