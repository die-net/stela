# The renderer: trmnlp, which renders TRMNL recipes with Firefox, plus the
# `stela render` shim that the server sends build jobs to. Build from the
# repository root:
#
#   docker build -f deploy/renderer/Dockerfile -t stela-render .
#
# Run it without an init process (no docker run --init, and no init: true in
# Compose). The shim is process 1 and reaps what Firefox leaves behind. An
# init would run as the render user, where no sweep could kill it, so the
# shim refuses to start beside one. Run it with a read-only root file system
# and a tmpfs on /tmp (docker run --read-only --tmpfs /tmp:mode=1777,size=1g,
# or read_only and tmpfs in Compose). The shim refuses to start where its
# user can write anywhere it does not clean after each build, and the image
# leaves /usr/local/bundle and other directories writable.

FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
# The version stela render logs at startup, such as v0.1.0. The release
# workflow sets it. Without it the binary says dev.
ARG VERSION=
# The cgo SQLite driver, linked statically, with the flags .goreleaser.yaml
# builds release archives with, so the binary needs nothing from the base
# image. The build fails if it is not static.
RUN CGO_ENABLED=1 go build -trimpath -tags netgo,osusergo,sqlite_omit_load_extension \
    -ldflags "-s -w -linkmode external -extldflags -static -X github.com/die-net/stela/internal/version.release=${VERSION}" \
    -o /out/stela ./cmd/stela \
 && readelf -l /out/stela > /tmp/headers \
 && ! grep -q 'program interpreter' /tmp/headers

# Pinned: trmnlp's command line and project layout are its only interface.
FROM trmnl/trmnlp:v0.34.1
COPY --from=build /out/stela /usr/local/bin/stela
# Builds run as an unprivileged user, in per-build directories under /tmp.
RUN useradd --system --create-home --uid 10001 render
USER render
WORKDIR /home/render
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/stela", "render"]
