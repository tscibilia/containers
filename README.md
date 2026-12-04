# containers

Standalone image build repo for `tscibilia`. The automation is the same shape as
[`home-operations/containers`](https://github.com/home-operations/containers):
`apps/<name>/` holds a `Dockerfile`, `docker-bake.hcl`, and a
`container_test.go`; the `app-builder` workflow builds each changed app on
`linux/amd64`, runs its test, and publishes `ghcr.io/tscibilia/<name>`.

## Apps

| App              | Image                              | Source                                                              |
| ---------------- | ---------------------------------- | ------------------------------------------------------------------- |
| `paseo`          | `ghcr.io/tscibilia/paseo`          | [`getpaseo/paseo`](https://github.com/getpaseo/paseo)               |
| `timescaledb-18` | `ghcr.io/tscibilia/timescaledb-18` | [`timescale/timescaledb`](https://github.com/timescale/timescaledb) |

`paseo` is a child of the upstream daemon image. It adds OMP, OpenCode, Bun,
Node, Python/uv, Go, mise, akeyless, ansible-core, the home-ops toolset, and
third-party agent skills (`mattpocock/skills`, `unlazy`) so the in-cluster
daemon can run agents and validate repositories.

`timescaledb-18` is a CNPG image-volume extension image: a `scratch` image with
the full TSL TimescaleDB libraries and extension files for PostgreSQL 18 on
trixie, built from the official `timescaledb-2-postgresql-18` packages. Its
build base is CNPG's floating `18-minimal-trixie` tag, which CNPG rebuilds
weekly; Renovate tracks only the TimescaleDB release.

## Build locally

```bash
mise install
mise run local-build paseo
```

`mise run local-build` requires Docker with Buildx. The release workflow runs
the same bake and test on push to `main`.

## Renovate

`.github/workflows/renovate.yaml` runs every 12 hours as the Kube Skywalker
GitHub App. It reads `.renovaterc.json5` and opens PRs.

Dependencies covered:

- `docker-bake.hcl`: upstream paseo image, Bun, OpenCode, OMP, pi-memini, mise,
  and the timescaledb release
- `Dockerfile`: akeyless CLI, `mattpocock/skills`, `unlazy`
- `apps/paseo/mise.toml` and `.mise/config.toml`: all mise tools
- `go.mod` and GitHub Actions

App updates auto-merge after CI passes. The release workflow rebuilds the
changed app.
