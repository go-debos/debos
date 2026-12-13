# Go version and dependency policy

This document describes which Go version debos requires and how its Go
module dependencies are kept up to date. The same policy applies to
[fakemachine](https://github.com/go-debos/fakemachine).

## Why

debos is packaged for Debian, which builds using only the Go toolchain and Go
libraries packaged in the archive. If `go.mod` asks for a newer Go version, or
newer library versions, than Debian ships, the Debian package cannot be built
(or backported) without extra work.

Historically, compatibility with Debian stable's Go version was important
for integrating debos into the Apertis SDK. That is less of a concern now,
as Apertis uses Debian stable's debos package and users are encouraged to
use the debos container images. Staying close to Debian is still the
simplest way to keep debos easy to package and to build from source.

## Policy

1. Prefer the Go version in Debian stable. The `go` directive in
   `go.mod` should not be higher than the Go version packaged in Debian
   stable (`golang-defaults`).
2. Bumping to a Go version in Debian stable-backports is acceptable
   where there is a real benefit, for example to support a newer
   dependency that is really needed. The reason must be given in the
   commit message or pull request.
3. Avoid unnecessarily bumping the minimum Go version. In particular,
   a routine dependency update is not a reason to raise it.
4. Keep dependencies in `go.mod` aligned with the versions packaged in
   Debian, i.e. the same minor version. If a newer version is needed, the
   Debian package should be updated as well.

A `go` directive newer than anything in stable-backports is outside this
policy and needs discussion with the maintainers first.

## Handling Dependabot updates

Dependabot proposes updates without regard for this policy and does not
reliably keep the `go` directive unchanged. When reviewing a pull request
that changes `go.mod`:

- If it raises the `go` directive, check that it is still within the
  policy above. If it is not justified, do not merge it; pin or close the
  update instead.
- If it moves a dependency ahead of the version in Debian, decide whether
  the update is needed. If it is, make sure the Debian package is updated
  too (or tracked for update) before relying on it.
- If it only moves a dependency within the same minor version as Debian,
  it can generally be merged as normal.
