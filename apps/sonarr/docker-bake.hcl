// Populated in CI by docker/metadata-action (tags, labels, annotations).
// Left empty here so local builds work without it.
target "docker-metadata-action" {}

variable "APP" {
  default = "sonarr"
}

variable "SOURCE" {
  default = "https://github.com/Sonarr/Sonarr"
}

variable "VENDOR" {
  default = "IDKHomeLab"
}

// The stable channel (BRANCH arg). CI tags it `latest` and with the bare version;
// every other channel gets `<branch>` and `<version>-<branch>`.
variable "PRIMARY_BRANCH" {
  default = "main"
}

# renovate: datasource=custom.sonarr depName=sonarr branch=main
variable "VERSION_MAIN" {
  default = "4.0.20.3014"
}

# renovate: datasource=custom.sonarr depName=sonarr branch=develop
variable "VERSION_DEVELOP" {
  default = "5.0.0.3190"
}

// Release targets built by CI, one per channel (the BRANCH arg is the channel name).
group "default" {
  targets = ["image-main", "image-develop"]
}

// Single-platform builds loaded into the local Docker daemon.
group "local" {
  targets = ["image-local-main", "image-local-develop"]
}

// Shared settings, not built directly.
target "image" {
  inherits   = ["docker-metadata-action"]
  context    = "."
  dockerfile = "Dockerfile"
  platforms  = ["linux/amd64", "linux/arm64"]
  args = {
    VENDOR = VENDOR
  }
  labels = {
    "org.opencontainers.image.title"  = APP
    "org.opencontainers.image.source" = SOURCE
    "org.opencontainers.image.vendor" = VENDOR
  }
}

target "image-main" {
  inherits = ["image"]
  args = {
    BRANCH  = "main"
    VERSION = VERSION_MAIN
  }
  labels = {
    "org.opencontainers.image.version" = VERSION_MAIN
  }
}

target "image-develop" {
  inherits = ["image"]
  args = {
    BRANCH  = "develop"
    VERSION = VERSION_DEVELOP
  }
  labels = {
    "org.opencontainers.image.version" = VERSION_DEVELOP
  }
}

target "image-local-main" {
  inherits  = ["image-main"]
  platforms = []
  output    = ["type=docker"]
  tags      = ["${APP}:main"]
}

target "image-local-develop" {
  inherits  = ["image-develop"]
  platforms = []
  output    = ["type=docker"]
  tags      = ["${APP}:develop"]
}
