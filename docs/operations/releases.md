# CLI alpha releases

The current immutable [Storm CLI v0.1.0-alpha.2](https://github.com/Storm-Harbor/storm-harbor-control-plane/releases/tag/v0.1.0-alpha.2) comes from `aeb25a76203c680dd818991399e67abf5fe43206`. It supports offline validation and semantic configuration digests. The [release workflow](https://github.com/Storm-Harbor/storm-harbor-control-plane/actions/runs/50030513215) prepared the three native packages. [Qualification #62](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/62) records the verified downloads and offline checks.

The [first alpha](https://github.com/Storm-Harbor/storm-harbor-control-plane/releases/tag/v0.1.0-alpha.1) remains available for validation only. Each new release requires an unused tag and a verified source revision.

## Publication contract

On a protected push to `develop` or `master`, the Linux job checks the original atomic Go coverage profile against tracked application sources. It retains only `coverage.out` in the separate `go-coverage-<run-id>-<attempt>` artifact for three days. Verify the repository, workflow, branch, revision, successful jobs and attempt before consuming a report. A rerun needs its own report. Pull requests and manual dispatches do not publish coverage. Coverage evidence alone cannot authorize a release.

| Gate | Required behavior |
| --- | --- |
| Dispatch | Explicit maintainer invocation from canonical repository `master`; serialized runs; bounded alpha-version input; GitHub CLI 2.x >= 2.93 |
| Source | The exact commit passed successful `Go CLI` and `Documentation` push workflows on master |
| Identity | Signing uses GitHub workload identity; ordinary build/PR jobs keep read-only permissions and cannot sign or publish |
| Native platforms | Linux amd64, macOS arm64 and Windows amd64 must match the actual Go host; no unsupported cross-build is published |
| Executable | Each native binary must pass the versioned acceptance suite, including version and exact source revision |
| Package | Go build tool creates deterministic tar.gz/zip packages, bounded allowlisted contents, legal notices and a digest manifest; no existing package is overwritten |
| Provenance | Both binary and archive receive signed attestations; publisher verifies repository, signer workflow, master ref, source commit and hosted runner identity |
| Draft | Verify every expected archive/bundle, generate checksums and attach all seven assets to an unpublished draft |
| Publication | An authenticated maintainer verifies administrative immutability policy and all signed draft assets, seals the draft and verifies the resulting immutable release |

GitHub distinguishes signed build provenance from release integrity. The workflow uses [artifact attestations](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations) for the build and [immutable release attestations](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases) for the published tag/assets. A checksum alone does not establish either identity.

The workflow requests signing permissions only in build jobs and release-write permission only in its verified draft job. It never publishes the draft. GitHub's [immutable-release settings endpoint](https://docs.github.com/en/rest/repos/repos#check-if-immutable-releases-are-enabled-for-a-repository) requires administrative read access, which `GITHUB_TOKEN` cannot request. The authenticated maintainer checks that policy immediately before publication; no administrative token is stored in CI. A repository variable or permission-denied response is not policy proof.

Use a maintained GitHub CLI 2.x version at least 2.93 for all verification. This minimum includes the upstream fix for [authorization-header forwarding during attestation/release verification](https://github.com/cli/cli/security/advisories/GHSA-8xvp-7hj6-mcj9). The build workflow checks its installed client before any verification. No provider credential, customer environment, GitHub App key, vault, cloud resource, AI call or recovery execution belongs to publication.

## Maintainer sequence

1. Manually merge the reviewed workflow/packaging PR into `develop` and validate it. Then manually merge a separate same-repository `develop` → `master` promotion PR. Wait for Go and documentation push checks on the exact new `master` commit and verify its documentation publication.
2. Using an authenticated maintainer account with administrative read access, confirm repository release immutability is enabled and choose an unused alpha tag. Existing tags/drafts/releases cause a refusal; neither tags nor assets are overwritten. After artifact verification, the publisher atomically creates the new tag at the reviewed source SHA, verifies that target before creating the draft and again after immutable publication, and never moves an existing tag.
3. Dispatch from master, for example:

   ```sh
   gh workflow run release-cli.yml --repo Storm-Harbor/storm-harbor-control-plane \
     --ref master -f version="${NEW_VERSION:?Choose an unused alpha tag}"
   ```

4. Inspect the completed workflow, all native binary/attestation checks and the unpublished draft. CI prepares assets; successful CI is not publication. The draft must have exactly seven expected assets, the reviewed source and an unchanged tag.
5. Verify and seal the draft using the maintainer sequence below. A skipped, failed or partially completed stage is not a released version.
6. Verify a freshly downloaded package and exercise it before adoption. Keep the native delivery issue/umbrella open while publication, signature or acceptance gates remain pending.

The Go package tool is `go run ./cmd/storm-package`; it is a maintainer build tool, not a recovery command or installer. Packages contain `storm`/`storm.exe`, `build-info.txt`, `build-manifest.json`, the Apache license and dependency/toolchain notices. Their manifest records version, source revision, target, Go version and each included file's size/SHA-256, without filesystem source paths. Only the pipeline's qualified native matrix establishes platform availability.

## Maintainer verification and sealing

Run this only after the reviewed preparation workflow succeeds, with GitHub CLI 2.x >= 2.93 and the maintainer's normal authenticated account. Administrative access is used only to read repository policy; publication needs contents write. Keep credentials in the normal credential manager, never in commands, source, logs or CI secrets. The following shell example assumes GNU checksum tools; use `shasum -a 256 -c` on macOS.

```sh
set -euo pipefail
REPO=Storm-Harbor/storm-harbor-control-plane
VERSION="${NEW_VERSION:?Select the reviewed draft tag}"
SOURCE_REVISION="$(gh api "repos/$REPO/git/ref/heads/master" --jq .object.sha)"
[[ "$SOURCE_REVISION" =~ ^[a-f0-9]{40}$ ]] || exit 1
[[ "$VERSION" =~ ^v0\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)-alpha\.[1-9][0-9]*$ ]] || exit 1
STORM_VERIFY_DIR="$(mktemp -d)"
gh release view "$VERSION" --repo "$REPO" \
  --json assets,isDraft,isPrerelease,tagName,targetCommitish > "$STORM_VERIFY_DIR/draft.json"
jq -e --arg tag "$VERSION" --arg sha "$SOURCE_REVISION" \
  '.isDraft == true and .isPrerelease == true and .tagName == $tag and .targetCommitish == $sha and (.assets | length) == 7' \
  "$STORM_VERIFY_DIR/draft.json" > /dev/null
# Keep downloaded assets in their own directory; metadata is not an asset.
mkdir "$STORM_VERIFY_DIR/assets"
gh release download "$VERSION" --repo "$REPO" --dir "$STORM_VERIFY_DIR/assets"
cd "$STORM_VERIFY_DIR/assets"
expected=("storm_${VERSION}_linux_amd64.tar.gz" "storm_${VERSION}_darwin_arm64.tar.gz" "storm_${VERSION}_windows_amd64.zip")
bundles=("storm_${VERSION}_linux_amd64.sigstore.jsonl" "storm_${VERSION}_darwin_arm64.sigstore.jsonl" "storm_${VERSION}_windows_amd64.sigstore.jsonl")
test "$(find . -mindepth 1 -maxdepth 1 -type f | wc -l)" -eq 7
for index in 0 1 2; do
  test -f "${expected[$index]}" && test ! -L "${expected[$index]}"
  test -f "${bundles[$index]}" && test ! -L "${bundles[$index]}"
  gh attestation verify "${expected[$index]}" --repo "$REPO" \
    --bundle "${bundles[$index]}" --signer-workflow "$REPO/.github/workflows/release-cli.yml" \
    --source-ref refs/heads/master --source-digest "$SOURCE_REVISION" --deny-self-hosted-runners
done
test -f SHA256SUMS && test ! -L SHA256SUMS
sha256sum --check SHA256SUMS
# Administrative policy read is a maintainer action, outside GITHUB_TOKEN CI.
test "$(gh api "repos/$REPO/immutable-releases" --jq .enabled)" = true
test "$(gh api "repos/$REPO/git/ref/tags/$VERSION" --jq .object.sha)" = "$SOURCE_REVISION"
gh release edit "$VERSION" --repo "$REPO" --draft=false --latest=false
test "$(gh release view "$VERSION" --repo "$REPO" --json isImmutable --jq .isImmutable)" = true
test "$(gh api "repos/$REPO/git/ref/tags/$VERSION" --jq .object.sha)" = "$SOURCE_REVISION"
gh release verify "$VERSION" --repo "$REPO"
for asset in "${expected[@]}" "${bundles[@]}" SHA256SUMS; do
  gh release verify-asset "$VERSION" "$asset" --repo "$REPO"
done
```

If policy access is denied/disabled, source/tag differs, assets are missing or signatures fail, stop with the draft unpublished. Do not ignore errors, publish a mutable release or broaden CI credentials. After sealing, corrections require a new version. Independently download/inspect the published package and run executable acceptance before adopter workflows consume it.

## Verify before use

Use Bash with `jq`, GNU sha256sum and GitHub CLI 2.x (2.93 or later) in an empty directory on Linux amd64. Select the corresponding archive/bundle from the release for another supported platform. GitHub CLI must support `attestation verify`, `release verify` and `release verify-asset`; the pipeline checks this before publication.

```sh
set -euo pipefail
REPO=Storm-Harbor/storm-harbor-control-plane
VERSION=v0.1.0-alpha.2
ARCHIVE="storm_${VERSION}_linux_amd64.tar.gz"
BUNDLE="storm_${VERSION}_linux_amd64.sigstore.jsonl"

gh release verify "$VERSION" --repo "$REPO"
gh release download "$VERSION" --repo "$REPO" \
  --pattern "$ARCHIVE" --pattern "$BUNDLE" --pattern SHA256SUMS
for asset in "$ARCHIVE" "$BUNDLE" SHA256SUMS; do
  gh release verify-asset "$VERSION" "$asset" --repo "$REPO"
done
sha256sum --ignore-missing --check SHA256SUMS
SOURCE_REVISION=aeb25a76203c680dd818991399e67abf5fe43206
gh attestation verify "$ARCHIVE" --repo "$REPO" --bundle "$BUNDLE" \
  --signer-workflow "$REPO/.github/workflows/release-cli.yml" \
  --source-ref refs/heads/master --source-digest "$SOURCE_REVISION" \
  --deny-self-hosted-runners

mkdir "storm-$VERSION"
tar -xzf "$ARCHIVE" -C "storm-$VERSION"
gh attestation verify "./storm-$VERSION/storm" --repo "$REPO" --bundle "$BUNDLE" \
  --signer-workflow "$REPO/.github/workflows/release-cli.yml" \
  --source-ref refs/heads/master --source-digest "$SOURCE_REVISION" \
  --deny-self-hosted-runners
"./storm-$VERSION/storm" version --output json |
  jq -e --arg version "$VERSION" --arg revision "$SOURCE_REVISION" \
    '.status == "ok" and .build.version == $version and .build.revision == $revision'
```

The reported version/revision must match the verified release. Use [offline validation](../getting-started/offline-cli.md) with independently supplied local expected scope. Verification does not authorize a cloud action or prove recovery readiness.

## Public container images

Storm Harbor uses [GitHub Container Registry (GHCR)](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry) as the default destination for open-source images. Each component gets a lowercase package name under `ghcr.io/storm-harbor/`. The first planned package is `ghcr.io/storm-harbor/storm-cli`. **The CLI image is a local candidate.** Native downloads remain available.

Harbor Lens keeps its private Google Artifact Registry. Customer code, configuration, credentials, operational evidence and proprietary AI components stay outside these images. A customer can mirror an accepted image into a registry of their choice and verify its digest before use.

### Build the local candidate

Complete [Verify before use](#verify-before-use) in an empty working directory on Linux amd64. Keep that shell, the verified release directory and the original `VERSION` and `SOURCE_REVISION` values. Point `CONTROL_PLANE` at the absolute path of a reviewed control plane checkout. Use a fresh build directory for each candidate. The Dockerfile uses a numeric user and copies the nine release files into an empty image.

```bash
set -euo pipefail
: "${CONTROL_PLANE:?Set the absolute path to the reviewed checkout}"
payload="$PWD/storm-$VERSION"
image="storm-cli-local:$VERSION"
jq -e --arg v "$VERSION" --arg s "$SOURCE_REVISION" '
  .version == $v and .sourceRevision == $s and
  .os == "linux" and .architecture == "amd64"
' "$payload/build-manifest.json"
(
  cd "$payload"
  jq -r '.files[] | "\(.sha256)  \(.path)"' build-manifest.json | sha256sum -c -
)
(
  context=$(mktemp -d)
  trap 'rm -rf -- "$context"' EXIT
  mkdir "$context/licenses"
  cp "$payload"/{storm,LICENSE,build-info.txt,build-manifest.json} "$context/"
  cp "$payload"/licenses/*.txt "$context/licenses/"
  docker build --network=none --no-cache --platform=linux/amd64 \
    --build-arg VERSION="$VERSION" --build-arg SOURCE_REVISION="$SOURCE_REVISION" \
    --file "$CONTROL_PLANE/packaging/cli/Dockerfile" --tag "$image" "$context"
)
```

Verify the image before running it. A correct version response alone cannot detect an old manifest beside a new binary. Reject the candidate on any mismatch. The following check streams each file from a stopped container and compares it with the verified release.

```bash
(
  set -euo pipefail
  container=$(docker create --pull=never --network=none --read-only "$image" version)
  trap 'docker rm "$container" >/dev/null' EXIT
  docker cp "$container:/usr/local/bin/storm" - | tar -xOf - | cmp "$payload/storm" -
  cd "$payload"
  for file in build-manifest.json build-info.txt LICENSE licenses/*.txt; do
    docker cp "$container:/usr/share/doc/storm/$file" - | tar -xOf - | cmp "$file" -
  done
)
```

### Test offline

Mount only the synthetic exercise file, read-only. Check both the expected project and an intentionally incorrect project. The CLI validates local declarations and never performs recovery.

```bash
storm_cli_offline() {
  docker run --rm --pull=never --platform=linux/amd64 --network=none \
    --read-only --cap-drop=ALL --security-opt=no-new-privileges \
    --mount "type=bind,src=$CONTROL_PLANE/examples/exercise.yaml,dst=/input/exercise.yaml,readonly" \
    "$image" "$@"
}
storm_cli_offline version --output json |
  jq -e --arg v "$VERSION" --arg s "$SOURCE_REVISION" \
    '.status == "ok" and .build.version == $v and .build.revision == $s'
args=(--file /input/exercise.yaml --organization org-example --output json)
storm_cli_offline validate "${args[@]}" --project project-example | jq -e '.status == "valid"'
storm_cli_offline digest "${args[@]}" --project project-example |
  jq -e '.configurationDigest.algorithm == "sha256" and (.configurationDigest.digest | length == 64)'
rc=0
rejection=$(storm_cli_offline validate "${args[@]}" --project wrong-project 2>&1) || rc=$?
test "$rc" -eq 2
printf '%s\n' "$rejection" | jq -e '.error.code == "SCOPE_MISMATCH"'
```

### Before public distribution

The v0.1.0-alpha.2 binary was built with Go 1.26.11. Updating the source toolchain leaves that binary unchanged. For the first public image, use a new verified release built with the reviewed Go patch. Check the binary's embedded Go version against the manifest and repeat the image scan on the exact candidate.

1. Qualify the exact protected `master` packaging commit and the immutable binary release independently. Keep the source revision in the OCI labels and the packaging revision in the image provenance. Inspect all layers, verify the binary and notices against the release, generate an SBOM and review vulnerability findings.
2. Use a separate, owner-approved release job with narrowly scoped package write permission. Keep pull requests and ordinary builds read-only. Refuse an existing version tag. Record the registry digest and verify the attestation against the expected repository, workflow and revision.
3. Confirm package ownership and visibility before announcing a release. [GitHub package visibility](https://docs.github.com/en/packages/learn-github-packages/configuring-a-packages-access-control-and-visibility) requires a separate decision. Making a package public is irreversible. Only change visibility after explicit owner approval.
4. Pull the exact `ghcr.io/storm-harbor/storm-cli@sha256:<digest>` anonymously in a clean environment. Verify the digest and provenance and repeat the offline tests using that reference. Publish the verified reference and supported platforms. For rollback, select the last accepted digest without reassigning tags.

## Failure and recovery

Before a draft exists, a failed attempt publishes no release; a new explicit dispatch can retry only if the version remains unused. If a draft/tag or partial upload exists, stop and inspect its source and assets. The workflow deliberately does not delete drafts, move tags, overwrite assets or silently resume unknown publication outcomes. Keep any incomplete draft unpublished until its exact provenance and asset set are reconciled under maintainer review.

After publication, verify the immutable release and its assets. Corrections require a new version. Review the pin in each adopter repository before using it in CI. The CLI uses [recovery contracts v0.1.0-alpha.2](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/releases/tag/v0.1.0-alpha.2). Operational approval, execution and live integrations require separate acceptance.
