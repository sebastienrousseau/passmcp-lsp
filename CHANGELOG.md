<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com> -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

# Changelog

All notable changes to passmcp-lsp are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions are
[Semantic Versioning](https://semver.org/) shaped.

**This repository carries passmcp's version.** It is in lockstep with
[passmcp](https://github.com/sebastienrousseau/passmcp): every repository in
the family carries one version, and a release here with nothing in it is the
version rule working.

## [Unreleased]

### Security

- **`minimatch` 11.0.10 in the VS Code extension** fixes
  [GHSA-3924-r96c-gp9w](https://github.com/advisories/GHSA-3924-r96c-gp9w)
  (low), which affects 11.0.6 to 11.0.9. The `overrides` floor moves
  from `^11.0.8` to `^11.0.10` so no affected version can resolve
  ([#34](https://github.com/sebastienrousseau/passmcp-lsp/pull/34)).

### Changed

- **GitHub Actions updated**: `actions/setup-node` 7.2.0
  ([#35](https://github.com/sebastienrousseau/passmcp-lsp/pull/35)).

## [0.0.11] - 2026-12-03

### Added

- **ClusterFuzzLite fuzzes every pull request.** `FuzzParse` and
  `FuzzFraming` are built with libFuzzer and AddressSanitizer
  (`.clusterfuzzlite/`) and fuzzed for five minutes per pull request
  (`cflite_pr.yml`), alongside the `make fuzz` run. The actions and the
  OSS-Fuzz builder image are pinned, and `DEVELOPMENT.md` records them.

### Changed

- **In lockstep with passmcp 0.0.11**: passmcp-reporting is required at
  v0.0.11, whose verifier packages are unchanged from v0.0.10.
- **Tool definitions are checked against MCP 2026-07-28**, not
  2025-11-25. An `outputSchema` may now have any root `type`, an array
  included, as the revision allows; `inputSchema` still needs
  `"type": "object"`.
- **New code `tool/x-mcp-header`** (error): an `x-mcp-header` value
  that is empty, not an HTTP field-name token, or repeats another
  ignoring case, or that sits on a property not of type `integer`,
  `string` or `boolean` or not reached from the root through
  `properties` alone. A Streamable HTTP client must drop such a tool
  from `tools/list`.
- **Upgrade the VS Code extension dependencies** in `/editors/vscode`:
  `vscode-languageclient` 12.0.0, `@vscode/vsce` 4.1.1 and `@types/node`
  26.6.11 ([#30](https://github.com/sebastienrousseau/passmcp-lsp/pull/30)).
- **GitHub Actions updated**: `actions/setup-go` 7.1.0,
  `github/codeql-action` 4.39.5, `DavidAnson/markdownlint-cli2-action`
  25.1.0, `sigstore/cosign-installer` 4.1.4 and `ossf/scorecard-action`
  2.6.0 ([#31](https://github.com/sebastienrousseau/passmcp-lsp/pull/31)).

### Deprecated

- **`tool/execution`** checks `execution.taskSupport`, a 2025-11-25
  field. 2026-07-28 moved tasks into the `io.modelcontextprotocol/tasks`
  extension, which has no per-tool field. Its message now says so. Under
  the deprecation window in the README's Stability guarantees, the code
  keeps working in 0.0.12 and is removed in 0.0.13.

### Security

- **Floor `minimatch` at 11.0.8 in `/editors/vscode`.** The override
  `^11.0.1` resolved 11.0.4, inside GHSA-cf2h-pxjq-68xw and
  GHSA-hqmv-qgp3-jx75; it now resolves 11.0.9.

- **Go 1.26.11 is the minimum toolchain**, from 1.26.9. The `go`
  directive moves so no build resolves a standard library affected by
  GO-2026-6809 (`crypto/x509`, fixed in 1.26.10) or GO-2026-6859
  (`net/http`, fixed in 1.26.11). govulncheck found neither reachable
  from this module under 1.26.9; the floor keeps every build off the
  affected standard library.

## [0.0.10] - 2026-11-13

In lockstep with passmcp 0.0.10, which brings the six Apache-2.0 MCP
language SDKs into the 15-repository lockstep stream. The language server's
own code, its diagnostics and the VS Code extension's behaviour are
unchanged from 0.0.9.

### Changed

- **In lockstep with passmcp 0.0.10**: passmcp-reporting is required at
  v0.0.10, whose `attestation` and `a2a` verifiers are unchanged from
  v0.0.9, and crosschecks run against passmcp v0.0.10. The VS Code
  extension's version moves to 0.0.10.
- **README family table lists all 15 lockstep repositories** at `0.0.10`,
  adding `passmcp-sdk-go`, `passmcp-sdk-python`, `passmcp-sdk-java`,
  `passmcp-sdk-cpp`, `passmcp-sdk-typescript`, and `passmcp-sdk-rust`.

## [0.0.9] - 2026-11-12

In lockstep with passmcp 0.0.9. The language server's own code and its
diagnostics are unchanged from 0.0.8; the VS Code extension updates its
dependencies and floors transitive advisories.

### Changed

- **In lockstep with passmcp 0.0.9**: passmcp-reporting is required at
  v0.0.9, whose `attestation` and `a2a` verifiers are unchanged from
  v0.0.8, and crosschecks run against passmcp v0.0.9 (hover guidance for
  new checks such as `protocol.unknown_resource` comes directly from
  `passmcp explain`). The VS Code extension's version moves to 0.0.9.
- **Upgrade the VS Code extension dependencies** in `/editors/vscode`:
  `vscode-languageclient` 11.0.0, `@vscode/vsce` 4.1.0 and `@types/node`
  26.6.6 ([#20](https://github.com/sebastienrousseau/passmcp-lsp/pull/20)).
- **GitHub Actions updated**: `github/codeql-action` 4.39.3,
  `sigstore/cosign-installer` 4.1.3, `DavidAnson/markdownlint-cli2-action`
  25.0.0 and `actions/setup-python` 7.1.0
  ([#15](https://github.com/sebastienrousseau/passmcp-lsp/pull/15),
  [#21](https://github.com/sebastienrousseau/passmcp-lsp/pull/21),
  [#25](https://github.com/sebastienrousseau/passmcp-lsp/pull/25)).

### Security

- **Floor `minimatch`, `qs` and `@azure/msal-node` in `/editors/vscode`.**
  `overrides` pins `@azure/msal-node` 7.1.0 (GHSA-xcx6-jx8p-x3h5,
  [#17](https://github.com/sebastienrousseau/passmcp-lsp/pull/17)),
  `minimatch` `^11.0.1` resolving 11.0.4 (GHSA-g3hv-75wg-m249) and `qs`
  `^6.16.1` resolving 6.17.1 (GHSA-6pq8-jhm2-2vcw,
  [#24](https://github.com/sebastienrousseau/passmcp-lsp/pull/24)).
- **Bump `certifi` to 2026.10.19 in `/docs`** (PYSEC-2026-4320,
  GHSA-6q48-6c7w-9gw2,
  [#16](https://github.com/sebastienrousseau/passmcp-lsp/pull/16)).

## [0.0.8] - 2026-10-18

In lockstep with passmcp 0.0.8. The language server's own code, its
diagnostics and the VS Code extension's behaviour are unchanged from
0.0.7.

### Changed

- **In lockstep with passmcp 0.0.8**: passmcp-reporting is required at
  v0.0.8, whose `attestation` and `a2a` verifiers are unchanged from
  v0.0.7, and crosschecks run against passmcp v0.0.8. The VS Code
  extension's version moves to 0.0.8.
- **The release workflow runs `goreleaser/goreleaser-action` 7.3.0**
  (from 7.2.3), pinned by commit
  ([#12](https://github.com/sebastienrousseau/passmcp-lsp/pull/12)).

### Fixed

- **Issue templates exist, and SUPPORT.md no longer sends questions to
  GitHub Discussions**, which are not enabled. SUPPORT.md asked reporters
  to "use the templates" when there were none; the bug report and feature
  request forms and the chooser (vulnerabilities to private reporting,
  check verdicts to passmcp) are added, and a question is a GitHub issue.

## [0.0.7] - 2026-10-17

passmcp-lsp did not ship a 0.0.6, so its next release moves from 0.0.5
to the family's 0.0.7. The language server's own code is unchanged.

### Changed

- **In lockstep with passmcp 0.0.7**: passmcp-reporting is required at
  v0.0.7, and crosschecks run against passmcp v0.0.7.
- **Bump `@types/node` to 26.6.5** in `/editors/vscode`
  ([#9](https://github.com/sebastienrousseau/passmcp-lsp/pull/9)).
  `@types/vscode` stays at 1.91, the oldest VS Code the extension
  supports, so `vsce` still packages it, and Dependabot no longer
  proposes minor or major updates of it.
- **Bump the GitHub Actions group**: `actions/setup-node` 7.1.0,
  `actions/upload-artifact` 7.0.2, `github/codeql-action` 4.38.3 and
  `ossf/scorecard-action` 2.5.0
  ([#10](https://github.com/sebastienrousseau/passmcp-lsp/pull/10)).

### Fixed

- **`make lockstep` explains a CHANGELOG with no version heading**
  instead of failing without a message.
- **The 0.0.5 release highlights** said `@types/vscode` moved to
  1.140.0. It stayed at 1.91.0 in that release, and still does.

### Security

- **Require Go 1.26.9.** The release binaries are built with the
  toolchain `go.mod` names, and 1.26.8's standard library carries
  GO-2026-6599 to GO-2026-6617, all fixed in 1.26.9. govulncheck found
  none of them reachable from this code, but the binaries would still
  ship the affected packages. The family moves to one toolchain.

## [0.0.5] - 2026-10-12

### Changed

- **In lockstep with passmcp 0.0.5**: passmcp-reporting is required at
  v0.0.5, and crosschecks run against passmcp v0.0.5.
- **Bump `@types/node` and `@types/vscode`** in `/editors/vscode`.

## [0.0.4] — 2026-09-30

The family's fourth release. Nothing in the language server changed; the
version moves with passmcp 0.0.4.

### Added

- **A README demo**, rendered from `.github/demo.tape` by `make demo`: the
  check command flagging a misspelled key in a passmcp policy, then
  passing once it is fixed.

### Changed

- **Release pages are published in the family layout** by the release
  workflow itself (Highlights, What's Changed, Checksums, Full Changelog),
  so no page is rewritten by hand after a release.
- **In lockstep with passmcp 0.0.4.** passmcp-lsp requires
  passmcp-reporting v0.0.4, whose attestation API is unchanged, and its
  policy rules and hover are cross-checked against passmcp v0.0.4.

### Fixed

- **The README's install section**: it said `go install` waits on
  satellion.com serving the module's import path. The site has served it
  since its 0.0.3 deploy, and `go install
  satellion.com/passmcp-lsp/cmd/passmcp-lsp@v0.0.3` works.

## [0.0.3] — 2026-09-30

The family's third release. Nothing in the language server changed; the
version moves with passmcp, whose family manifest now lists passmcp-lsp
as released.

### Changed

- **The VS Code extension builds with TypeScript 7.0** and the Node 26
  type definitions. The VS Code API types stay at 1.91, the oldest VS
  Code the extension supports, so `vsce` still packages it for the same
  editors.

### Fixed

- **The README says 0.0.2 is released.** It still called every capability
  "Not yet released" and the tag missing after 0.0.2 shipped; it also
  said `go install` works, which it does not until satellion.com serves
  the module's import path.

## [0.0.2] — 2026-09-29

The first version. passmcp-lsp was never tagged at 0.0.1, so it first
ships at the family's version, 0.0.2.

### Added

- **A language server for MCP artefacts**, over stdio: diagnostics on open
  and on every change, whole or incremental, and hover.
- **`server.json`** validated against the MCP Registry's 2025-12-11 schema,
  embedded byte for byte, by a JSON Schema validator that refuses to load a
  schema using a keyword it does not implement.
- **MCP client configurations**: the `mcpServers` layout (Claude Desktop,
  Claude Code, Cursor) and VS Code's `servers` layout, with comments and
  trailing commas; a literal credential in `env` or `headers` is a warning.
- **MCP tool definitions**, against the Tool rules of MCP 2025-11-25.
- **passmcp policies**, with the rules passmcp 0.0.2 applies and its
  reasons; a CI job holds them to passmcp's own verdicts.
- **passmcp attestations**, verified offline by passmcp-reporting 0.0.2.
- **Hover on check ids** in policies and attestations, with the guidance
  the installed passmcp gives; without passmcp the hover says how to get it.
- **`passmcp-lsp check`**, the same analysis from a terminal or CI, as text
  or JSON, exiting 1 on any error.
- **A VS Code extension** in `editors/vscode`, built into a `.vsix` in CI
  and attached to each release, and a Neovim configuration.
- Release archives for Linux, macOS and Windows on amd64 and arm64 with
  signed checksums and SLSA provenance; `make install` with bash, zsh and
  fish completions.

[0.0.11]: https://github.com/sebastienrousseau/passmcp-lsp/compare/v0.0.10...v0.0.11
[0.0.10]: https://github.com/sebastienrousseau/passmcp-lsp/compare/v0.0.9...v0.0.10
[0.0.9]: https://github.com/sebastienrousseau/passmcp-lsp/compare/v0.0.8...v0.0.9
[0.0.8]: https://github.com/sebastienrousseau/passmcp-lsp/compare/v0.0.7...v0.0.8
[0.0.7]: https://github.com/sebastienrousseau/passmcp-lsp/compare/v0.0.5...v0.0.7
[0.0.5]: https://github.com/sebastienrousseau/passmcp-lsp/compare/v0.0.4...v0.0.5
[0.0.4]: https://github.com/sebastienrousseau/passmcp-lsp/compare/v0.0.3...v0.0.4
[0.0.3]: https://github.com/sebastienrousseau/passmcp-lsp/compare/v0.0.2...v0.0.3
[0.0.2]: https://github.com/sebastienrousseau/passmcp-lsp/commits/main
