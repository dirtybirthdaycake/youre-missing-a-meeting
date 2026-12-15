# Releasing

Stable releases are made by [release-please](https://github.com/googleapis/release-please):
merging its release PR on `main` tags `vX.Y.Z`, updates `CHANGELOG.md` and
`.release-please-manifest.json`, and starts `.github/workflows/release.yml`.

The release PR is pushed with `GITHUB_TOKEN`, so no pull request workflows run
on it. On each push to `main`, `release-please.yml` reports the required
`CI gate` check on every open release PR itself: it passes only when the PR
changes nothing but `CHANGELOG.md` and `.release-please-manifest.json`.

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

## Release pipeline order

A release is a **draft** until it is complete (#186): release-please and
GoReleaser both create/update the release as a draft, the macOS, Windows
installer, container and signing jobs upload their artifacts into the draft
(re-uploads use `--clobber`, so re-running a failed job replaces what it made),
and the final `publish-release` job runs `gh release edit --draft=false` — with
`--latest` for a stable tag, and without it for a release candidate. While the
release is a draft it is invisible to clients, so the in-app updater and the
`releases/latest` link never see a release without its assets and signature
bundle. `sign-release` runs whenever the Linux + Windows job succeeded, even
when a macOS job failed, so the other platforms are still signed; and
`publish-release` only runs after signing succeeded. A failed macOS job is
re-run by hand afterwards and re-publishing is a no-op.

`release-please-config.json` sets `"force-tag-creation": true` next to
`"draft": true`. Without it release-please does not create the git tag for a
draft release, cannot find its own last release, and proposes wrong versions
(0.2.4, then 0.2.1) while the tag-triggered build fails with "No ref found".
Keep both settings together. If a draft is ever left behind with no assets,
delete it before the next release.

### One release per tag

Every asset must land on the single draft release that release-please creates
(named `vX.Y.Z`). Do not set `"skip-github-release"` in
`release-please-config.json`: with it, release-please creates neither the
release nor the tag, so nothing is built.

GitHub's "get release by tag" API does not return drafts, so GoReleaser's
`mode: keep-existing` on its own never finds release-please's draft and
creates a second release. That is how v0.3.1 to v0.3.3 shipped with only the
macOS files: GoReleaser's Linux and Windows assets went to a second draft,
while the macOS, signing and publish jobs used release-please's. GoReleaser
therefore sets `use_existing_draft: true`, which reuses the draft whose
**name** equals `name_template`, and `name_template` stays `"{{.Tag}}"` to
match release-please's name. `.github/scripts/release-config_test.sh` (run by
`ci-release.yml`) fails if these settings drift, and the `check-release` job in
`release.yml` stops a release before anything else is uploaded or published if
the tag has more than one release, or none with GoReleaser's Windows archive.

Because GoReleaser only looks for a *draft*, re-running the Linux + Windows
job after the release was published creates a second release, which
`check-release` then rejects. Re-run only failed jobs of a release that is
still a draft.

## Release signing

Releases are signed with Sigstore keyless signing, so there is no key or secret
to create, store or rotate. The `sign-release` job in `release.yml` writes
`ymm_<tag>_SHA256SUMS` (the SHA-256 of every release file) and signs it with
cosign using the job's GitHub OIDC identity (`id-token: write`), uploading the
Sigstore bundle `ymm_<tag>_SHA256SUMS.sigstore.json` next to it. If signing
fails, the job fails and the release has no bundle. Re-run the job to sign
again.

The in-app updater (`desktop/internal/updater/signature.go`, using
sigstore-go) installs a download only when its checksum is in a manifest whose
bundle has:

- a valid signature over the downloaded manifest,
- a certificate for exactly this repository's `release.yml` at the release's
  tag (`.../.github/workflows/release.yml@refs/tags/<tag>`), issued to
  `https://token.actions.githubusercontent.com`,
- a Rekor transparency log entry.

The trust root comes from Sigstore's TUF repository, starting from the root
embedded in sigstore-go and cached under the user cache directory. If it cannot
be loaded (for example offline) or anything above fails, the update is refused
and the user is pointed to the releases page. The repository, workflow and
issuer are constants in `signature.go`; change them if the repository or
workflow moves. Keep sigstore-go current through Dependabot, since it carries
the embedded TUF root.

v0.2.0 was tagged before keyless signing existed, so it was never built or
published. The first signed release is v0.2.1.

The unsigned `ymm_<version>_checksums.txt` and `<asset>.sha256` files are
still published for people checking downloads by hand; the app ignores them.

## Package managers

After a **stable** release is published, the `package-managers` job in
`release.yml` updates:

| | Where | Install command |
|---|---|---|
| Homebrew cask (macOS app) | `dirtybirthdaycake/homebrew-tap`, `Casks/youre-missing-a-meeting.rb` | `brew install --cask dirtybirthdaycake/tap/youre-missing-a-meeting` |
| Scoop (Windows zip) | `dirtybirthdaycake/scoop-bucket`, `bucket/youre-missing-a-meeting.json` | `scoop bucket add ymm https://github.com/dirtybirthdaycake/scoop-bucket` then `scoop install ymm/youre-missing-a-meeting` |
| winget (Windows installer) | a pull request on `microsoft/winget-pkgs` | `winget install dirtybirthdaycake.YoureMissingAMeeting` |

The cask and Scoop manifest are written by
`.github/scripts/package-manifests.sh` from the signed checksum manifest, so
they always match the files that were signed. Release candidates are never
published to package managers. The job runs after `publish-release`, not in
GoReleaser, because the package managers download from public release URLs,
which a draft does not have, and GoReleaser does not build the macOS app.

A copy installed with Homebrew or Scoop does not update itself: the app
detects it (`desktop/internal/updater/package_manager.go`) and shows the
`brew upgrade` or `scoop update` command instead of a download. winget runs
the same NSIS installer as the in-app update, so a winget install keeps
updating in the app and winget reads the new version from Windows.

If a macOS build failed, the checksum manifest has no macOS archive and the job
fails: re-run the macOS job, then `sign-release`, then this job.

### One-time setup

1. Create two **public** repositories in the `dirtybirthdaycake` account:
   `homebrew-tap` and `scoop-bucket` (each with a README, so `main` exists).
2. Create a fine-grained personal access token with **Contents: read and
   write** on only those two repositories, and save it as the Actions secret
   `PACKAGE_MANAGER_TOKEN`.
3. For winget: fork `microsoft/winget-pkgs` into the `dirtybirthdaycake`
   account, create a classic personal access token with the `public_repo`
   scope, and save it as the Actions secret `WINGET_TOKEN`.
4. winget can only update a package it already has, so submit the first
   version by hand, for example with
   `wingetcreate new <installer URL>` or `komac new`, using the identifier
   `dirtybirthdaycake.YoureMissingAMeeting` and the release's
   `ymm_vX.Y.Z_windows_amd64_installer.exe`. Set the installer's `Scope` to
   `user` (the installer is per user, with `RequestExecutionLevel user`) and
   `InstallerType` to `nullsoft`. Later releases are automatic.

Until a secret is set, its step is skipped with a warning and the release
itself is unaffected.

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
   badge and the `ymm_v1.0.0-rc.1_SHA256SUMS` and `ymm_v1.0.0-rc.1_SHA256SUMS.sigstore.json` files, and GHCR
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
