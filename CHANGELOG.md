# Changelog

All notable changes to FARO are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
While the version is 0.x, a new feature bumps the minor number and a fix bumps the
patch number.

Each release is the content promoted from `development` to `main`. The version in
`internal/version/VERSION` must match the newest release below and the `version`
of `web/package.json` and `web/package-lock.json`; the test suite checks it.

## [Unreleased]

### Changed

- Documentation and issue templates revised
  ([#79](https://github.com/felicabrera/faro/pull/79)).
- CodeQL runs from its own `codeql.yml` workflow instead of default setup, which
  never analyzed Dependabot pull requests, and Dependabot groups
  `github/codeql-action` so its parts are updated together
  ([#86](https://github.com/felicabrera/faro/pull/86)).
- The explorer's dependencies are installed with `npm ci --ignore-scripts` in
  `web/Dockerfile` and in the Next.js CI workflow, so that no package runs a
  script while it installs
  ([#88](https://github.com/felicabrera/faro/pull/88)).

### Fixed

- `Release` workflow: when a delete is retried after its answer was lost, the
  HTTP 404 of the retry counts as deleted, instead of reporting a Release that
  may still be public
  ([#80](https://github.com/felicabrera/faro/pull/80)).

## [0.2.0] - 2026-12-21

### Added

- Semantic versioning: the release version in `internal/version/VERSION`,
  embedded at build time, and this changelog ([#69](https://github.com/felicabrera/faro/pull/69)).
- `Release` workflow: when a version reaches `main`, it tags the commit and publishes
  a GitHub Release with that version's section of this changelog; the first push to
  `main` also back-fills v0.1.0
  ([#69](https://github.com/felicabrera/faro/pull/69)).

### Changed

- `/health` returns the release in `version` and the short commit in `commit`;
  the commit used to be in `version` ([#69](https://github.com/felicabrera/faro/pull/69)).
- zizmor also uploads its code scanning results from pull requests, tied to the
  pull request's head commit
  ([#72](https://github.com/felicabrera/faro/pull/72),
  [#73](https://github.com/felicabrera/faro/pull/73)).
- Explorer packages (Next.js 16.5.1 and `eslint-config-next`) and CI actions
  updated by Dependabot
  ([#70](https://github.com/felicabrera/faro/pull/70),
  [#71](https://github.com/felicabrera/faro/pull/71)).

## [0.1.0] - 2026-12-14

First versioned release: what `main` runs in production on 2026-12-14.

### Added

- `faro-log` service: a Tessera append-only log over the POSIX driver with
  `POST /add`, the C2SP tlog-tiles read API and signed checkpoints; the
  `faro-verify` CLI with `version` and `keygen`; and the web explorer shell
  ([#9](https://github.com/felicabrera/faro/pull/9)).
- Deploy pipeline: `development` deploys to faro-test and `main` to production,
  with the log service under `/api/` and the explorer at the root
  ([#25](https://github.com/felicabrera/faro/pull/25),
  [#39](https://github.com/felicabrera/faro/pull/39)).
- CI: tests with the race detector, golangci-lint, gosec, govulncheck, the
  explorer's lint, typecheck and build, zizmor, dependency review and CodeQL
  ([#1](https://github.com/felicabrera/faro/pull/1),
  [#7](https://github.com/felicabrera/faro/pull/7),
  [#8](https://github.com/felicabrera/faro/pull/8),
  [#24](https://github.com/felicabrera/faro/pull/24)).
- Security policy, code owners and Dependabot
  ([#1](https://github.com/felicabrera/faro/pull/1),
  [#5](https://github.com/felicabrera/faro/pull/5)).
- Source-available, audit-only, non-commercial license (see `LICENSE`), which
  replaced the AGPL-3.0 license added in
  [#6](https://github.com/felicabrera/faro/pull/6).

### Changed

- The health endpoint is `GET /health` (was `/healthz`), served in production at
  `/api/health` ([#25](https://github.com/felicabrera/faro/pull/25)).
- The deploy fills the nginx vhost from secrets, so the internal topology is no
  longer in the public repository
  ([#65](https://github.com/felicabrera/faro/pull/65)).
- Go modules, explorer packages and CI actions updated by Dependabot
  ([#2](https://github.com/felicabrera/faro/pull/2),
  [#3](https://github.com/felicabrera/faro/pull/3),
  [#10](https://github.com/felicabrera/faro/pull/10),
  [#13](https://github.com/felicabrera/faro/pull/13),
  [#14](https://github.com/felicabrera/faro/pull/14),
  [#15](https://github.com/felicabrera/faro/pull/15),
  [#16](https://github.com/felicabrera/faro/pull/16),
  [#19](https://github.com/felicabrera/faro/pull/19),
  [#20](https://github.com/felicabrera/faro/pull/20),
  [#21](https://github.com/felicabrera/faro/pull/21),
  [#22](https://github.com/felicabrera/faro/pull/22),
  [#27](https://github.com/felicabrera/faro/pull/27),
  [#28](https://github.com/felicabrera/faro/pull/28),
  [#29](https://github.com/felicabrera/faro/pull/29),
  [#30](https://github.com/felicabrera/faro/pull/30),
  [#31](https://github.com/felicabrera/faro/pull/31),
  [#32](https://github.com/felicabrera/faro/pull/32),
  [#33](https://github.com/felicabrera/faro/pull/33),
  [#34](https://github.com/felicabrera/faro/pull/34),
  [#35](https://github.com/felicabrera/faro/pull/35),
  [#36](https://github.com/felicabrera/faro/pull/36),
  [#37](https://github.com/felicabrera/faro/pull/37),
  [#38](https://github.com/felicabrera/faro/pull/38),
  [#51](https://github.com/felicabrera/faro/pull/51),
  [#52](https://github.com/felicabrera/faro/pull/52),
  [#53](https://github.com/felicabrera/faro/pull/53),
  [#54](https://github.com/felicabrera/faro/pull/54),
  [#55](https://github.com/felicabrera/faro/pull/55),
  [#56](https://github.com/felicabrera/faro/pull/56),
  [#57](https://github.com/felicabrera/faro/pull/57),
  [#58](https://github.com/felicabrera/faro/pull/58),
  [#59](https://github.com/felicabrera/faro/pull/59),
  [#60](https://github.com/felicabrera/faro/pull/60),
  [#61](https://github.com/felicabrera/faro/pull/61),
  [#62](https://github.com/felicabrera/faro/pull/62),
  [#67](https://github.com/felicabrera/faro/pull/67)).

### Fixed

- CI workflows run on the `development` branch
  ([#24](https://github.com/felicabrera/faro/pull/24)).
- The log storage volume is writable by the non-root container user
  ([#25](https://github.com/felicabrera/faro/pull/25)).
- The Next.js pipeline lives in this repository, with the explorer
  ([#8](https://github.com/felicabrera/faro/pull/8)).

### Security

- The edge only lets `GET` through on `/api/`, so `POST /add` is not reachable
  from the internet ([#45](https://github.com/felicabrera/faro/pull/45)).
- Next.js 16.4.3 and Go 1.26.10 for GHSA-2464-fhr4-w9xw, GHSA-p3m5-59mp-jv5r,
  GHSA-673q-mjm6-r5xr and GO-2026-6809
  ([#46](https://github.com/felicabrera/faro/pull/46)).
- `/health` publishes the build commit instead of the Go toolchain version, and
  the container image is pinned to the Go version in `go.mod`
  ([#64](https://github.com/felicabrera/faro/pull/64)).
- Go 1.26.12 for GO-2026-7052
  ([#66](https://github.com/felicabrera/faro/pull/66)).

[Unreleased]: https://github.com/felicabrera/faro/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/felicabrera/faro/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/felicabrera/faro/releases/tag/v0.1.0
