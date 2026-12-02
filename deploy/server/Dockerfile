# The server: a static binary on a distroless base. Build from the
# repository root:
#
#   docker build -f deploy/server/Dockerfile -t stela .
#
# State lives in /srv/data (the database, images and recipes; back this
# up) and /srv/cache (the renderer's asset cache, which the proxy keeps;
# safe to delete). The same image runs the proxy command in Compose.

FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
# The version stela version prints, such as v0.1.0. The release
# workflow sets it. Without it the binary says dev.
ARG VERSION=
# The cgo SQLite driver, linked statically, with the flags .goreleaser.yaml
# builds release archives with. The base image below has no C library, so
# the build fails if the binary is not static.
RUN CGO_ENABLED=1 go build -trimpath -tags netgo,osusergo,sqlite_omit_load_extension \
    -ldflags "-s -w -linkmode external -extldflags -static -X github.com/die-net/stela/internal/version.release=${VERSION}" \
    -o /out/stela ./cmd/stela \
 && readelf -l /out/stela > /tmp/headers \
 && ! grep -q 'program interpreter' /tmp/headers
# Empty state directories, owned by the image's user, so new volumes are.
RUN mkdir -p /out/srv/data /out/srv/cache

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/stela /usr/local/bin/stela
COPY --from=build --chown=65532:65532 /out/srv /srv
WORKDIR /srv
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/stela"]
CMD ["serve"]
