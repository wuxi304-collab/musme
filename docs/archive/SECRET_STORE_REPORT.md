# Plugin secrets and permissions — musme 1.0.3

What the plugin system kept before, what it keeps now, the audit that decided
what needed changing, and what was verified.

## 1. What was there

A plugin has a data directory of its own, in the listener's `%APPDATA%`, with
three files. An audit of the code that writes them found:

| File | Held | Condition before G4 |
| --- | --- | --- |
| `storage.json` | Whatever `host.storage.set` was given — in practice service tokens and sign-in cookies | Plain JSON, 0600 where the platform has mode bits |
| `settings.json` | The listener's plugin settings, which the request-header templates interpolate with `{setting:…}` and which can be an API key | Plain JSON, same |
| `granted.json` | Whether the listener allowed `host.spawn` | Plain JSON, not a secret |

The file was already written atomically (`.part` then rename) and the directory
was created private, so this was not a hole someone could read across accounts.
But a plaintext token is still readable by anything running as the listener, in
a backup, in a synced profile, or in a copy of the folder — exactly the case a
system store exists for.

Also checked, and **already sound**, with no change made:

* A plugin with no permissions gets `webapi.Options{}`, whose nil client means
  every `fetch` fails (`webapi.go:71-73` of moejs, `plugin.go:webOptions`).
  Network and process are opt-in in the manifest.
* `host.spawn` refuses unless the manifest names the program **and** the
  listener granted it (`host.go:spawn`); the grant is a separate `granted.json`
  the UI controls. A process cannot be started without both.
* Permissions are shown on the plugin page, and an update that asks for more
  than the version already installed is held up for the listener
  (`ui_plugins.go:pluginPermissions`, `plugin_install.go:asksForMore`).
* `host.openURL` refuses anything but http and https.
* An install is checked by compiling what was unpacked, refusing zip entries
  outside the folder and links, capping the archive and unpacked sizes, and
  moving the old plugin aside so that a failed rename puts it back
  (`install.go:unzip`, `Install`).
* `mygo` updates — the app's own, not plugins — are signed with the public key
  the build was given, by the framework (`vendor/.../mygo/updater.go`).

Two things were not sound:

* `useUpdater` installed the updater plugin unconditionally, even for a build
  with no `updates` block in `mygo.config.ts` — a check that can only end in
  `ErrUpdatesDisabled`, with no signature to verify anything against.
* `PluginsChecked` was written **before** the network requests, so a check
  that was still in flight, or quit halfway, was recorded as done for the day.

## 2. The store

`internal/secret` is the cross-platform interface, so no platform code reaches
the player or the plugins:

```go
type Store interface {
	Name() string
	Seal(plain []byte) ([]byte, error)
	Open(sealed []byte) ([]byte, error)
}
```

Windows has `dpapiStore`: `CryptProtectData` and `CryptUnprotectData` from
`crypt32.dll`, through `syscall`, no cgo and no new module — so the vendored
mygo audio patch does not have to be re-applied after a `go mod vendor`. It
passes `CRYPTPROTECT_UI_FORBIDDEN`, so no prompt can appear from a background
thread, and it fingerprints the blob with a string of musme's own, so another
program's blobs sealed by the same user are not opened as musme's.

Systems without a store keep `plainStore`, which returns the bytes as they are.
The envelope is written on every platform, with the store named in it:

```json
{"v":1,"store":"dpapi","data":"<base64 of the sealed bytes>"}
```

That has two uses: a file written by a store this build does not have is
refused by name instead of producing nonsense, and adding a keychain on macOS
or a Secret Service on Linux later is a change to one file and nothing above it.

## 3. How the files were moved across

`writeJSON` seals what is in `secretFiles` — `storage.json` and `settings.json`
— before the existing atomic write. `granted.json` stays plain: it is not a
secret, and the UI reads it.

`readSecretJSON` accepts either shape. `Load` seals a plaintext file as soon as
it reads it, so a token the old release left in the clear does not stay there
until the next `storage.set`. If the file cannot be opened — sealed by another
user, on another machine, or by a newer envelope — the plugin starts with
nothing in it and the file is left alone rather than replaced by an empty one;
the reason goes to the log.

No plugin API changed. A plugin calls `host.storage.get` and `host.setting` as
it always did, and gets the same value. Nothing about a manifest changed either.
The risk to a legitimate plugin is that it reads `storage.json` directly by
path from a helper it spawned — a plugin's data directory was never a
supported file format, but such a plugin would see the envelope instead of its
own JSON. The whole file is sealed rather than single named fields because the
host API treats storage as one map and plugins keep more than tokens in it.

## 4. Logs and the rest of the policy

`redact` collects the string values currently in the plugin's storage and
settings and replaces them with `***` in what the plugin writes with
`console.log` and in what a spawned program writes to stderr. Values shorter
than six characters are left alone: at that length a value is likelier to be
an ordinary word, and hiding it would redact the message rather than the
secret.

