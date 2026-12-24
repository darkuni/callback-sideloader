# Callback Sideloader

> **Deprecated - replaced by [Callback Command Center](https://github.com/darkuni/Callback-Command-Center).** That one app does everything this one does, plus the front screen editor, LED brightness, USB headphones and Sailfish gestures, all from one connection. This repo is no longer developed. The app still works and what it put on your phone carries over, but new features land only in Command Center.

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
- `CallbackSideloader-mac-universal.dmg` - Mac, macOS 11 or later. One app that runs natively on both Apple silicon and Intel Macs.

On Linux, mark it runnable once: `chmod +x CallbackSideloader-linux-*`.

### Mac: first run

macOS asks for two approvals the first time, because the app is not signed with an Apple certificate.

1. Open the `.dmg`, drag the app to Applications, and open it from there. macOS blocks it.
2. Go to **System Settings > Privacy & Security**, scroll down, and choose **Open Anyway**.
3. If macOS asks to let the app find devices on your local network, choose **Allow**. Without it, the app cannot reach the phone.

If you closed the page by accident, click the app in the Dock to bring it back.

## Get the phone ready (once)

On the Callback:

1. Settings > Developer tools. Turn on **Developer Mode**.
2. Set a **developer password**. Write it down - it's the only password the tool needs.
3. Turn on **allow untrusted software** (that's just "apps not from the approved list" - it's your phone).

Then plug the phone into the PC with a USB cable and pick **Developer Mode** on
the phone's USB prompt. Over USB the phone is always at `192.168.2.15`, user
`defaultuser` - already filled in for you.

**On a Mac, use Wi-Fi, not USB.** macOS does not bring up the Callback's USB
network interface the way Windows and Linux do, so `192.168.2.15` is unreachable
over the cable on a Mac. Instead: put the Mac and phone on the same Wi-Fi, turn
on SSH access over WLAN in the phone's Developer tools, and type the **WLAN IP
address** it shows there (something like `192.168.1.x`) into the Phone IP field
in place of `192.168.2.15`. Everything else is identical. (This Wi-Fi route
works from Windows and Linux too, if you ever prefer it over the cable.)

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
./build.sh       # Windows and Linux, from any machine
./build-mac.sh   # the Mac app, on a Mac with Xcode's command line tools
```

Dependencies are vendored, so it builds offline. Needs Go 1.24+.

---

MIT licensed. (c) 2026 MonroeWorld LLC.