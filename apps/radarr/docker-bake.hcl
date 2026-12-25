// Populated in CI by docker/metadata-action (tags, labels, annotations).
// Left empty here so local builds work without it.
target "docker-metadata-action" {}

variable "APP" {
  default = "radarr"
}

variable "SOURCE" {
  default = "https://github.com/Radarr/Radarr"
}

variable "VENDOR" {
  default = "IDKHomeLab"
}

// The stable channel (BRANCH arg). CI tags it `latest` and with the bare version;
// every other channel gets `<branch>` and `<version>-<branch>`.
variable "PRIMARY_BRANCH" {
  default = "master"
}

# renovate: datasource=custom.servarr depName=radarr branch=master
variable "VERSION_MASTER" {
  default = "7.1.2.11103"
}

# renovate: datasource=custom.servarr depName=radarr branch=develop
variable "VERSION_DEVELOP" {
  default = "7.1.2.11103"
}

# renovate: datasource=custom.servarr depName=radarr branch=nightly
variable "VERSION_NIGHTLY" {
  default = "7.2.0.11120"
}

// Release targets built by CI, one per channel (the BRANCH arg is the channel name).
group "default" {
  targets = ["image-master", "image-develop", "image-nightly"]
}

// Single-platform builds loaded into the local Docker daemon.
group "local" {
  targets = ["image-local-master", "image-local-develop", "image-local-nightly"]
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

target "image-master" {
  inherits = ["image"]
  args = {
    BRANCH  = "master"
    VERSION = VERSION_MASTER
  }
  labels = {
    "org.opencontainers.image.version" = VERSION_MASTER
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

target "image-nightly" {
  inherits = ["image"]
  args = {
    BRANCH  = "nightly"
    VERSION = VERSION_NIGHTLY
  }
  labels = {
    "org.opencontainers.image.version" = VERSION_NIGHTLY
  }
}

target "image-local-master" {
  inherits  = ["image-master"]
  platforms = []
  output    = ["type=docker"]
  tags      = ["${APP}:master"]
}

target "image-local-develop" {
  inherits  = ["image-develop"]
  platforms = []
  output    = ["type=docker"]
  tags      = ["${APP}:develop"]
}

target "image-local-nightly" {
  inherits  = ["image-nightly"]
  platforms = []
  output    = ["type=docker"]
  tags      = ["${APP}:nightly"]
}
