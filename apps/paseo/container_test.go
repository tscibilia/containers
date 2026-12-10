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
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/local/bin/mise", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/local/bin/node", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/local/bin/gh", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/bin/git", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/bin/rg", "--version")
	helpers.RequireCommandSucceeds(t, image, nil, "/usr/local/bin/akeyless", "--version")

	// The daemon must resolve node to the base image binary, never a mise shim.
	helpers.RequireCommandSucceeds(t, image, nil, "/bin/bash", "-ec", `test "$(command -v node)" = /usr/local/bin/node`)
	// No baked toolchain: repos provision their own tools through mise.
	helpers.RequireCommandSucceeds(t, image, nil, "/bin/bash", "-ec", "test ! -e /opt/mise")
}
