# Releasing

Releases are built by [`.github/workflows/release.yml`](.github/workflows/release.yml). Installed apps update to a release once it's published.

## Cut a release

1. Make sure `musme/native-2.0` is clean and the tests pass:

   ```bash
   go test ./internal/... ./cmd/...
   ```

2. Add a section for the new version at the top of [`CHANGELOG.md`](CHANGELOG.md), in the same style as the ones below it, and add its compare link at the bottom. Leave out website and test-only changes.

3. Bump `version` in [`mygo.config.ts`](mygo.config.ts).

4. Commit with the bare version as the message, tag it, and push both:

   ```bash
   git commit -am "0.1.6"
   git tag v0.1.6
   git push origin musme/native-2.0 v0.1.6
   ```

   The tag must match the version in `mygo.config.ts`, or the workflow stops. You can also run the workflow by hand (`gh workflow run release.yml`) instead of pushing a tag. It then tags the version in `mygo.config.ts` itself.

5. Wait for the workflow (`gh run watch`). It creates a **draft** release, using the version's `CHANGELOG.md` section as the notes, and uploads the macOS, Windows and Linux builds, their installers, the update manifests and the deltas from earlier versions.

6. Check the draft's notes and assets, then publish it:

   ```bash
   gh release edit v0.1.6 --draft=false --latest
   ```

   Installed apps only pick up the update once it's published.

7. Deploy the website. Its download pages read the latest release when it's built, so they show the old version until it's deployed again:

   ```bash
   bun run deploy
   ```

   This runs `vite build && wrangler deploy` in `website/`, and needs Wrangler signed in to the Cloudflare account (`bunx wrangler login`).

## Signing secrets

Nothing in the repository names a signing identity or key: the workflow reads them from these repository secrets and variables, and builds without each one that is missing, with a warning, instead of failing.

| Name | Kind | Used for | Without it |
| --- | --- | --- | --- |
| `MACOS_CERTIFICATE`, `MACOS_CERTIFICATE_PASSWORD` | Secret | The Developer ID certificate (base64 `.p12`) that signs the macOS app | The app is signed ad hoc and not notarized |
| `MACOS_SIGNING_IDENTITY` | Secret | The certificate's identity, e.g. `Developer ID Application: Name (TEAMID)`, passed to `mygo.config.ts` as `MUSME_MACOS_SIGNING_IDENTITY` | Same as above |
| `APPLE_ID`, `APPLE_TEAM_ID`, `APPLE_APP_PASSWORD` | Secret | Notarizing the macOS disk images | The app is signed but not notarized |
| `MUSME_UPDATER_PUBLIC_KEY` | Variable | The contents of `mygo-update.pub` from `go tool mygo keygen`, built into the apps so they accept updates | The apps don't update themselves; the installers are uploaded to the draft release without update manifests |
| `MYGO_UPDATER_PRIVATE_KEY` | Secret | The matching `mygo-update.key`, which signs the updates | Same as above |

For a local build, set `MUSME_MACOS_SIGNING_IDENTITY` and `MUSME_UPDATER_PUBLIC_KEY` in the environment of `go tool mygo build`; unset, it builds an ad hoc signed app without updates.

## Podcast caption libraries

The sherpa-onnx libraries are released separately, as the `sherpa-onnx-<version>` prerelease, and only change when that version changes. See the README.
