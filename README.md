# Callback Sideloader

Drag-and-drop sideloader for the Commodore Callback 8020 (Sailfish OS). Feed it
an app, it puts it on the phone. One binary, no install, nothing to set up on
your PC - it talks to the phone over SSH by itself.

Handles four things:

- **.apk** - a normal Android app
- **.xapk / .apks / .apkm** - split app bundles (base + config splits), installed as a set
- **.apk + .obb** - an app plus its expansion file(s), dropped together
- **.rpm** - native Sailfish packages

## Downloads

Grab the build for your machine from the
[Releases page](https://github.com/darkuni/callback-sideloader/releases):

- `CallbackSideloader-windows-x64.exe` - Windows
- `CallbackSideloader-linux-x64` - Steam Deck / SteamOS and desktop Linux
- `CallbackSideloader-linux-arm64` - ARM Linux
- `CallbackSideloader-mac-x64` / `CallbackSideloader-mac-arm64` - macOS (Intel / Apple Silicon)

On Linux/Mac, mark it runnable once: `chmod +x CallbackSideloader-*`.

## Get the phone ready (once)

On the Callback:

1. Settings > Developer tools. Turn on **Developer Mode**.
2. Set a **developer password**. Write it down - it's the only password the tool needs.
3. Turn on **allow untrusted software** (that's just "apps not from the approved list" - it's your phone).

Then plug the phone into the PC with a USB cable and pick **Developer Mode** on
the phone's USB prompt. Over USB the phone is always at `192.168.2.15`, user
`defaultuser` - already filled in for you.

## Use it

1. Run the app. It opens in your browser.
2. Type your developer password, hit **Connect**.
3. Drag your `.apk` / `.xapk` / `.obb` / `.rpm` files onto the drop zone.
4. Hit **Install to phone** and watch the log.

That's it. OBB files land in the right expansion folder automatically, split
bundles install as one app, and RPMs go in through Sailfish's own package
manager.

## How it works

- Connects over SSH (built in - you do not need to turn on OpenSSH on Windows).
- APKs install through Sailfish's `apkd-install` as root, which gets past the
  session-bus privilege check you hit installing over SSH by hand.
- Split bundles go through an Android `pm install-create` / `install-write` /
  `install-commit` session inside the AppSupport container.
- OBB files are copied to `android_storage/Android/obb/<package>/` and
  group/permission-fixed so AppSupport can read them. The package name comes
  from the bundle manifest, the APK's manifest, or the standard
  `main.<version>.<package>.obb` filename.
- RPMs install with `pkcon install-local`.

## Use at your own risk

This pokes at a locked-down phone. It works today on the firmware I tested it
on. A Commodore firmware update could change how any of this behaves or stop it
working, and a factory reset wipes anything you sideloaded. Keep your own copies
of the APKs and OBBs you install. Nothing here stores your password - it is used
for the one SSH session and forgotten when you quit.

## Build it yourself

```
./build.sh
```

Pure Go, dependencies vendored, so it builds offline for all targets from any
one machine. Needs Go 1.24+.

---

MIT licensed. (c) 2026 MonroeWorld LLC.
