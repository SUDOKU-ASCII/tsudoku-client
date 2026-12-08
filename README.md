# tsudoku client

The client of [tsudoku](https://github.com/SUDOKU-ASCII/tsudoku), for
macOS, Windows, Linux and Android: its nodes, its traffic and connections,
its rules and logs, the usage of the last day and month, and on desktops a
menu bar or tray panel. A native application, drawn with
[mygo](https://github.com/egoist/mygo), without a web view; English and
Chinese.

![The overview, connected](docs/quiet-light-Overview.png)

## Install

Releases have, for each version:

| | |
|---|---|
| macOS 12 and later | `tsudoku-*.dmg`, one app for Intel and Apple silicon |
| Windows 10 and later | `tsudoku-*-setup-*.exe`, x64 and Arm64 |
| Linux | `.deb`, `.rpm` and `.tar.gz`, x86-64 and Arm64 |
| Android 8.0 and later | `tsudoku-*.apk`, Arm64 |

The apps are not signed by a developer certificate yet. On macOS, the
first launch is blocked; allow it in System Settings, Privacy & Security,
"Open Anyway", or remove the quarantine:

```sh
xattr -dr com.apple.quarantine /Applications/tsudoku.app
```

On Windows, SmartScreen warns once: More info, Run anyway. On Linux, the
tray needs `libayatana-appindicator3-1`, which the packages depend on. On
Android, allow installing unknown apps when opening the `.apk`.

## Use

Add a node on the Nodes page, by opening or pasting a `tsudoku://` link (or
`sudoku://`, the same) or by hand, and connect. A node may be
**low-entropy**: its whole session, handshake included, goes in the
original sudoku's low-entropy layout, bytes of about 3 bits set, which
any tsudoku server of 2.0.0-rc06 or later takes without being told; links
say so with `low-entropy=true`. Traffic reaches the client in two ways, either or
both on desktops, and through the TUN on Android:

- **System proxy** (desktops): the system's proxy settings point at the
  client's SOCKS5 and HTTP proxy, port 1080 by default, while it is
  connected, and are put back after, even after a crash, at the next
  launch. Applications that ignore the settings bypass it.
- **TUN**: a virtual interface takes every application's traffic. On macOS
  and Linux the app asks for your password and gives it to `sudo` once; on
  Windows, UAC asks; on Android, `VpnService` asks once without root, and
  excludes the client's own sockets from the tunnel.

The mode, Rule, Global or Direct, is chosen in the window or the panel. In
Rule, nodes without rules of their own use the rules of the Rules page,
by default the lists of mainland China.

Settings also has the skin, a school of design in its own colors, light
and dark (Paper, Monochrome, Quiet, 国风, Kawaii and Swiss), the
proxy's port and whether other devices of the
network may use it, the TUN's stack, the DNS servers, the log level, and
mihomo's API for dashboards and scripts, off unless given an address.

## Security

- **DNS.** With the TUN, the client answers every query itself with a
  fake IP, so connections are routed by name, and the name is resolved
  where the connection goes: by the server, or over DNS over HTTPS if
  direct. No query leaves in the clear but for local names, which only the
  local network's servers know. Routes are strict on Linux and Windows; on
  macOS, the system's DNS points at the TUN while it is up, and is put back
  after; on Android, `VpnService` routes all traffic and DNS into the TUN.
  The names behind fake IPs are kept in memory only.
- **The password** is typed into the app, written to `sudo`'s standard
  input once, and cleared from memory. It is never stored, in a file or a
  keychain, nor passed in arguments or the environment.
- **The core**, which carries the traffic, is a separate program on
  desktops so only it runs as root for the TUN; it is given its token
  through a file only the user can read, and talks only to the app that
  started it. On Android it runs inside the app, over the file descriptor
  `VpnService` opens.
- **The API** refuses to listen beyond 127.0.0.1 without a secret.
- **Links** hold the node's private key. The app says so when it shares
  one, and copies it, as the API's secret, as concealed from clipboard
  managers.
- **Usage** is kept as totals per hour and per day, without hosts.

The nodes and settings are in `tsudoku/` under the user's configuration
directory: `~/Library/Application Support` on macOS, `%AppData%` on
Windows, `~/.config` on Linux, and the app's private files directory on
Android.

## Build

Go 1.27 or later, and access to the tsudoku module:

```sh
make test                         # gofmt, vet, mygo vet, tests
make app                          # every platform, into build/
make app PLATFORMS=darwin/arm64   # one
make app PLATFORMS=android/arm64  # Android .apk (needs Android SDK, NDK, Java 17)
```

`make app` builds the core for each desktop platform into `resources/`,
then the app with mygo, which ships the core beside it. Windows installers
need NSIS (`makensis`); without it, mygo builds the executable only.
Android builds need Java 17 and an Android SDK (`ANDROID_HOME`) with API 36
and an NDK.

A tag `v*` that matches the version in `mygo.json` builds the Windows,
Linux and Android apps in GitHub Actions into a draft release, with
SHA-256 sums; the sums wait for the macOS app, built on a Mac and
uploaded to the draft by hand, which publishes it once all are up:

```sh
make app PLATFORMS=darwin/universal
gh release upload v1.0.0-rc10 build/darwin-universal/*.dmg
```

The workflows
read the private tsudoku module with the secret `TSUDOKU_TOKEN`, a token
that can read its contents; if `ANDROID_KEYSTORE` (base64) and
`ANDROID_KEYSTORE_PASSWORD` (and optionally `ANDROID_KEY_ALIAS`, default
`tsudoku`, and `ANDROID_KEY_PASSWORD`) are set, the `.apk` is signed with
that upload key.

## License

GNU General Public License, version 3: see [LICENSE](LICENSE).
