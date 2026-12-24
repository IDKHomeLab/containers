# containers

Container images for self-hosted apps, built and published by IDKHomeLab to the GitHub Container Registry (`ghcr.io/idkhomelab/<app>`).

Images are minimal, Alpine-based, multi-arch (`linux/amd64`, `linux/arm64`) and run as a non-root user (`nobody:nogroup`).

## Tags

Each app can have multiple channels (upstream release branches). The primary channel is the stable one; the others are suffixed with their branch name.

| Tag | Meaning |
| --- | --- |
| `latest` | Latest build of the primary channel |
| `<version>` | A specific version of the primary channel, e.g. `7.0.3.10918` |
| `<branch>` | Latest build of another channel, e.g. `develop` |
| `<version>-<branch>` | A specific version of another channel, e.g. `7.1.0.10948-develop` |

### Pinning to a digest

Version tags follow the **application** version, not the container build. When the image is rebuilt without an upstream release (for example to pick up a new Alpine base or a packaging fix), the same tag is moved to the new build, so a tag alone does not guarantee you are running the same image.

We recommend pinning to the image's `sha256` digest. Find it with:

```sh
docker buildx imagetools inspect ghcr.io/idkhomelab/<app>:<tag>
```

Use the top-level `Digest:` (the multi-arch index) so the same reference works on both `linux/amd64` and `linux/arm64`, then keep the tag alongside it for readability:

```text
ghcr.io/idkhomelab/<app>:<tag>@sha256:<digest>
```

When both are present, the digest is what gets pulled; the tag is informational and lets update tools show you which version you are moving between.

Digest pinning works well with Renovate (enable the `docker:pinDigests` preset) and Dependabot, which open pull requests when either the digest or the version changes.

## Usage

Containers run as a non-root user (`65534:65534`) by default, which you can change as shown below. Persistent data lives in `/config`. This path is hardcoded, and the volume must be writable by the user the container runs as.

Apps are mostly configured with environment variables; check the upstream docs for the names. Some settings are only accepted as command-line arguments. Pass these with `command` in Docker Compose or [`args`](https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/) in Kubernetes.

### Docker Compose

```yaml
services:
  <app>:
    image: ghcr.io/idkhomelab/<app>:<tag>@sha256:<digest>
    user: 1000:1000 # /config must be writable by this user
    read_only: true # may require mounting additional dirs as tmpfs
    tmpfs:
      - /tmp:rw
    environment:
      <ENV_VAR>: "<value>" # app specific
    volumes:
      - ./config:/config
    # command: # optional app arguments
    #   - --port
    #   - "8080"
```

### Kubernetes

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: <app>
# ...
spec:
  # ...
  template:
    # ...
    spec:
      containers:
        - name: <app>
          image: ghcr.io/idkhomelab/<app>:<tag>@sha256:<digest>
          env:
            - name: <ENV_VAR> # app specific
              value: "<value>"
          # args: # optional app arguments
          #   - --port
          #   - "8080"
          securityContext:
            allowPrivilegeEscalation: false
            capabilities:
              drop:
                - ALL
            readOnlyRootFilesystem: true # may require mounting additional dirs as emptyDir
          volumeMounts:
            - name: config
              mountPath: /config
            - name: tmp
              mountPath: /tmp
      securityContext:
        runAsUser: 1000
        runAsGroup: 1000
        fsGroup: 1000 # makes /config writable, requires CSI support
        fsGroupChangePolicy: OnRootMismatch # requires CSI support
      volumes:
        - name: config
          persistentVolumeClaim:
            claimName: <app>-config
        - name: tmp
          emptyDir: {}
# ...
```

### Verify image signature

Images are signed with [build provenance attestations](https://github.com/actions/attest). To verify that an image was built by this repository's CI:

```sh
gh attestation verify --repo IDKHomeLab/containers oci://ghcr.io/idkhomelab/<app>:<tag>
```

Or with [cosign](https://github.com/sigstore/cosign):

```sh
cosign verify-attestation --new-bundle-format --type slsaprovenance1 \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com" \
  --certificate-identity "https://github.com/IDKHomeLab/containers/.github/workflows/app-builder.yaml@refs/heads/main" \
  ghcr.io/idkhomelab/<app>:<tag>
```

## Contributing

We encourage using official upstream container images whenever possible. Packaging an app here makes sense if the upstream application is actively maintained, and at least one of the following applies:

- no official image exists
- the official image does not support multi-arch builds
- the official image does not tag releases
- neither the official image nor other existing images offer multiple channels (for example stable, develop and nightly)

See [CONTRIBUTING.md](CONTRIBUTING.md) to build, test or add an app.

## License

[Apache-2.0](LICENSE). Much of this repository (the layout, workflows and bake setup) is derived from [home-operations/containers](https://github.com/home-operations/containers) and modified; see [NOTICE](NOTICE). The applications packaged in the images are licensed by their respective upstream projects.
