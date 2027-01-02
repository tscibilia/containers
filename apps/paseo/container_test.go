package main

import (
	"testing"

	helpers "github.com/tscibilia/containers/tests"
)

func Test(t *testing.T) {
	image := helpers.GetTestImage("ghcr.io/tscibilia/paseo:rolling")

	helpers.RequireFileExists(t, image, "/usr/local/bin/paseo-start")
	helpers.RequireFileExists(t, image, "/usr/local/bin/paseo-mise-ensure")
	helpers.RequireFileExists(t, image, "/opt/paseo-plugins/mise-ensure/paseo-plugin.json")
	helpers.RequireFileExists(t, image, "/opt/paseo-plugins/mise-ensure/index.server.ts")
	helpers.RequireFileExists(t, image, "/opt/omp-plugins/omp-plugins.lock.json")
	helpers.RequireFileExists(t, image, "/opt/omp/RULES.md")
	helpers.RequireFileExists(t, image, "/opt/omp/hooks/pre/secret-guard.ts")
	helpers.RequireFileExists(t, image, "/opt/omp/hooks/pre/secret-guard.test.ts")
	helpers.RequireFileExists(t, image, "/opt/opencode/plugin/secret-guard.ts")
	helpers.RequireFileExists(t, image, "/opt/agents-skills/.lock.json")
	helpers.RequireFileExists(t, image, "/opt/agents-skills/tdd/SKILL.md")
	helpers.RequireFileExists(t, image, "/opt/agents-skills/grilling/SKILL.md")
	helpers.RequireFileExists(t, image, "/opt/agents-skills/unlazy/SKILL.md")
	helpers.RequireFileExists(t, image, "/opt/agents-skills/unlazy/scripts/gate-check.mjs")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/bin/jq", "-e", ".hash", "/opt/agents-skills/.lock.json")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/local/bin/bun", "test", "/opt/omp/hooks/pre/secret-guard.test.ts")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/local/bin/paseo", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/opt/bun/bin/omp", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/opt/bun/bin/opencode", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/opt/bun/bin/omp", "plugin", "list")
	helpers.RequireFileExists(t, image, "/opt/omp-plugins/node_modules/@pathguided/modulator/package.json")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/local/bin/mise", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/local/bin/node", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/local/bin/gh", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/local/bin/tea", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/bin/git", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/bin/rg", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/local/bin/akeyless", "--version")

	// The daemon must resolve node to the base image binary, never a mise shim.
	helpers.RequireCommandSucceeds(t, image, nil, "/bin/bash", "-ec", `test "$(command -v node)" = /usr/local/bin/node`)
	// Paseo's Forgejo/Gitea service shells out to `tea` from PATH.
	helpers.RequireCommandSucceeds(t, image, nil, "/bin/bash", "-ec", `test "$(command -v tea)" = /usr/local/bin/tea`)
	// No baked toolchain: repos provision their own tools through mise.
	helpers.RequireCommandSucceeds(t, image, nil, "/bin/bash", "-ec", "test ! -e /opt/mise")

	t.Run("start bootstraps config with PVC shims on PATH", func(t *testing.T) {
		helpers.RequireCommandSucceeds(t, image, nil, "/bin/bash", "-ec", `
set -euo pipefail
root=$(mktemp -d)
mkdir -p "$root/shim" "$root/etc/paseo"
printf '#!/bin/sh\nexit 1\n' > "$root/shim/jq"
printf '#!/bin/sh\nexit 1\n' > "$root/shim/node"
printf '{}' > "$root/etc/paseo/paseo.json"
printf '{}' > "$root/etc/paseo/opencode.json"
printf '{}\n' > "$root/etc/paseo/omp-config.yml"
printf '{}\n' > "$root/etc/paseo/omp-models.yml"
printf 'test\n' > "$root/etc/paseo/signing_key"
chmod +x "$root/shim/jq" "$root/shim/node"
export PATH="$root/shim:/usr/local/bin:/opt/bun/bin:/usr/bin:/bin"
export HOME="$root/home" PASEO_HOME="$root/paseo" PASEO_WORKTREES_DIR="$root/worktrees" PASEO_CONFIG_DIR="$root/etc/paseo"
export PASEO_PASSWORD=test LITELLM_API_KEY=test GH_TOKEN=test MEMINI_API_KEY=test
export PASEO_START_CHECK=1
/usr/local/bin/paseo-start
test -f "$PASEO_HOME/config.json"
# start.sh seeds /opt/omp-plugins into $HOME/.omp/plugins; modulator must ride along.
grep -q '@pathguided/modulator' "$HOME/.omp/plugins/omp-plugins.lock.json"
/usr/bin/jq -e '
  .pluginsEnabled == true
  and .plugins["mise-ensure"].source == "directory"
  and .plugins["mise-ensure"].path == "/opt/paseo-plugins/mise-ensure"
  and .plugins["mise-ensure"].enabled == true
  and (.plugins["mise-ensure"] | has("required") | not)
' "$PASEO_HOME/config.json" >/dev/null
# The base image moved @getpaseo/server's install prefix (npm-global <=0.21.1, monorepo COPY >=0.21.3).
# /etc/paseo-server-entry names a file inside the package in every layout, so anchor resolution to it.
entry="$(cat /etc/paseo-server-entry)"
schema_js="$(dirname "$(dirname "$(dirname "$entry")")")/dist/server/server/persisted-config.js"
test -f "$schema_js" || { echo "PersistedConfigSchema module not found at $schema_js (entry: $entry)" >&2; exit 1; }
validate_config() {
  /usr/local/bin/node --input-type=module -e '
import { readFileSync } from "node:fs";
const { PersistedConfigSchema } = await import(process.argv[1]);
const cfg = JSON.parse(readFileSync(process.argv[2], "utf8"));
const r = PersistedConfigSchema.safeParse(cfg);
if (!r.success) {
  console.error(r.error.issues.map(i => i.path.join(".") + ": " + i.message).join("\n"));
  process.exit(1);
}
' "$schema_js" "$1"
}
validate_config "$PASEO_HOME/config.json"
# Strictness probe uses a never-schema'd key: upstream made "required" optional in 0.20.4.
/usr/bin/jq '.plugins["mise-ensure"].bogusKey = true' "$PASEO_HOME/config.json" > "$root/invalid.json"
if validate_config "$root/invalid.json" >/dev/null 2>&1; then
  echo "schema accepted unknown plugin key" >&2
  exit 1
fi
`)
	})
}
