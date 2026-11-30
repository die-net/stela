# Development

This guide covers building and testing trmnl-byos-go. Read [architecture](architecture.md) before changing how something works, and `CLAUDE.md` at the repository root for the project's rules.

## Building

Go 1.26 or newer. There are two binaries:

```bash
go build -o trmnl-byos ./cmd/trmnl-byos
go build -o trmnl-render ./cmd/trmnl-render
```

The server builds with either SQLite driver:

- With CGO on, the default, it uses `github.com/mattn/go-sqlite3`, which needs a C toolchain.
- With `CGO_ENABLED=0` it uses `modernc.org/sqlite`, which needs none and makes a static binary. Releases and the Docker images build this way.

Code must work with both. To run what you built, see [setup](setup.md).

A release build sets the version that `trmnl-byos version` prints and both binaries log at startup, with `-ldflags "-X github.com/die-net/trmnl-byos-go/internal/version.release=v0.1.0"`. Without it, a binary reports the Go module version of its commit, or `dev` when Go recorded none, as with `go run`. The Dockerfiles take it as the `VERSION` build argument. `internal/version`'s test fails if the flag stops setting the version, or if `.goreleaser.yaml` or a Dockerfile stops passing it.

## Testing

```bash
go test ./...
CGO_ENABLED=0 go test ./...
```

CI runs both, on the oldest supported Go (1.26) and the newest (1.27), and runs `go test -race ./...` with CGO on. It also runs `govulncheck`.

The web UI's tests run its script in Node.js, so `node` must be on the path. Without it they fail rather than skip, so the script never goes unchecked.

Some of the renderer's tests run only on Linux, since the shim lists processes and mounts from `/proc`, and sandboxed builds exist only there.

On Linux, `go test ./...` runs sandboxed builds with a fake trmnlp (`internal/render/sandbox_linux_test.go`). They cover a build, each failure (trmnlp fails, the fetch fails, a malformed project, a timeout, over memory), a canceled build, a sandbox that cannot start, two builds at once, the proxy listener, and the sandbox library's check. They skip, saying why, where no sandbox can start: there is no bubblewrap, or the host is Ubuntu 24.04 or later and the test binary has no AppArmor profile with a `userns` rule. Run `trmnl-byos doctor` to get a profile and the commands to load it, and adapt its path to the test binary. So `go test ./...` skips them in CI. CI's `sandbox` job runs them instead, with `CGO_ENABLED` 0 and 1. It builds `internal/render` and `cmd/trmnl-byos`'s test binaries at fixed paths, loads for each the AppArmor profile the sandbox library's probe prints for that binary's path, the one `trmnl-byos doctor` shows (`TestWriteProbeProfile` writes them), and runs them with `TRMNL_TEST_REQUIRE_SANDBOX=1`, which makes a test that cannot start a sandbox fail rather than skip. Set it yourself to be sure a run did not skip them.

### Tests against a real renderer

