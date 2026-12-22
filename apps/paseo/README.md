## Purpose

One Paseo daemon image for the cluster: a personal agent orchestrator. It runs
the Paseo daemon and hosts both OMP and OpenCode as the in-pod harnesses; both
must keep working. From that one daemon, agents operate across many
repositories, and each repository declares its own toolchain in its
`.mise.toml` (home-ops needs cluster-comms tools; other repos need different
things, e.g. Docker for local image tests).

## Goals

The image should not try to bake the union of every repo's toolchain. Instead
it should:

- provide the Paseo runtime and the harness/config/skills/secret-guard layer,
- provide a small, stable base of universally-needed tools,
- provide a mechanism that guarantees each workspace/worktree has its repo's
  `mise.toml` dependencies installed and available when an agent or terminal
  runs, regardless of how the workspace was created (new worktree, local,
  existing) or whether the pod restarted (state lives on the PVC).

> image = harness + thin base + on-demand per-repo provisioning

## Layers

Keep these three layers separate. Mixing them is what produced the 1.8 GB
baked toolset and the boot crash.

- **Image (this repo):** Paseo runtime, OMP + OpenCode, harness configs, the
  harness-level secret guard, the start wrapper, `mise`, a minimal baseline,
  and the provisioning mechanism.
- **Deployment (GitOps, not the toolchain image):** daemon config
  (`paseo.json` / `config.json`), Paseo server/client plugins, secrets, PVC.
- **Repository:** the repo's `.mise.toml` (and optional
  `.paseo/plugins/paseo-agent-env/config.json`) is the source of truth for that
  repo's tools.

## Baseline (baked)

Only universally-needed tools: `mise`, `git`, `curl`, `jq`, `rg`, `gh`, `tea`,
`bun`, and `node` for the daemon. `tea` backs Paseo's Forgejo/Gitea service.
Everything else (kubectl, flux, talosctl, sops, helm, go, python, ...) comes
from the repo's `.mise.toml`.

The daemon's `node` is pinned to `/usr/local/bin/node`. A workspace-installed
`node` shim on the shared PVC must never be able to shadow it and break boot.

## Provisioning guarantee

The guarantee is the product requirement. On every agent and terminal launch in
any workspace kind it must:

1. Install the repo's pinned mise tools before the harness starts (no race with
   `worktree.setup`, which Paseo runs alongside the first agent).
2. Put them on `PATH` (mise shims or injected env).
3. Be idempotent and fast when tools are already installed, and serialized so
   concurrent agents do not install the same tools at once.
4. Fail loudly and be observable when an install fails.

`paseo-agent-env` (a Paseo plugin) covers (2) via `mise env --json`, plus
worktree prep and reload-on-change, but it does not install tools and its
commands share a 25 s budget. It is a complement to an install step, not a
replacement.

### Mechanism

- `apps/paseo/plugins/mise-ensure` is a server-only Paseo plugin that returns
  the wrap from both `agent.open.before` and `terminal.create.before`.
- `apps/paseo/paseo-mise-ensure.sh` is the wrap executable. It finds the
  governing mise config, takes a per-config `flock`, runs
  `mise trust --yes <config>` and `mise install`, then `exec`s the harness. A
  failed trust or install fails the launch.
- `start.sh` registers the plugin in `config.json` with `enabled: true` and
  exits if the plugin is missing from the image. Paseo 0.20.3 has no
  required-plugin key, so a plugin that fails to load cannot fail the daemon.
- `paseo.json` keeps `worktree.setup = [mise trust --yes, mise install]` as a
  warmup for new worktrees; it is no longer the guarantee.
- The base image's `/usr/local/bin/node` stays first on `PATH`, and `start.sh`
  refuses to start if `node` resolves anywhere else, so a workspace node shim
  cannot break the daemon.

## Secret guardrails (non-negotiable)

- Harness-level guard: the OMP pre-tool hook and the OpenCode plugin. Both are
  installed into the shared `HOME` on every start, so they apply to every
  agent, workspace, and worktree. Shipped in the image for a deterministic,
  tested guarantee.
- `secure-input` is a Paseo plugin for safely handing secrets to agents. It is
  not the same as the harness guard and does not prevent exposure. Deployment
  level, not image.

## Trust and safety

- Trust explicitly: one `mise trust --yes` in the provisioning step. Trusting a
  repo's main checkout also covers its worktrees.
- Disable implicit behaviour: `not_found_auto_install = false` and
  `not_found_system_fallback = false`, so a missing tool fails loudly instead
  of auto-installing or silently running a system binary (the failure mode
  that crash-looped the daemon).
- Bootstrap from the image: `start.sh` runs with
  `PATH=/usr/local/bin:/usr/bin:/bin` and restores the shim `PATH` before
  exec, so a PVC shim cannot shadow the `jq` it needs before any repo config
  exists.

## Paseo plugins (deployment, not image)

Paseo plugins are versioned against Paseo and live on the daemon, so they belong
in the deployment/PVC, not the toolchain image. Pin them and guarantee their
presence at start.

- `mise-ensure` - shipped in the image and auto-registered by `start.sh`; do
  not list it in the deployment's `plugins.json`.
- `paseo-agent-env` - project env injection, optional (see above).
- `better-paseo` - client UI plugin.
- `secure-input` - safe secret entry.

## Out of scope for now

- Docker for local image testing (needs its own design: CLI plus a daemon
  strategy, separate from the hardened orchestrator pod).
- OpenClaw as a client (not used).

## Open decisions

- Whether to adopt `paseo-agent-env` for repos that need `[env]` injection
  (the install guarantee already works without it).
- Deployment plugin pinning/distribution: `plugins.json` entries pinned to an
  exact git ref or npm version, with a Renovate manager that can bump them.
- CI contract tests: extent to which the image test proves provisioning (see
  `container_test.go` / the app-builder workflow).
