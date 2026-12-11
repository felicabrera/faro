# FARO transparency log image.
#
# Multi-stage, ending at distroless/static as a non-root user: the runtime layer
# has no shell, no package manager and no libc.
#
# The image ships only the log service. The audit explorer in web/ is a static
# Next.js app and is deployed separately, behind a CDN; keeping them apart means
# a compromise of the public website cannot reach the log's signing key.

# Pinned to the toolchain in go.mod, the one CI tests with, and by digest, for
# the same reason third-party actions are pinned by commit SHA: a tag can be
# repointed. Dependabot proposes digest and patch updates; a Go minor upgrade is
# a decision made together with go.mod.
FROM golang:1.26.12-bookworm@sha256:3b99e9aac875be108f84977411858dff8155b1ee26f154a4c025139f7b3353ff AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

# The build has no .git (the deploy copies the source without it and
# .dockerignore excludes it), so the toolchain cannot stamp the commit. The
# deploy passes github.sha instead and it is linked into internal/version, which
# discards anything that is not a full commit hash. Declared after the module
# download so a new commit does not invalidate the dependency cache.
ARG VCS_REVISION=""

COPY . .
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags "-X github.com/felicabrera/faro/internal/version.revision=${VCS_REVISION}" \
      -o /out/faro-log ./cmd/faro-log

# The final stage has no shell to create FARO_STORAGE_DIR at startup, and a
# named Docker volume mounts as root-owned by default, which the nonroot user
# cannot write to. Pre-create it here, owned by distroless's nonroot
# uid/gid (65532), so a fresh volume is writable on first run.
RUN mkdir -p /out/data && chown 65532:65532 /out/data

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/faro-log /usr/local/bin/faro-log
COPY --from=build --chown=65532:65532 /out/data /data
EXPOSE 2025
ENTRYPOINT ["/usr/local/bin/faro-log"]
