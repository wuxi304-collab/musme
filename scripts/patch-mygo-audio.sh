#!/bin/sh
# Re-applies musme's output device patch to the vendored MyGo audio package.
#
#   ./scripts/patch-mygo-audio.sh
#
# Run it after `go mod vendor`, which restores the package as upstream ships
# it and drops the patch. Nothing else does: the patch is committed inside
# vendor/, so a normal checkout and build already has it.
#
# The patch adds device selection to the Windows backend, which upstream has
# no API for: audio.Devices, audio.SetOutputDevice, audio.Output. It touches
# output_windows.go for the pinned open, the hot-plug check and the reported
# mix format, and adds device.go, device_windows.go and device_other.go. It
# also corrects the ID3 syncsafe size arithmetic in the FLAC and AAC decoders
# and makes the FLAC decoder stop at the sample count STREAMINFO declares.
#
# If this is ever forgotten, musme does not build: internal/player calls
# audio.Devices, so the compiler says "undefined: audio.Devices" rather than
# the app quietly going back to playing to the default output.
set -eu

here=$(dirname "$0")
src="$here/vendor-patches/mygo-audio"
dst="$here/../vendor/github.com/egoist/mygo/audio"

if [ ! -d "$dst" ]; then
	echo "patch-mygo-audio: $dst is not there; run go mod vendor first" >&2
	exit 1
fi

# The copies keep a .patch suffix so that Go does not try to build them
# here, where they are not part of the audio package.
for f in device.go device_windows.go device_other.go output_windows.go; do
	cp "$src/$f.patch" "$dst/$f"
	echo "patched $f"
done

# The decoder fixes live in subpackages, and use the same .patch suffix so
# that Go ignores the replay copies in scripts/.
for f in aac/aac.go flac/flac.go; do
	mkdir -p "$dst/$(dirname "$f")"
	cp "$src/$f.patch" "$dst/$f"
	echo "patched $f"
done

echo "done: go build ./... to check"
