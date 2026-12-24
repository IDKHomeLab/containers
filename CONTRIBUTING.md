# Contributing

How to add or update an app, build and test images locally, and find your way around the repository. For running the images, see the [README](README.md).

## Before you add an app

We encourage using official upstream container images whenever possible. Packaging an app here makes sense if the upstream application is actively maintained, and at least one of the following applies:

- no official image exists
- the official image does not support multi-arch builds
- the official image does not tag releases
- neither the official image nor other existing images offer multiple channels (for example stable, develop and nightly)

## Adding or updating an app

1. Create `apps/<app>/` with a `Dockerfile`, `docker-bake.hcl` and `container_test.go`. Use `apps/radarr` as a template. The bake file must define:
   - `SOURCE` and `PRIMARY_BRANCH` variables
   - one `VERSION_<BRANCH>` variable per channel
   - a `default` group with one target per channel, each setting the `BRANCH` and `VERSION` build args
2. Open a pull request, [named like this](#naming-a-pull-request). CI builds and tests only the apps and channels that changed. The images stay on the CI runner; nothing is pushed or released. Every pull request also checks the Go code (`gofmt`, `go vet`), Dockerfiles ([hadolint](https://github.com/hadolint/hadolint)), shell scripts ([shellcheck](https://www.shellcheck.net/)) and workflows ([zizmor](https://docs.zizmor.sh/)).
3. Merging to `main` builds and publishes the changed channels and attests the images. A GitHub release is created the first time an app is published.

Version variables carry `# renovate:` comments so upstream version bumps can be automated. A bump to a single channel only rebuilds that channel.

To rebuild manually, run the **Release** workflow from the Actions tab and enter the app name. You can optionally pick a single channel or skip the build cache. To publish the result, run it from `main` and tick **Release**; otherwise the images are only built and tested.

## Naming a pull request

Pull request titles must follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):

```text
<type>[(<scope>)][!]: <description>
```

**Type** is one of:

| Type | Use for |
| --- | --- |
| `feat` | a new app, channel or feature |
| `fix` | a bug fix |
| `release` | an app version update, normally opened by Renovate |
| `chore` | maintenance, such as dependency updates and cleanup |
| `ci` | workflows and composite actions |
| `docs` | documentation only |
| `refactor` | restructuring that doesn't change behavior |
| `test` | tests only |

**Scope** is the app name when the change affects a single app, such as `radarr`. Otherwise use the area, such as `go` or `github-action`, or leave it out if the change is repository-wide.

**`!`** marks a breaking change: users have to change something when they update.

**Description** says what the change does. Start with a lowercase verb (`add`, `fix`, `remove`), keep it short and don't end it with a period.

Examples:

```text
feat(sonarr): add sonarr
fix(radarr): fail the build when the download fails
feat(radarr)!: remove the nightly channel
release(radarr): update radarr-develop ( 7.1.0.10948 → 7.1.1.11003 )
chore(github-action): update action actions/checkout (v7.0.0 → v7.0.1)
docs: explain how to pin an image digest
```

Only the title has to follow this format; individual commit messages don't.

## Building locally

Requires Docker with Buildx. From an app directory:

```sh
cd apps/radarr
docker buildx bake local              # all channels, loaded into the local daemon
docker buildx bake image-local-master # a single channel
```

This produces images tagged `radarr:master`, `radarr:develop` and `radarr:nightly`.

## Testing

Every image is smoke tested after it is built, on each platform it is built for. In CI a failing test fails the build, and on release it stops the image from being tagged.

The tests are written in Go ([testcontainers-go](https://golang.testcontainers.org/)) and almost all of the logic lives in [`testhelpers/`](testhelpers). They check that the image:

- runs as a non-root user and carries the required OCI labels
- contains the files and commands you list
- starts with an empty `/config` and answers its health endpoint within the timeout
- is still running a few seconds later

The image comes from the `TEST_IMAGE` environment variable, so one test covers every channel. To run it locally you need Docker and [Go](https://go.dev/dl/):

```sh
cd apps/radarr && docker buildx bake image-local-master && cd ../..
TEST_IMAGE=radarr:master go test -v ./apps/radarr/...
```

Each app only provides `apps/<app>/container_test.go` with its own values:

```go
func TestImage(t *testing.T) {
	testhelpers.Run(t, testhelpers.Spec{
		Port:          "7878",
		HealthPath:    "/ping",
		ExpectedFiles: []string{"/app/bin/Radarr"},
	})
}
```

See `Spec` in [`testhelpers/spec.go`](testhelpers/spec.go) for the optional fields (`Commands`, `LogContains`, `Env`, `StartupTimeout`, ...).

## Repository layout

```text
apps/
  <app>/
    Dockerfile        # image definition
    docker-bake.hcl   # channels, versions, platforms, labels
    entrypoint.sh     # container entrypoint (copied into the image root)
    container_test.go # app specific values for the shared tests (port, health path, files)
    .dockerignore
testhelpers/          # shared container tests used by every app
go.mod                # Go module for the tests
.github/
  actions/            # composite actions used by the workflows
  workflows/          # pull request and release pipelines, shared app-build and app-builder
```
