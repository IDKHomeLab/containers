# AGENTS.md: containers

Guidance for AI coding agents (and humans) working in this repository. It builds minimal, multi-arch Alpine images for self-hosted apps and publishes them to `ghcr.io/idkhomelab/<app>`. Go exists only to smoke test those images with `testcontainers-go`; there is no application code. For the full how-to (adding an app, building, testing) read [CONTRIBUTING.md](CONTRIBUTING.md); this file covers the rules and the traps.

## Working in this repo: commits and safety

- PR titles follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/): `<type>[(scope)][!]: <description>`. Renovate uses `release(<app>)` for app version bumps and `chore(<scope>)` for the rest; match that style. The allowed types and scopes are in [CONTRIBUTING.md](CONTRIBUTING.md#naming-a-pull-request).
- Never `git commit`, `git push` or open a PR unless asked. Ask before anything destructive or hard to reverse.
- Don't state an API from memory: check `pkg.go.dev`, the Docker Buildx bake docs or this repo's own code (`testhelpers/`) before assuming a helper or option exists.
- After a change, build and test the affected app locally (see "Running") before calling it done. CI is defined in `.github/workflows/`; read it rather than guessing what runs.

## Layout

- `apps/<app>/`: `Dockerfile`, `docker-bake.hcl`, `entrypoint.sh`, `container_test.go`, `.dockerignore`. `apps/radarr` is the template.
- `testhelpers/`: all shared test logic. `spec.go` defines `Spec` and `Run`; `checks.go` and `container.go` hold the checks and container lifecycle.
- `.github/actions/`, `.github/workflows/`: composite actions and the pull request and release pipelines. `app-build` builds and tests an app (pull requests call it with read-only access); `app-builder` calls it for releases, then publishes and attests.

## Conventions

### Images

- Base on `docker.io/library/alpine`, using the same tag as the other apps. The allowed Alpine version is set by the "Allowed Alpine version" rule in `.renovaterc.json5`; don't bump it in a single app.
- Run as `nobody:nogroup` (65534), data in `/config` (hardcoded), entrypoint `/usr/bin/catatonit -- /entrypoint.sh`, and `entrypoint.sh` ends in `exec ... "$@"`.
- `docker-bake.hcl` must define `SOURCE`, `PRIMARY_BRANCH`, one `VERSION_<BRANCH>` per channel with a `# renovate:` comment directly above it, a `default` group with one `image-<branch>` target per channel, and matching `image-local-<branch>` targets. The Renovate regex in `.renovaterc.json5` depends on that exact comment/variable shape.
- Images must carry the OCI `title`, `version`, `source` and `vendor` labels; the tests check them.

### Tests

- An app's `container_test.go` only fills in a `testhelpers.Spec` and calls `testhelpers.Run`. New kinds of checks go into `testhelpers/` as a `Spec` field, not into one app's test: that's the DRY boundary.
- `TEST_IMAGE` selects the image; `Run` fails (not skips) when it's unset, so CI can't pass by testing nothing. Keep it that way.
- Use `HealthBodyContains` for apps that answer 200 on every path.

### Workflows

- Local actions and reusable workflows are referenced as `uses: $/.github/...` (GitHub's self-repository syntax, required by zizmor). This is intentional; use it for new references. actionlint reports "ref is missing" on these lines; ignore that.
- Pin third-party actions to a full commit SHA with a `# vX.Y.Z` comment, set `persist-credentials: false` on checkout, and give each job least-privilege `permissions`. zizmor runs on every PR; exceptions go in `.github/zizmor.yml` with a comment explaining why.

### Files

- LF line endings everywhere (`.gitattributes`); CRLF breaks shell scripts in images. On Windows, check `entrypoint.sh` stays LF and executable.

## Running

Requires Docker with Buildx and Go (version from `go.mod`). From the repo root:

```sh
cd apps/<app> && docker buildx bake image-local-<branch> && cd ../..
TEST_IMAGE=<app>:<branch> go test -v -count=1 ./apps/<app>/...
```

`go vet ./...` and `gofmt -s -l .` must be clean, and so must hadolint (rules in `.hadolint.yaml`) and shellcheck; CI checks all four on every PR. CI picks the apps to build from the changed directories under `apps/` and builds only the channels whose version changed.
