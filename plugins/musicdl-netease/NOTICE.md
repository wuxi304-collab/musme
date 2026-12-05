# NetEase Cloud · music-dl

This plugin adapts [`music-lib`](https://github.com/guohuiyuan/music-lib) v1.1.2
to MusMe's JavaScript plugin API.

- `music-lib` is Copyright its contributors and licensed under AGPL-3.0.
- MusMe is licensed under AGPL-3.0.
- The helper and this adapter are distributed under the same license.
- The complete corresponding source is available in the MusMe repository under
  `cmd/musicdl-netease` and `plugins/musicdl-netease`.

The helper is a separate process. It receives an optional NetEase Cookie over
stdin; the cookie is never passed as a command-line argument or intentionally
written to logs. MusMe stores plugin settings through its encrypted settings
storage.

## Current scope

- Public song, album and playlist search (first provider page only).
- Album and playlist details.
- Recommended playlists when the upstream provider returns them.
- Lyrics through `music-lib`.
- Standard, higher and lossless quality requests, subject to account rights.
- Download through MusMe's existing stream support.

Not yet implemented: QR login, personal playlists, artist pages, charts,
suggestions, pagination, likes and automatic source switching.

NetEase availability, playback rights, quality and upstream API stability vary
by region, account and time. A provider failure is reported as an error rather
than as an empty search result.
