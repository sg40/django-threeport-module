# Releasing

Pushing a version tag to a commit on `main` releases the module. Nothing else is
done by hand. The release workflow, [release.yml](../.github/workflows/release.yml):

1. Refuses the tag unless it is on `main` and matches
   `internal/version/version.txt`. This runs before anything is pushed.
2. Builds the module images for `linux/amd64` and `linux/arm64` and pushes each
   as one multi-arch image to `ghcr.io/threeport`:
   - `threeport-django-rest-api`
   - `threeport-django-database-migrator`
   - `threeport-django-django-controller`
   - `threeport-django-plugin`, the image the control plane runs as the module's
     install job
3. Creates a GitHub release with generated release notes. A tag that contains a
   `-`, such as `v0.1.0-rc.0`, is marked as a prerelease.

The release is created last, so a failed image build never leaves a release
entry that has no images.

Each image is tagged with the version and carries the OCI labels
`org.opencontainers.image.version` (the tag), `org.opencontainers.image.revision`
(the commit) and `org.opencontainers.image.created`.

## Cut a release

Merge everything the release needs to `main` and pull it. Then, from a clean
checkout of `main`:

```bash
RELEASE_VERSION=v0.1.0 make release
```

Release candidates are cut the same way, from `main`, because CI refuses a tag
that is not on `main`:

```bash
RELEASE_VERSION=v0.1.0-rc.0 make release
```

`make release` stops before changing anything unless the version looks like
`v0.1.0` or `v0.1.0-rc.0`, you are on `main` with a clean tree, `main` matches
the remote's `main`, and the tag does not exist yet. It asks you to confirm,
and then:

- writes the version to `internal/version/version.txt`. This is the default
  image tag for `tptctl django install` and what `tptctl django version` and the
  API's `/version` report.
- sets the `// @version` line in `cmd/rest-api/main_gen.go`, which the SDK
  generates from `version.txt`, so regenerating does not change it back.
- commits both files as `release: cut version <version>`.
- tags that commit and pushes the commit and only that tag, together.

It pushes to the remote named `origin`. If `origin` in your clone is a fork, name
the remote that holds the project's `main`:

```bash
REMOTE=upstream RELEASE_VERSION=v0.1.0 make release
```

If the push is refused, nothing reaches the remote and `make release` prints the
two commands that undo the local commit and tag.

Where the images are pulled from comes from `ImageNamespace` in
[sdk-config.yaml](../sdk-config.yaml), which generates `ReleaseImageNamespace`.
Changing it means regenerating with the `threeport-sdk` that matches the
Threeport pin in `go.mod`; see Development in the [README](../README.md).

## Check a release

Both platforms are listed for each image. buildx also adds two `unknown/unknown`
entries, which are its provenance attestations, not platforms:

```bash
docker buildx imagetools inspect ghcr.io/threeport/threeport-django-rest-api:v0.1.0
```

The labels, per platform:

```bash
docker buildx imagetools inspect \
  --format '{{json (index .Image "linux/arm64").Config.Labels}}' \
  ghcr.io/threeport/threeport-django-rest-api:v0.1.0
```

## If release CI fails

Look at the failed run in the Actions tab first.

If the cause is outside the repository, such as a transient error or a package
permission you have since fixed in settings, re-run the workflow from the Actions
tab. The tag has not changed, and re-pushing an image tag replaces what the
failed run pushed.

If the cause is in the repository, such as a build error or a wrong `version.txt`:

1. Fix it on `main` through a pull request, and pull `main`.
2. If a GitHub release exists for the tag, delete it:

   ```bash
   gh release delete v0.1.0
   ```

3. Delete the tag, locally and on the remote:

   ```bash
   git tag -d v0.1.0
   git push --delete origin v0.1.0
   ```

4. Tag the fixed `main` and push the tag. `make release` is not used here: the
   release commit is already on `main`, so it would have nothing to commit.
   `internal/version/version.txt` must still say the version.

   ```bash
   git tag v0.1.0
   git push origin v0.1.0
   ```

## Package visibility and permissions

GHCR creates new packages as private. After the first release, a maintainer makes
each of the four packages public, in the package's settings. Until then an
anonymous pull fails.

If the push to `ghcr.io/threeport` fails with a 403:

- Check the `threeport` organization's package settings, which control whether
  Actions may create packages.
- Check whether a package of the same name already exists without being linked to
  this repository. If it does, grant this repository write access under the
  package's "Manage Actions access" setting.
