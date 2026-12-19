# Docker Hub mirror

GHCR stays the canonical registry. A Docker Hub mirror is useful only if users ask for it; it must not add a second build or a second source of truth.

## One-time setup

1. Create `yanstd888/9routerx` on Docker Hub.
2. Add repository secrets `DOCKERHUB_USERNAME` and `DOCKERHUB_TOKEN`.

## Mirror workflow

Copy the manifest list instead of pulling and re-pushing one platform, so multi-arch images keep every platform:

```yaml
name: mirror-ghcr-to-dockerhub
on:
  release:
    types: [published]
  workflow_dispatch:
    inputs:
      tag:
        description: Existing GHCR tag to mirror
        required: true

permissions:
  contents: read
  packages: read

jobs:
  mirror:
    runs-on: ubuntu-latest
    steps:
      - uses: docker/setup-buildx-action@v3
      - name: Log in to GHCR
        run: echo "${{ secrets.GITHUB_TOKEN }}" | docker login ghcr.io -u "${{ github.actor }}" --password-stdin
      - name: Log in to Docker Hub
        run: echo "${{ secrets.DOCKERHUB_TOKEN }}" | docker login -u "${{ secrets.DOCKERHUB_USERNAME }}" --password-stdin
      - name: Mirror manifest
        env:
          TAG: ${{ inputs.tag || github.event.release.tag_name }}
        run: |
          VERSION="${TAG#v}"
          docker buildx imagetools create             -t "docker.io/yanstd888/9routerx:${VERSION}"             -t "docker.io/yanstd888/9routerx:latest"             "ghcr.io/yanstd888/9routerx:${VERSION}"
```

If the release tag and the GHCR tag differ, adjust `VERSION` to match the published image tag.

## Maintenance cost

- No extra build: the workflow copies an existing manifest.
- No extra config: it runs only on release or manual dispatch.
- If secrets are absent, the mirror step is skipped: the release stays green and GHCR remains the only registry. Remove the step if the mirror is not wanted.
- The README lists both pull commands, with GHCR as the canonical image and Docker Hub as the mirror.
