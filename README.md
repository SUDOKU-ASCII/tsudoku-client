# tsudoku desktop

The desktop client of [tsudoku](https://github.com/SUDOKU-ASCII/tsudoku),
for macOS, Windows and Linux: its nodes, its traffic and connections, its
rules and logs, the usage of the last day and month, and a menu bar or tray
panel. A native application, drawn with
[mygo](https://github.com/egoist/mygo), without a web view; English and
Chinese.

![The overview, connected](docs/overview.png)

## Install

Releases have, for each version:

| | |
|---|---|
| macOS 12 and later | `tsudoku-*.dmg`, one app for Intel and Apple silicon |
| Windows 10 and later | `tsudoku-*-setup-*.exe`, x64 and Arm64 |
| Linux | `.deb`, `.rpm` and `.tar.gz`, x86-64 and Arm64 |

The apps are not signed by a developer certificate yet. On macOS, the
first launch is blocked; allow it in System Settings, Privacy & Security,
"Open Anyway", or remove the quarantine:

```sh
xattr -dr com.apple.quarantine /Applications/tsudoku.app
```

On Windows, SmartScreen warns once: More info, Run anyway. On Linux, the
tray needs `libayatana-appindicator3-1`, which the packages depend on.

## Use

Add a node on the Nodes page, by pasting a `tsudoku://` link or by hand,
and connect. Traffic reaches the client in two ways, either or both:

- **System proxy**: the system's proxy settings point at the client's
  SOCKS5 and HTTP proxy, port 1080 by default, while it is connected, and
  are put back after, even after a crash, at the next launch. Applications
  that ignore the settings bypass it.
- **TUN**: a virtual interface takes every application's traffic. It needs
  administrator rights: on macOS and Linux the app asks for your password
  and gives it to `sudo` once; on Windows, UAC asks.

The mode, Rule, Global or Direct, is chosen in the window or the panel. In
Rule, nodes without rules of their own use the rules of the Rules page,
by default the lists of mainland China.

Settings also has the proxy's port and whether other devices of the
network may use it, the TUN's stack, the DNS servers, the log level, and
mihomo's API for dashboards and scripts, off unless given an address.

## Security

- **DNS.** With the TUN, the client answers every query itself with a
  fake IP, so connections are routed by name, and the name is resolved
  where the connection goes: by the server, or over DNS over HTTPS if
  direct. No query leaves in the clear but for local names, which only the
  local network's servers know. Routes are strict on Linux and Windows; on
  macOS, the system's DNS points at the TUN while it is up, and is put back
  after. The names behind fake IPs are kept in memory only.
- **The password** is typed into the app, written to `sudo`'s standard
  input once, and cleared from memory. It is never stored, in a file or a
  keychain, nor passed in arguments or the environment.
- **The core**, which carries the traffic and runs as root for the TUN, is
  a separate program. It is given its token through a file only the user
  can read, and talks only to the app that started it.
- **The API** refuses to listen beyond 127.0.0.1 without a secret.
- **Links** hold the node's private key. The app says so when it shares
  one, and copies it, as the API's secret, as concealed from clipboard
  managers.
- **Usage** is kept as totals per hour and per day, without hosts.

The nodes and settings are in `tsudoku/` under the user's configuration
directory: `~/Library/Application Support` on macOS, `%AppData%` on
Windows, `~/.config` on Linux.

## Build

Go 1.27 or later, and access to the tsudoku module:

```sh
make test                         # gofmt, vet, mygo vet, tests
make app                          # every platform, into build/
make app PLATFORMS=darwin/arm64   # one
```

`make app` builds the core for each platform into `resources/`, then the
app with mygo, which ships the core beside it. Windows installers need
NSIS (`makensis`); without it, mygo builds the executable only.

A tag `v*` that matches the version in `mygo.json` builds every platform
in GitHub Actions into a draft release, with SHA-256 sums. The workflows
read the private tsudoku module with the secret `TSUDOKU_TOKEN`, a token
that can read its contents.

## License

GNU General Public License, version 3: see [LICENSE](LICENSE).
