# Releasing

Stable releases are made by [release-please](https://github.com/googleapis/release-please):
merging its release PR on `main` tags `vX.Y.Z`, updates `CHANGELOG.md` and
`.release-please-manifest.json`, and starts `.github/workflows/release.yml`.

Release candidates (`vX.Y.Z-rc.N`) are cut by hand, because release-please is
not set up for pre-releases. This page covers both.

## What a tag publishes

`release.yml` runs for any `v<major>.<minor>.<patch>` tag, with or without a
pre-release suffix. Its first job (`.github/scripts/release-version.sh`) decides
what kind of release it is:

| | Stable `v1.0.0` | Release candidate `v1.0.0-rc.1` |
|---|---|---|
| GitHub release | normal, becomes "latest" | **pre-release**, "latest" stays on the last stable |
| Container (`ghcr.io/dirtybirthdaycake/ymmd`) | `:1.0.0` and `:latest` | `:1.0.0-rc.1` and `:rc`, **never** `:latest` |
| macOS `CFBundleShortVersionString` / `CFBundleVersion` | `1.0.0` | `1.0.0` (bundle versions must be numeric) |
| Asset names | `ymm_v1.0.0_…`, `ymm_1.0.0_…` | `ymm_v1.0.0-rc.1_…`, `ymm_1.0.0-rc.1_…` |

A tag that is not `vMAJOR.MINOR.PATCH[-pre]` fails the first job and publishes
nothing.

## Release signing key

Every release carries `ymm_<tag>_SHA256SUMS`, the SHA-256 of each of its
files, and `ymm_<tag>_SHA256SUMS.sig`, an Ed25519 signature of it (base64).
The `sign-release` job in `release.yml` makes both once every file is
uploaded, with the private key in the `RELEASE_SIGNING_KEY` repository secret.

The in-app updater installs a download only when its checksum is listed in a
manifest whose signature verifies against a public key built into the app,
`desktop/internal/updater/release_signing_key.pem`. Someone who can upload
release assets but does not hold the key cannot make the app install their
file. The updater refuses, with a message pointing to the releases page:

- a release with no manifest or no signature (this includes every release
  published before signing existed; an app only ever installs releases newer
  than itself, so in practice this means a signature was stripped or the
  signing job has not finished yet),
- a signature that does not verify against any built-in key,
- a download whose checksum is missing from, or does not match, the manifest,
- any release at all, if the build has no key in `release_signing_key.pem`.

The unsigned `ymm_<version>_checksums.txt` and `<asset>.sha256` files are
still published for people checking downloads by hand; the app ignores them.

`release.yml` checks the secret in its first job, before anything is
published: the run fails if `RELEASE_SIGNING_KEY` is missing, is not an
Ed25519 key, or its public half is not in `release_signing_key.pem`.

### Setting up the key (once)

```bash
openssl genpkey -algorithm ed25519 -out ymm-release-key.pem
openssl pkey -in ymm-release-key.pem -pubout >> desktop/internal/updater/release_signing_key.pem
gh secret set RELEASE_SIGNING_KEY < ymm-release-key.pem
```

Commit the public key (a normal PR), keep `ymm-release-key.pem` somewhere
safe offline (a password manager), and delete the local copy. The first
release built with the public key in place is the first that enforces
signatures, so the key has to be there before that release is cut.

### Rotating the key

The running app verifies the *next* release with the keys it was built with,
so a new key is introduced one release ahead:

1. Append the new public key to `release_signing_key.pem` (keep the old one)
   and ship a release signed with the old key.
2. Once users have that release, switch `RELEASE_SIGNING_KEY` to the new key.
3. Remove the old public key in a later release.

If the private key leaks, remove its public key from the file and rotate as
above; apps that still trust the leaked key are exposed until they update.

## Cutting a release candidate

1. Make sure `main` is green and holds what the RC should contain. Do **not**
   merge the open release-please PR: that would publish a stable release.
2. Pick the tag. Use `-rc.N` with a dot (`v1.0.0-rc.1`, `v1.0.0-rc.2`, ...) so
   that semantic-version ordering is numeric (`rc.10` sorts after `rc.9`).
3. Tag the commit and push the tag (a tag pushed with your own credentials
   starts `release.yml`):

   ```bash
   git fetch origin
   git tag -a v1.0.0-rc.1 origin/main -m "v1.0.0-rc.1"
   git push origin v1.0.0-rc.1
   ```

   If the run did not start, start it on the tag by hand:
   `gh workflow run release.yml --ref v1.0.0-rc.1`.
4. Check the run: the "Release version" summary should say
   `Pre-release: true`, the GitHub release should carry the *Pre-release*
   badge and the `ymm_v1.0.0-rc.1_SHA256SUMS` and `.sig` files, and GHCR
   should have `:1.0.0-rc.1` and `:rc` but an unchanged `:latest`.
5. Do not edit `CHANGELOG.md` or `.release-please-manifest.json` for an RC.
   release-please keeps tracking from the last stable release, so the final
   release's changelog covers everything since then. The RC's GitHub release
   notes come from GoReleaser.

To withdraw a bad RC, delete its GitHub release and tag and cut the next
`rc.N`; never reuse an RC number.

## Shipping the final release

When the last RC is good, make release-please produce the final version by
merging a commit to `main` whose message has a `Release-As` footer:

```bash
git commit --allow-empty -m "chore: release 1.0.0" -m "Release-As: 1.0.0"
```

release-please then updates its release PR to `1.0.0`. Merging that PR tags
`v1.0.0`, writes the changelog and manifest and runs `release.yml` as for any
stable release, which moves `:latest` to `1.0.0`.

## How testers get release candidates

The in-app updater asks GitHub for the **latest** release, and GitHub never
returns a pre-release there. This is deliberate: normal users are never offered
an RC. It also means:

- **Desktop testers** install each RC by hand from its pre-release page on
  [Releases](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases).
  The app does **not** offer RC2 to someone on RC1.
- When the final release is published, testers on any of its RCs **are**
  offered it in-app, because `1.0.0` is newer than `1.0.0-rc.N`. After that
  they are back on the stable channel.
- **Docker testers** use `ghcr.io/dirtybirthdaycake/ymmd:rc` (always the newest
  RC) or pin `:1.0.0-rc.N`, then switch back to `:latest` after the final
  release.

## Dry run

To check the pipeline without touching this repository's releases or
packages, push a throwaway tag such as `v0.0.0-rc.1` to a fork (Actions
enabled), then confirm the points in step 4 and delete the tag, release and
package in the fork afterwards. The tag-to-metadata rules alone are covered by
`.github/scripts/release-version_test.sh`, which CI runs.
