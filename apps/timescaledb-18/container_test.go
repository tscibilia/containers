package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	helpers "github.com/tscibilia/containers/tests"
)

func Test(t *testing.T) {
	image := helpers.GetTestImage("ghcr.io/tscibilia/timescaledb-18:rolling")

	helpers.RequireFileExists(t, image, "/share/extension/timescaledb.control")
	helpers.RequireFileExists(t, image, "/lib/timescaledb.so")
	helpers.RequireFileExists(t, image, "/licenses/timescaledb-2-postgresql-18/copyright")
	helpers.RequireFileExists(t, image, "/licenses/timescaledb-2-loader-postgresql-18/copyright")

	libs := helpers.ListFiles(t, image, "/lib")
	require.True(t, hasPrefix(libs, "/lib/timescaledb-"), "image should ship the TimescaleDB library")
	require.True(t, hasPrefix(libs, "/lib/timescaledb-tsl-"), "image should ship the TSL library")

	files := helpers.ListFiles(t, image, "/share/extension")
	require.True(t, hasPrefix(files, "/share/extension/timescaledb--"), "image should ship extension SQL")
}

func hasPrefix(values []string, prefix string) bool {
	for _, v := range values {
		if strings.HasPrefix(v, prefix) {
			return true
		}
	}
	return false
}
