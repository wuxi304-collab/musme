# Plugin Supply Chain Report

**Status: PASS** for plugin install/update source identity and content
integrity, including source zipballs. Publisher signatures are
**NOT_IMPLEMENTED** and are not claimed.

This report closes the R0 gate that was previously recorded as **PARTIAL**
("no digest for source zipballs"). The gap was real: GitHub generates source
zipballs on the fly and publishes no `digest` for them, so checking only the
URL and redirect chain could not prove the bytes matched the commit.

## 1. Trust chain now used

1. `ParseRepo` accepts only `owner/repo`, or a GitHub URL reduced to that form.
2. All API and archive requests are HTTPS and limited to the configured API
   host or GitHub's own hosts. Every redirect is checked with the same rule.
3. A release tag is resolved through GitHub's API to the commit it names now:
   `GET /repos/{repo}/commits/{tag}`. The zipball is downloaded from
   `/zipball/{commitSHA}`, never from the movable tag.
4. A repository with no release already used the default branch's commit SHA;
   that SHA is now carried in `Release.Commit` and stored in `.origin.json`.
5. After unpacking, each delivered file is hashed as a git blob
   (`sha1("blob <len>\0" + bytes)`) and compared with the blob SHA in GitHub's
   git tree for that commit:
   `GET /repos/{repo}/git/trees/{commitSHA}?recursive=1`.
6. Any file not in the commit tree, or whose bytes differ, aborts the install.
   The commit SHA is recorded with the installed plugin.

The git tree is a content-addressed manifest published by GitHub itself, so
this does not depend on plugin authors publishing a checksum. SHA-1 here is
git's object name, not a signature; the trust root is GitHub's API over HTTPS
plus the immutable commit SHA.

Release assets still use GitHub's published `sha256:` digest when available.
That path is unchanged.

## 2. Control matrix

| Control | Result | Evidence |
| --- | --- | --- |
| HTTPS-only source and redirect check | **PASS** | `trustedSource`; `TestTrustedSource` |
| GitHub host allowlist | **PASS** | `install.go` host switch; `TestTrustedSource` |
| Repository identity | **PASS** | `repoName` regex, `..` refusal; `TestParseRepo` |
| Immutable commit for source zipballs | **PASS** | tag resolved to SHA; zipball URL uses SHA; `TestInstallFromRelease` asserts the pin and stored commit |
| Asset SHA-256 when GitHub publishes one | **PASS** | `TestDownloadChecksPublishedDigest` |
| Source zipball content integrity | **PASS** | git tree/blob verification; `TestSourceArchiveRejectsChangedFile`, `TestSourceArchiveRejectsExtraFile` |
| Publisher signature | **NOT_IMPLEMENTED** | no signing key or trust root exists for third-party plugins |
| Download size bound | **PASS** | `maxArchive` = 1 GiB, checked while streaming |
| Unpacked size and file-count bounds | **PASS** | `maxUnpacked` = 2 GiB, `maxFiles` = 50000, per-file limit |
| Zip Slip | **PASS** | `filepath.IsLocal` on every entry |
| Symlinks | **PASS** | symlink entries and copied links are refused |
| Temporary-directory isolation | **PASS** | `.installing-*` beside plugins, dot-prefixed so discovery ignores it |
| Atomic replacement and rollback | **PASS** | `Pending.Install` renames old aside, restores it if the new rename fails |
| Permission increase re-authorization | **PASS** | `asksForMore` sends the pending update back to the confirmation UI |
| Execution before confirmation | **PASS** | download/check path compiles the plugin but does not run it; install needs explicit listener action |

## 3. Tests and live cross-check

Local tests:

```text
go test ./internal/plugin -count=1
ok musme/internal/plugin

go test ./... -count=1
all packages ok
```

The fake GitHub server in `install_test.go` now answers commit and tree
requests, and serves the git tree derived from the archive. The two new
negative tests prove that a changed file and an extra file are both refused
before installation.

Live cross-check (`r0-validation/github_tree_verification.json`):

```text
repo:       octocat/Hello-World
commit:     7fd1a60b01f91b314f59955a4e4d4e80d8edf11d
source:     git clone --depth 1 + codeload zip
tree blobs: 1
zip files:  1
matched:    1
mismatch:   []
extra:      []
verdict:    PASS
```

The GitHub REST API returned HTTP 403 for anonymous rate limiting during the
check, so the cross-check used the git protocol for the commit/tree objects
and `codeload.github.com` for the archive. The implementation itself uses the
REST tree endpoint; its request shape is covered by the local fake-server
tests. A live authenticated/private-repository update was **NOT_TESTED**.

## 4. Deliberate limits

- **Omitted files are allowed.** GitHub archives can honor `.gitattributes`
  `export-ignore`. Verification checks every delivered file against the tree,
  but does not require every tree blob to appear. A plugin cannot add or alter
  a file; it can ship fewer files.
- **Submodules are not verified.** Gitlinks are not blobs and source archives
  do not contain their contents.
- **Tags that move.** The tag is resolved to a commit when the update is
  fetched, and that commit is what is installed and recorded. The update
  button still compares the tag string, so a tag moved without a version
  change does not by itself trigger a new update prompt. This is conservative:
  it never installs an unverified moved tag.
- **No signature verification.** Signing plugin releases would need an author
  key distribution and revocation design that this project does not have. It
  is not represented as a passing gate.
- **No dynamic network test against a private repository.** The token path
  was tested with a fake GitHub server, not a live private repo.

## 5. Verdict for the release gate

| Gate | Before R0-6 | Now |
| --- | --- | --- |
| Update source and integrity | PARTIAL | **PASS** — HTTPS/host/redirect, immutable commit, asset digest, source tree verification |
| Audible playback | NOT_TESTED | NOT_TESTED |
| Device switching / hot-plug / sleep-wake | NOT_TESTED | NOT_TESTED |
| GPU utilisation | NOT_TESTED | NOT_TESTED |

No claim is made that third-party plugins are trustworthy; the claim is that
an update cannot silently deliver bytes that GitHub's commit tree does not
contain, and that a permission increase still asks the listener again.
