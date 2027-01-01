# TusaKit distribution

GitHub Releases is the source for the native archives, SHA-256 checksums,
and package-manager files. The archive names use Go's OS and architecture
names. Choose `amd64` for x64 and `arm64` for ARM64. Use `darwin` for macOS.

| Channel | Release artifact or install command |
| --- | --- |
| Windows | Extract the `windows-amd64.zip` or `windows-arm64.zip` archive and run `.\tusakit.exe --help` in PowerShell. |
| macOS / Linux | Extract the matching `.tar.gz`, then run `./tusakit --help`. Move the executable to a directory on PATH for global use. |
| Go | `go install github.com/lohanidamodar/tusakit@latest`, or use a version such as `@v0.2.0` once tagged. The executable lands in `GOBIN` or the Go bin directory. |
| npm | After registry publication, run `npm install -g tusakit` or `npx tusakit --help`. Node 18 or newer launches the binary for its OS and architecture. |
| Scoop | Install the released `tusakit.scoop.json` by URL. A Scoop bucket can later use the same manifest for normal updates. |
| Homebrew | The release includes a checksum-pinned `tusakit.rb` formula for macOS and Linux. A maintained tap can place it in `Formula/tusakit.rb`. |

The archive and npm launcher need no Go toolchain. Generated games still
need their pinned Godot editor to run. The current release build has no
publisher signing or macOS notarization. WinGet is a follow-up channel
after the first native release, with its own community manifest submission.
[WinGet manifest submission](https://learn.microsoft.com/en-us/windows/package-manager/package/repository)

## Release

The **Build and release** workflow builds and smoke-tests native binaries
on all six OS and architecture combinations. Every run produces a
`tusakit-release` workflow artifact. A pushed version tag publishes the same
archives, npm tarball, installer manifests and checksums to GitHub Releases
after the build and package jobs pass.

Set the version in `main.go` and add the release notes to `CHANGELOG.md`. The
workflow rejects a tag that differs from the CLI version. For example, for
the first `0.2.0` release:

```sh
git tag -a v0.2.0 -m "TusaKit 0.2.0"
git push origin v0.2.0
```

Without a terminal, publish a release with a new `v0.2.0` tag on GitHub's release
page. The workflow then adds the files to that release.

The npm tarball ships all six native executables. Its launcher selects the
right one without an install script or an executable download at runtime.
The CI package job tests a local offline install. After the first npm
publication establishes ownership, configure a trusted publisher for
GitHub owner `lohanidamodar`, repository `tusakit`, workflow
`publish-npm.yml`, and the `npm publish` action. Use **Publish to npm** with
the published GitHub tag to publish later versions using OIDC. That workflow
verifies the tarball against the release checksum before publishing.
[npm trusted publishing](https://docs.npmjs.com/trusted-publishers/)

For the first npm publication, sign in to the npm account that will own
`tusakit` and publish the checksummed tarball downloaded from the GitHub
Release:

```sh
npm publish ./tusakit-0.2.0.tgz --access public
```

## Assemble the artifacts locally

Build a binary named `tusakit-<goos>-<goarch>` for each of the six pairs,
with `.exe` appended for Windows. The packaging script takes that directory
as input and writes the archives, package, checksums, and manifests into a
new output directory. On the packaging host it uses Go, Node, npm, and the
system archive tools. Assemble the distributable package on Linux, as CI
does, so the Unix executables retain their executable permissions.

```sh
node packaging/package-release.mjs dist/binaries dist/release v0.2.0
```
