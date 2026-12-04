target "docker-metadata-action" {}

variable "APP" {
  default = "timescaledb-18"
}

variable "VERSION" {
  // renovate: datasource=github-releases depName=timescale/timescaledb
  default = "2.32.2"
}

variable "PG_MAJOR" {
  default = "18"
}

variable "BASE" {
  default = "ghcr.io/cloudnative-pg/postgresql:18-minimal-trixie"
}

variable "SOURCE" {
  default = "https://github.com/timescale/timescaledb"
}

group "default" {
  targets = ["image-local"]
}

target "image" {
  inherits = ["docker-metadata-action"]
  args = {
    BASE        = "${BASE}"
    PG_MAJOR    = "${PG_MAJOR}"
    EXT_VERSION = "${VERSION}"
  }
  labels = {
    "org.opencontainers.image.source" = "${SOURCE}"
  }
}

target "image-local" {
  inherits = ["image"]
  output   = ["type=docker"]
  tags     = ["${APP}:${VERSION}"]
}

target "image-all" {
  inherits = ["image"]
  platforms = [
    "linux/amd64"
  ]
}
