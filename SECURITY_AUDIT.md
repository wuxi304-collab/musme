# Security and License Audit — musme / MyGo Music Pro

**Status:** **PASS** for app license, plugin network gating, telemetry and local-audio upload; **FAIL** for plaintext credential storage; **PARTIAL** for dependency notices, updater capability and process execution; **NOT_TESTED** for dynamic runtime network behavior.

## 1. License

| Item | Finding | Status |
|---|---|---|
| Application license | `LICENSE:1-2` is GNU AFFERO GENERAL PUBLIC LICENSE v3, 19 Nov 2007 | **PASS** |
| Other license files | No `LICENSE*`, `COPYING*` or `NOTICE*` beyond the root file | **PASS** |
| Third-party notice | No in-repo `THIRD-PARTY.md` / `NOTICE` aggregating dependency licenses | **PARTIAL** |

Cached dependency licenses found in `C:\Users\wuxi3\go\pkg\mod`:

- `github.com/egoist/mygo@v0.9.0` — MIT.
- `moejs@v0.1.0-alpha.11` — Apache-2.0.
- `dhowden/tag` — BSD-style.
- `ebitengine/purego` — Apache-2.0.
- `hajimehoshi/go-mp3` — Apache-2.0.
- `jfreymuth/oggvorbis` — MIT.
- `tphakala/go-aac` — LGPL-2.1.
- `golang.org/x/image`, `golang.org/x/text`, `rsc.io/qr` — Go BSD-style.

Legal compatibility of `go-aac` LGPL-2.1 with AGPLv3 distribution is not resolved from source headers alone. **PARTIAL**.

## 2. Auto-update

- `mygo.config.ts:1-22` has no `updates` field. This confirms the baseline removal. **PASS**.
- mygo enables self-update only when `updates` and an updater key are configured (`mygo@v0.9.0/updater.go:44-46,99-136`).
- However, `internal/app/updates.go:26-32` still calls `mygo.Use(native.New(...))`, and `app.go:339` calls `a.useUpdater(...)` unconditionally.
- For builds from this config, the updater is inert because `Updater.Enabled()` is false. If config is later changed, the code path can become active.

Verdict: **PARTIAL**, severity Medium. Recommend either removing the updater registration from the fork or documenting it as intentionally dormant.

Separately, plugin releases are checked automatically (`app/plugin_install.go:340-345`, called from `sources.go:182`; network call to `api.github.com` via `plugin/install.go:75,219-259`). Installation still requires explicit user action (`plugin_install.go:632-654`). **PARTIAL**, severity Low.

## 3. Plugin permissions and process execution

- Network permission model: `internal/plugin/plugin.go:56-63`, `webOptions()` at `:492-508`; `*` permits any host. **PASS** with caveat.
- `host.openURL` (`internal/plugin/host.go:111-118`) rejects non-http(s) schemes. App binds it to `mygo.Shell.OpenExternal` (`app.go:236`). **PASS**.
- `host.spawn` (`host.go:335-358`) uses `exec.Command` without a shell, requires declared `process` permission and explicit listener grant, validates with `Programs.Allows` (`plugin.go:94-123`), sets `cmd.Dir` to the plugin directory, and kills children on plugin close. **PARTIAL**, severity Medium: a granted plugin can run arbitrary declared programs with user privileges.
- `gh auth token --hostname github.com` is invoked via `exec.CommandContext` (`plugin/install.go:135-165`), not a shell. **PASS**.
- Windows `hideConsole` only sets `CREATE_NO_WINDOW`/`HideWindow` (`plugin/console_windows.go:8-16`). **PASS**.

## 4. Filesystem writes

- Plugin settings/storage/granted files are written under a 0700 data dir with 0600 files and atomic rename (`plugin.go:256-258,302-316`). **PASS**.
- `removeDataDir` is confined with `filepath.IsLocal` (`host.go:145-152`). **PASS**.
- Archive installation bounds size/count and rejects path traversal/symlinks (`plugin/install.go:37-43,405-407,455-550`). **PASS**.
- App settings are 0600 in `PathUserData` (`app/settings.go:97-132`). **PASS**.

## 5. Credentials

**FAIL**, severity Medium.

- Plugin settings and storage are cleartext JSON: `plugin.go:256-258` reads them; `:179` and `:691` write them.
- UI masks passwords but the test comment states the truth: `app/ui_source_settings_test.go:358` — “Masked here; still stored as plain text.”
- No OS keychain or credential vault usage was found.

Mitigations:

- GitHub tokens are read from `GITHUB_TOKEN` / `GH_TOKEN` or `gh auth token`, held in memory, and sent only to `api.github.com` with a prefix check (`plugin/install.go:129,135-191`).
- Browser sign-in cookies use `mygo.NewEphemeralSession()` and are discarded with the window (`app/websignin.go:26-31,41,83-90`).
- Cross-host redirects strip credentials (`music/fetch.go:81-103`).

Recommendation: move new sensitive values into an OS credential store; add migration for existing plaintext plugin values; never add plaintext storage for new features.

## 6. Telemetry, transfers and local audio

- No telemetry, analytics, crash-reporting or metrics SDK strings were found. **PASS**.
- Outbound destinations are expected: GitHub API (`plugin/install.go:75`, `plugin/community.go:58-60`), speech model download from `www.modelscope.cn` then `huggingface.co` (`speech/model.go:42-51`), and hosts explicitly declared by plugins. **PARTIAL**, severity Low.
- Local audio is not uploaded. Transcription is local via sherpa-onnx (`app/captions.go:290-324`, `speech/speech.go:117-142`); UI text says “The audio is never uploaded” (`ui_captions.go:93`, `i18n/zh_cn.go:256`). **PASS**.
- No paid API was introduced. **PASS**.
- Runtime network traffic and actual plugin behavior were **NOT_TESTED**.

## 7. Redline confirmation for this work branch

| Requirement | Status |
|---|---|
| Default offline usable | **PASS** — local playback and lyric parsing require no network |
| No paid API | **PASS** |
| No local audio upload | **PASS** |
| No new sensitive credential stored in plaintext | **PASS** — no credential feature added |
| Music file modifications require diff preview/backup/audit/rollback | **PASS** — this branch made none |

## 1.0.3 follow-up (2026-11-26)

The **FAIL** for plaintext credentials above is now **PASS**: plugin
`storage.json` and `settings.json` are sealed with Windows DPAPI behind a
cross-platform `SecretStore`, old plaintext files are migrated at load,
writes stay atomic, stored values are redacted from plugin logs, and no
plugin API changed. The audit, the limits and the verdicts are in
`SECRET_STORE_REPORT.md`.

The **PARTIAL** updater and process-execution items are narrowed: the updater
plugin is loaded only when `mygo.Updater.Enabled()` says the build has a
signed feed; installer requests are restricted to https and GitHub hosts with
the same rule on redirects, and GitHub's asset digest is verified when it is
published. `spawn` still requires both a manifest permission and the
listener's grant. Source zipballs have no publisher digest, so R0-6 resolves
the tag to an immutable commit and verifies the delivered files against that
commit's git tree; see `PLUGIN_SUPPLY_CHAIN_REPORT.md`. Publisher signatures
remain **NOT_IMPLEMENTED**.

macOS and Linux keep plain envelopes — the interface is there, no keychain
backend was added or tested.