Tests with the `trmnlp` build tag build small recipes with the real trmnlp (the file is `internal/render/trmnlp_test.go`). They need the internet. Without `TRMNL_RENDER_URL`, they run real builds in a sandbox on this host, so trmnlp and its tools must be on the `PATH` (see [setup](setup.md#builds-in-a-sandbox-on-the-host)). A host that cannot run them fails them, since they run only when asked for:

```bash
go test -tags trmnlp ./internal/render/
```

With `TRMNL_RENDER_URL`, they build in that renderer. Start one (see [Running the renderer](#running-the-renderer)), then:

```bash
TRMNL_RENDER_URL=http://localhost:8081 go test -tags trmnlp ./internal/render/
```

The shim refuses a build while another runs, so these tests do not run in parallel. `TestRendererWebGL` checks that a page that draws with WebGL is not blank. `TestRendererRefusesOwnBuilds` runs only against the shim.

## Lint

```bash
golangci-lint run
```

The linters are set in `.golangci.yml`. Lint is clean before work is done.

## Generated code

SQL is in `internal/db/schema.sql` and `internal/db/queries/`. The `*.sql.go` files are generated from them by sqlc 1.30.0. Change the SQL, never the generated files, then regenerate:

```bash
go generate ./internal/db/
```

`internal/profile/registry/` is a copy of TRMNL's model and palette registry, from `trmnl.com/api/models` and `trmnl.com/api/palettes`. Refresh it with:

```bash
go generate ./internal/profile/
```

It fetches with `curl`.

## Running the renderer

`serve` with no `-render-url` builds recipes in a sandbox on the host. That needs bubblewrap and the tools on `serve`'s `PATH` (see [setup](setup.md#builds-in-a-sandbox-on-the-host)), and `trmnl-byos doctor` checks them. The rest of this section is about the renderer run apart with `-render-url`.

The renderer runs only on Linux. To run it on its own, build its image from the repository root and run it without an init process, since the shim is process 1 and reaps its own children:

```bash
docker build -f deploy/renderer/Dockerfile -t trmnl-byos-render .
docker run --rm --read-only --tmpfs /tmp:mode=1777,size=1g -p 8081:8081 trmnl-byos-render
```

The shim refuses to start if its user can write anywhere but its scratch directories. The image leaves directories writable that a build could plant files in for later builds to run, so the root file system must be read-only. This command leaves the renderer on Docker's default network, with a direct path to the internet and the LAN. That is fine for development, and not for real use (see [setup](setup.md#what-every-deployment-must-give-it)).

To build recipes through it, give the renderer a proxy and point a server at it:

```bash
trmnl-byos serve -data data -render-url http://localhost:8081 -proxy-listen :3128
```

The renderer needs `HTTP_PROXY` and `HTTPS_PROXY` set to that proxy. On `docker run`, add `-e HTTP_PROXY=http://HOST:3128 -e HTTPS_PROXY=http://HOST:3128`, where `HOST` is an address of your machine the container can reach. Or run `trmnl-byos proxy` on its own.

The full Compose setup, with the renderer isolated, built from your checkout, is `docker compose -f deploy/compose.yaml -f deploy/compose.build.yaml up -d --build` (see [setup](setup.md#docker-compose)). Without `deploy/compose.build.yaml`, Compose runs a release's published images, not your change.

### What the shim needs outside a container

Outside a container, the shim needs trmnlp and its dependencies, and `Xvfb` on its `PATH` (see [What it needs](setup.md#what-it-needs)). It also needs a user account that runs nothing else. After each build it kills every other process of its user, and removes every file its user owns in `/tmp`, `/var/tmp`, `/dev/shm`, `/dev/mqueue` and the account's home.

It refuses to start:

- as root;
- while any other process of its user runs;
- if its user can write anywhere else;
- if another user owns anything in those scratch directories.

So it needs its own `/tmp`, `/var/tmp`, `/dev/shm` and `/dev/mqueue`. [Setup](setup.md#renderer-under-its-own-user-account) lists the systemd settings that give that.

## Releases

A release comes from a `v*` tag on main. `.github/workflows/release.yml` runs on the tag push and nothing else. It runs `go test ./...` with CGO on and off, then:

- goreleaser (`.goreleaser.yaml`) builds `trmnl-byos` and `trmnl-render` for linux/amd64 and linux/arm64, with CGO off, into one `tar.gz` archive per platform with `checksums.txt`, and makes a draft GitHub release with notes from the merged pull requests.
- Each image, `ghcr.io/die-net/trmnl-byos` and `ghcr.io/die-net/trmnl-byos-render`, is built from its Dockerfile on an amd64 and an arm64 runner, and the two are pushed under the tag, such as `v0.1.0`. No `latest` tag is pushed, since the images can be pulled before the draft is reviewed.
- Each archive and each image gets a build provenance attestation (see [setup](setup.md#getting-the-server) for checking one).

To cut a release, such as v0.2.0:

1. In a pull request, set the version each image in `deploy/compose.yaml` defaults to, `${TRMNL_BYOS_VERSION:-v0.2.0}`, and merge it. The workflow fails before it publishes anything if `deploy/compose.yaml` names another version.
2. Tag the merged commit on main, and push the tag:

   ```bash
   git tag -a v0.2.0 -m v0.2.0
   git push origin v0.2.0
   ```

3. Wait for the workflow to pass. Then review the draft on the Releases page: its notes, both archives and `checksums.txt`. Publish it.
4. For the first release only: ghcr.io makes new packages private. Make `trmnl-byos` and `trmnl-byos-render` public in each package's settings, so Compose can pull them without signing in.

A tag with a suffix, such as `v0.2.0-rc.1`, makes a prerelease. A run that failed for a reason outside the code, such as a registry outage, can be re-run from the Actions page. A re-run replaces the draft and moves the image tags. For a failure in the code, fix it on main, delete the tag and the draft, and tag the fix.

To try the build without publishing anything, run goreleaser 2 locally. It writes the archives to `dist/`:

```bash
goreleaser check
goreleaser release --snapshot --clean
```

## Debugging devices

`serve -debug` logs each device request's headers, without its token. A request captured from a real device can become a test fixture, with the test's own MAC and token in place of the device's.
