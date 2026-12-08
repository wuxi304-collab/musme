// The configuration of the app, which `mygo dev` and `mygo build` evaluate with
// Bun, of the command running. The development app (`mygo dev`) opens links of a
// scheme of its own, for the installed app to keep mygo-music:// links.
//
// Signing comes from the environment, so that no one's identity is written
// here and a build without one still works:
//
// - MUSME_MACOS_SIGNING_IDENTITY, a Developer ID such as
//   "Developer ID Application: Name (TEAMID)", signs the macOS app and
//   notarizes its disk image with the keychain profile "notary". Unset, the
//   app is signed ad hoc and not notarized.
// - MUSME_UPDATER_PUBLIC_KEY, the contents of mygo-update.pub (`go tool mygo
//   keygen`), turns on signed updates from this repository's releases; the
//   private key, MYGO_UPDATER_PRIVATE_KEY, signs them. Unset, the app does
//   not update itself.
const env = process.env;
const signingIdentity = env.MUSME_MACOS_SIGNING_IDENTITY?.trim() || undefined;
const updaterPublicKey = env.MUSME_UPDATER_PUBLIC_KEY?.trim() || undefined;

export default ({ command }: { command: string }) => ({
  name: "musme",
  identifier: "app.musme.player",
  slug: "musme",
  version: "1.0.3-dev",
  out: "build",
  urlSchemes: [command === "dev" ? "musme-dev" : "musme"],
  macos: {
    icon: "icon/AppIcon.icon",
    minimumSystemVersion: "13.0",
    ...(signingIdentity
      ? { signingIdentity, notarize: { keychainProfile: "notary" } }
      : {}),
  },
  linux: {
    comment: "A music player for your files and more",
    categories: ["AudioVideo", "Audio", "Player"],
    webview: false,
  },
  ...(updaterPublicKey
    ? { updates: { github: "wuxi304-collab/musme", publicKey: updaterPublicKey } }
    : {}),
});
