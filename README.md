<p align="center"><img src="docs/images/icon.png" width="128" alt="NetworkToolkit icon"></p>
<h1 align="center">NetworkToolkit</h1>

<p align="center"><strong>A network toolbox: MAC address, real speed, Tailscale and OpenVPN.</strong></p>

<p align="center">
  Clear switches for things that usually need a terminal.<br>
  It asks for the administrator password only when a change needs it.
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-blue.svg?style=flat-square"></a>
  <img alt="Go and Wails" src="https://img.shields.io/badge/Go%20%2B%20Wails-v2.17.1-00ADD8?style=flat-square">
  <img alt="Platforms" src="https://img.shields.io/badge/macOS%20%C2%B7%20Windows%20%C2%B7%20Linux-lightgrey?style=flat-square">
</p>

<p align="center">
  <a href="#features">Features</a> ·
  <a href="#under-the-hood">Under the hood</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#download">Download</a> ·
  <a href="#license">License</a>
</p>

<p align="center"><img src="docs/images/networktoolkit.jpg" width="100%" alt="Main window"></p>
<p align="center"><sub>The MAC address toolkit, with sample data.</sub></p>

## Features

| Toolkit | What it does |
|---|---|
| **MAC address** | Finds the real network adapters and gives them a valid random address, until restart or permanently, then checks that it really changed. *Restore* puts the factory address back. On Windows the change is always permanent. |
| **Speed** | Download and upload, once per second, read from the counters of the network adapter. Traffic comes from `speed.cloudflare.com`. |
| **Tailscale** (Linux) | Service, start at boot, connect and disconnect, devices of the network. |
| **OpenVPN** (Linux) | Finds the tunnels, switches them on and off, and shows the public IP before and after. |
| **Console** | Shows the result of every operation; the VPN toolkits show the exact command too. |
| **Look and language** | Light and dark theme; Italian, English and Spanish. |

## Under the hood

- **Go + [Wails](https://wails.io):** one native app that uses the system webview, with a TypeScript interface.
- **Never runs as administrator:** only a small helper gets the privileges, for a single operation, through the system dialog.
- **No bundled tools:** it uses what the system already has (`systemctl`, `tailscale`, `nmcli`, PowerShell).
- **Remembers the factory address:** it is saved before the first change, with a `.bak` copy.
- **Tested on three systems:** each machine runs vet, race tests, packaging and a real launch on the same source fingerprint before a release.
- **How it works** (in Italian): [docs/how-it-works.md](docs/how-it-works.md).

## Quick start

Needs Go 1.27.3 and Wails 2.17.1, plus Node.js with npm. On Linux also `libgtk-3-dev libwebkit2gtk-4.1-dev build-essential pkg-config`; on Windows use Git Bash.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
bash scripts/build.sh       # builds for the system it runs on
bash scripts/ci-locale.sh   # full local check of your own system
```

Build outputs go to `../build/`. The full manual (in Italian) is in [docs/MANUALE-IT.md](docs/MANUALE-IT.md).

## Download

Latest version: **[Releases](https://github.com/TrismegistoOpenSource/NetworkToolkit/releases/latest)**.

| System | File |
|---|---|
| macOS 13 or later (Apple Silicon) | `NetworkToolkit-AppleSilicon.zip` |
| macOS 13 or later (Intel) | `NetworkToolkit-Intel.zip` |
| Linux (x86_64) | `NetworkToolkit-Linux-x86_64.AppImage` (needs WebKitGTK 4.1) |
| Windows 10 and 11 | `NetworkToolkit-Windows.zip` (portable, needs WebView2) |

Verify every file before opening it: `shasum -a 256 <file>` (macOS and Linux) or `Get-FileHash <file>` (Windows), against `SHA256SUMS.txt`. That list is signed (`SHA256SUMS.txt.sig`).

**macOS, first start:** the app has no Apple Developer signature, so macOS puts it in quarantine. Move it to Applications, then run:

```bash
xattr -dr com.apple.quarantine /Applications/NetworkToolkit-AppleSilicon.app
```

**Linux:** the password dialog needs polkit (`pkexec`), present on almost every desktop.

## License

[MIT](LICENSE) © 2026 Trismegisto Open Source. Third-party components: [THIRD-PARTY-LICENSES.md](THIRD-PARTY-LICENSES.md); every license text is also inside the app (click the version number). Contributions: [CONTRIBUTING.md](CONTRIBUTING.md). Security: [SECURITY.md](SECURITY.md).
