#!/usr/bin/env bash
# Provision the workspace's mise toolchain, then run the wrapped command.
#
# Paseo selects this as a launch wrap for every agent open and terminal create:
#   paseo-mise-ensure -- <command> [args...]
# It runs in the launch cwd, installs the tools the repo's mise config pins, and
# then execs the harness. A missing install fails the launch instead of running
# with a partial or system-fallback toolchain.
set -euo pipefail

if [[ "${1:-}" == "--" ]]; then
  shift
fi
if [[ "$#" -eq 0 ]]; then
  echo "[mise-ensure] missing command" >&2
  exit 64
fi

find_mise_config() {
  local dir="$1" candidate
  while :; do
    for candidate in \
      "${dir}/.mise.toml" \
      "${dir}/mise.toml" \
      "${dir}/mise.local.toml" \
      "${dir}/.mise/config.toml" \
      "${dir}/.config/mise/config.toml"; do
      if [[ -f "${candidate}" ]]; then
        printf '%s\n' "${candidate}"
        return 0
      fi
    done
    [[ "${dir}" == "/" ]] && return 1
    dir="$(/usr/bin/dirname "${dir}")"
  done
}

config="$(find_mise_config "${PWD}")" || config=""

if [[ -n "${config}" ]]; then
  state_dir="${MISE_STATE_DIR:-${HOME}/.local/state/mise}"
  /usr/bin/mkdir -p "${state_dir}"
  lock="${state_dir}/paseo-mise-ensure.$(printf '%s' "${config}" | /usr/bin/sha256sum | /usr/bin/cut -d' ' -f1).lock"
  # Serialize installs per config so concurrent agents do not race the same tree.
  exec 9>"${lock}"
  /usr/bin/flock 9

  echo "[mise-ensure] trusting ${config}" >&2
  if ! /usr/local/bin/mise trust --yes "${config}" >&2; then
    echo "[mise-ensure] mise trust failed for ${config}" >&2
    exit 1
  fi

  echo "[mise-ensure] installing tools for ${config}" >&2
  if ! /usr/local/bin/mise install >&2; then
    echo "[mise-ensure] mise install failed for ${config}" >&2
    exit 1
  fi

  /usr/bin/flock -u 9
fi

exec "$@"
