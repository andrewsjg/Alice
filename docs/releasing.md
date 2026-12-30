# Release cheat sheet

A release is made in two steps. GitHub builds the plain binaries when a
version tag is pushed; then a Mac adds the notarized `Alice.app`.

| | Plain binaries | Alice.app |
|---|---|---|
| For | macOS arm64, Windows and Linux amd64 and arm64 | macOS arm64, version 14 or later |
| Built by | GitHub Actions, with GoReleaser | `scripts/macos-release.sh`, on your Mac |
| Started by | pushing a `v*` tag | you, once the release exists |
| Notarized | no | yes |

Run everything from the repository's root. The examples use `v1.0.0`. A tag
such as `v1.0.0-rc1` makes a pre-release.

## Making a release

**1. Check** that `main` is what you want to release, committed and pushed:

```bash
git switch main && git pull && git status
```

Optionally, try the build without publishing anything (this empties
`dist/`):

```bash
goreleaser release --snapshot --clean
```

**2. Tag it.** This publishes the plain binaries as soon as they are built:

```bash
git tag -a v1.0.0 -m "Alice 1.0.0"
git push origin v1.0.0
```

**3. Wait for the workflow** (choose the run from the list):

```bash
gh run watch
```

**4. Build the Mac app without uploading it.** Notarization usually takes a
few minutes:

```bash
scripts/macos-release.sh -n v1.0.0
```

**5. Try it.** Unzip `dist/Alice_1.0.0_macos_arm64_app.zip`, open the app,
start a machine and press F11 to choose a disk.

**6. Upload** the zip you tried:

```bash
gh release upload v1.0.0 dist/Alice_1.0.0_macos_arm64_app.zip
```

To skip the trial, `scripts/macos-release.sh v1.0.0` does steps 4 and 6 in
one.

**7. Check the release.** It should have five archives, `checksums.txt` and
the app's zip (which `checksums.txt` doesn't cover):

```bash
gh release view v1.0.0
```

## gh commands

Workflow runs. `RUN` is the run's ID, from `gh run list`:

| To | Command |
|---|---|
| List the release runs | `gh run list --workflow release.yml` |
| Follow one | `gh run watch RUN` |
| See why one failed | `gh run view RUN --log-failed` |
| Run it again, from the same tag | `gh run rerun RUN` |
| Stop one | `gh run cancel RUN` |

Releases:

| To | Command |
|---|---|
| List them | `gh release list` |
| Show one | `gh release view v1.0.0` |
| Open it in the browser | `gh release view v1.0.0 --web` |
| Add a file | `gh release upload v1.0.0 FILE` |
| Replace a file | `gh release upload v1.0.0 FILE --clobber` |
| Remove a file | `gh release delete-asset v1.0.0 NAME` |
| Download the files | `gh release download v1.0.0 --dir FOLDER` |
| Change the notes | `gh release edit v1.0.0 --notes-file notes.md` |
| Hide it from the public | `gh release edit v1.0.0 --draft` |
| Show it again | `gh release edit v1.0.0 --draft=false` |

## When something goes wrong

**The workflow failed.** If it was a passing fault, run it again. If the
code or the workflow needs a fix, commit it and make a new tag: a re-run
always uses the tagged commit. If the failed run had already uploaded some
files, delete the release first and keep its tag, as GoReleaser won't
replace them:

```bash
gh release delete v1.0.0
```

**The release itself is bad.** Prefer a new version, as people may have the
old one. To withdraw it altogether, delete the release and its tag, here and
on GitHub. This can't be undone:

```bash
gh release delete v1.0.0 --cleanup-tag
git tag -d v1.0.0
```

**Apple turned the app down.** Find the submission's ID and read its log:

```bash
xcrun notarytool history --keychain-profile alice-notary
xcrun notarytool log ID --keychain-profile alice-notary
```

If Apple mentions an agreement, the Account Holder has to accept it at
<https://developer.apple.com/account>.

**The script says there is no Developer ID certificate.** The app it built
isn't notarized. See which certificates the Mac has:

```bash
security find-identity -v -p codesigning
```

## Setting up a Mac

Once for each Mac that builds the app:

1. Install Xcode (for Swift and notarytool), Go and `gh`, and sign in with
   `gh auth login`. GoReleaser is only needed for trial builds.
2. Import the "Developer ID Application" certificate with its private key,
   from the `.p12` backup. Only the Apple team's Account Holder can make a
   new one.
3. Save the notarization credentials, with an app-specific password from
   <https://account.apple.com>:

   ```bash
   xcrun notarytool store-credentials alice-notary --apple-id APPLE_ID --team-id TEAM_ID
   ```

Never commit the certificate, its password or the app-specific password.