This hides what the plugin has kept; it cannot hide a token the plugin prints
before storing it. Nothing is sent anywhere by this: the logs stay local.

Two more guards were added where the audit found thin ice:

* `webOptions` now checks the scheme of every request, including redirects,
  even when the manifest asks for `*`. A plugin cannot use `fetch` to read a
  `file:` address and hand local music to a service; the broad permission is
  still only for web addresses.
* Installer requests must go to the host of the API this build uses, or to
  GitHub's own hosts, over https; the client's redirect check applies the same
  rule. When GitHub publishes an asset digest (`digest: sha256:…`), the
  downloaded bytes are hashed and compared before anything is unpacked. Source
  zipballs have no digest from GitHub, so for those the checks are the address,
  the size and the compile test — stated rather than dressed up as a checksum.

The updater plugin is now loaded only when `mygo.Updater.Enabled()` is true,
and `PluginsChecked` is written when the check finishes.

## 5. What was verified

`internal/secret` — on this Windows machine, with the real DPAPI call:

| Test | Result |
| --- | --- |
| `TestWindowsUsesDPAPI` — the store is `dpapi` | PASS |
| `TestSealRoundTrip` — sealed, opened, and the token is not in the file | PASS |
| `TestUnsealPlainJSON` — old plaintext is still read | PASS |
| `TestUnsealFromAnotherStore` — a blob from another store is refused | PASS |
| `TestUnsealNewerEnvelope` — a newer envelope is refused | PASS |
| `TestRedactorHidesSecrets` | PASS |

`internal/plugin`:

| Test | Result |
| --- | --- |
| `TestStorageSealedAtRest` — token not on disk, envelope names the store, reopened plugin reads it | PASS |
| `TestPlainStorageMigratedOnLoad` — plaintext written by the old release is sealed, value kept | PASS |
| `TestConsoleLogRedactsStoredSecrets` — the token is `***` in the log | PASS |
| `TestFetchCannotReadLocalFiles` — `*` still cannot read `file:` | PASS |
| `TestTrustedUpdateSources` — plain HTTP and other hosts refused; GitHub hosts accepted | PASS |
| `TestDownloadChecksPublishedDigest` — the right digest installs, a different one is refused | PASS |

`go test ./internal/... -count=1`: nine packages, all pass. `go vet ./internal/...`:
clean. The permission, spawn-grant, install and update tests that were there
before all still pass without changes.

## 6. What is not covered

* **macOS and Linux keep plain envelopes.** The interface is there, the store
  is not. A keychain backend would be a new build target to verify, not a
  claim to make here.
* **DPAPI does not roam.** Move the profile to another machine or re-create the
  Windows account and the tokens cannot be opened. The plugin starts signed
  out; a fresh sign-in is needed. That is how DPAPI works, and it is safer than
  a token that travels with the folder.
* **Redaction is of stored values only**, as in §4.
* **No GitHub-published checksum for a source zipball**, because GitHub does
  not publish one for it (`install.go:download`). R0-6 closes this by
  resolving the tag to an immutable commit and checking every delivered file
  against that commit's git tree blob SHAs. See `PLUGIN_SUPPLY_CHAIN_REPORT.md`.
* **Local tampering with an installed plugin is not detected.** The archive is
  checked at download time against GitHub's digest when it has one; nothing
  re-checks the installed folder on every start, since a plugin is free to
  keep generated files beside its code.
* **The app's own `settings.json` holds no secrets** and was left as JSON.
  Checked field by field; there is no token, password or cookie in it.

## 7. Verdicts

| Item | Verdict | Note |
| --- | --- | --- |
| Cross-platform `SecretStore` interface | PASS | `internal/secret.Store`; `dpapi` on Windows, `plain` elsewhere |
| Windows DPAPI with no cgo or new module | PASS | Real `CryptProtectData` round trip |
| Secure migration of plaintext credentials | PASS | Read either shape, seal on load, no plugin API change |
| Atomic writes | PASS | Pre-existing `.part` + rename, kept |
| Log redaction | PASS for stored values | A token printed before being stored is not hidden |
| Default least privilege | PASS | No permission means no network and no spawn; unchanged |
| No arbitrary external programs without the listener's grant | PASS | Manifest permission and `granted.json`, both required |
| No local audio upload | PASS | `fetch` refuses non-web schemes even under `*` |
| Update source and integrity | PASS | https/GitHub hosts and redirects, immutable commit, asset digest when published, git-tree blob verification for source zipballs |
| Update failure rollback | PASS | Pre-existing rename-out/in, exercised by install tests |
| Updater gated on a signed feed | PASS | `mygo.Updater.Enabled()` |
| Plugin check recorded when finished | PASS | `PluginsChecked` moved to completion |
| Existing legitimate plugins still work | PASS | All prior plugin and app tests pass unmodified |
