<h1 align="center">
  <img src="docs/readmelogo.png" alt="Sloth Clash" width="256" />
</h1>

<p align="center">
  <b>Clash Meta (Mihomo)</b> desktop client — <b>Wails · Go · React</b><br />
  Windows · macOS · Linux
</p>

<p align="center">
  <a href="./docs/README_ru.md">Русский</a> ·
  <a href="./docs/README_zh.md">简体中文</a>
  ·
  <a href="./Changelog.md">Changelog</a>
  ·
  <a href="https://t.me/nemux_dev">Telegram</a>
  ·
  <a href="#support-the-project">Support</a>
</p>

<p align="center">
  <img src="docs/preview.png" alt="Sloth Clash preview" width="900" />
</p>

---

## Overview

Sloth Clash is a **GPL-3.0** GUI around **Mihomo** (Clash Meta). This repository ships the **Wails** desktop shell (`apps/sloth-clash-desktop`). The Windows **system service / IPC** layer lives in a separate project: [sloth-clash-service-ipc](https://github.com/Nemu-x/sloth-clash-service-ipc) (release artifacts are consumed by `pnpm run prebuild`).

## Features (high level)

- Profiles, proxies, rules, and merge / script-style config workflows in the UI  
- Mihomo core integration (stable channel via prebuild)  
- **Desync**: YouTube, Discord and your own sites without a VPN, with a strategy picked for your network ([docs](docs/desync.md))  
- Current browser TLS fingerprints, Chrome 155 and Firefox 160, with a Compatibility switch ([docs](docs/fingerprints.md))  
- One-click **Proxy** / **TUN** traffic modes with a live connection-health status  
- Visual + YAML rule editor, live connections monitor with a list of failed connections, and a diagnostics/advanced panel  
- Signed, fail-closed **in-app updates** (Windows) with UAC-elevated installer hand-off  
- Windows service installer bundle + sidecar layout compatible with Wails packaging  
- Deep link scheme `slothclash://` (see `wails.json`)

## Screenshots

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/home.png" alt="Home — connect, mode, traffic, live status" /><br /><sub><b>Home</b> — connect, Rule/Global mode, Proxy/TUN traffic, live health & speed</sub></td>
    <td width="50%"><img src="docs/screenshots/profiles.png" alt="Profiles — subscriptions" /><br /><sub><b>Profiles</b> — import & manage subscriptions, usage, auto-update</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/proxies.png" alt="Proxies — selector and url-test groups" /><br /><sub><b>Proxies</b> — selector / url-test groups with latency and search</sub></td>
    <td width="50%"><img src="docs/screenshots/connections.png" alt="Connections — live traffic" /><br /><sub><b>Connections</b> — live per-process traffic, matched rule, up/down</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/rules.png" alt="Rules — routing table" /><br /><sub><b>Rules</b> — full routing table with type / policy filters</sub></td>
    <td width="50%"><img src="docs/screenshots/edit_rules.png" alt="Edit rules — visual and YAML" /><br /><sub><b>Edit rules</b> — visual builder + Advanced (YAML), subscription read-only base</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/advanced.png" alt="Advanced — diagnostics and tools" /><br /><sub><b>Advanced</b> — diagnostics, connectivity probes, recovery tools</sub></td>
    <td width="50%"><img src="docs/screenshots/settings.png" alt="Settings — runtime, updates, diagnostics" /><br /><sub><b>Settings</b> — theme, language, connection, updates & diagnostics</sub></td>
  </tr>
</table>

## Downloads

**Latest release — direct downloads** (always point to the newest version):

| Platform | Download |
| --- | --- |
| Windows (x64) | [SlothClash-windows-amd64-installer.exe](https://github.com/Nemu-x/SlothClash/releases/latest/download/SlothClash-windows-amd64-installer.exe) |
| Windows (ARM64) | [SlothClash-windows-arm64-installer.exe](https://github.com/Nemu-x/SlothClash/releases/latest/download/SlothClash-windows-arm64-installer.exe) |
| macOS (Apple Silicon) | [SlothClash-macOS-arm64.dmg](https://github.com/Nemu-x/SlothClash/releases/latest/download/SlothClash-macOS-arm64.dmg) |
| macOS (Intel) | [SlothClash-macOS-x64.dmg](https://github.com/Nemu-x/SlothClash/releases/latest/download/SlothClash-macOS-x64.dmg) |
| Linux (x64, AppImage) | [SlothClash-x86_64.AppImage](https://github.com/Nemu-x/SlothClash/releases/latest/download/SlothClash-x86_64.AppImage) |
| Linux (x64, deb) | [sloth-clash-linux-amd64.deb](https://github.com/Nemu-x/SlothClash/releases/latest/download/sloth-clash-linux-amd64.deb) |
| Linux (x64, rpm) | [sloth-clash-linux-amd64.rpm](https://github.com/Nemu-x/SlothClash/releases/latest/download/sloth-clash-linux-amd64.rpm) |
| Linux (x64, Arch) | [sloth-clash-linux-amd64.pkg.tar.zst](https://github.com/Nemu-x/SlothClash/releases/latest/download/sloth-clash-linux-amd64.pkg.tar.zst) |
| Linux (x64, tar.gz) | [sloth-clash-linux-amd64.tar.gz](https://github.com/Nemu-x/SlothClash/releases/latest/download/sloth-clash-linux-amd64.tar.gz) |
| Linux (ARM64, AppImage) | [SlothClash-aarch64.AppImage](https://github.com/Nemu-x/SlothClash/releases/latest/download/SlothClash-aarch64.AppImage) |
| Linux (ARM64, deb) | [sloth-clash-linux-arm64.deb](https://github.com/Nemu-x/SlothClash/releases/latest/download/sloth-clash-linux-arm64.deb) |
| Linux (ARM64, rpm) | [sloth-clash-linux-arm64.rpm](https://github.com/Nemu-x/SlothClash/releases/latest/download/sloth-clash-linux-arm64.rpm) |
| Linux (ARM64, Arch) | [sloth-clash-linux-arm64.pkg.tar.zst](https://github.com/Nemu-x/SlothClash/releases/latest/download/sloth-clash-linux-arm64.pkg.tar.zst) |
| Linux (ARM64, tar.gz) | [sloth-clash-linux-arm64.tar.gz](https://github.com/Nemu-x/SlothClash/releases/latest/download/sloth-clash-linux-arm64.tar.gz) |

> **Windows on ARM64:** the app itself is a native ARM64 program, but the mihomo core inside it is the x64 build and runs through the x64 emulation of Windows 11. Versions 1.0.0 and 1.1.0 are both built this way. A native core is planned for a later version.

Linux packages install a menu entry, the app icon, and the `slothclash://` link handler. The AppImage is self-contained (GTK and WebKitGTK bundled, runs on Ubuntu 22.04 and newer) and carries update information for AppImageUpdate; the tar.gz needs `webkit2gtk-4.1` + `gtk3` from your distro. TUN mode needs the helper service: Settings → **Install service** asks for authorisation via polkit (`pkexec`) and installs a systemd unit; without polkit the app shows the one-time `sudo` command to run instead.

All releases & changelog: [SlothClash releases](https://github.com/Nemu-x/SlothClash/releases). Verify integrity against [`SHA256SUMS`](https://github.com/Nemu-x/SlothClash/releases/latest/download/SHA256SUMS) (signed — [`SHA256SUMS.minisig`](https://github.com/Nemu-x/SlothClash/releases/latest/download/SHA256SUMS.minisig)).  
Service binaries used at build time: [sloth-clash-service-ipc releases](https://github.com/Nemu-x/sloth-clash-service-ipc/releases).

## Build (local)

Prerequisites: **Go 1.25+**, **Node 20+**, **pnpm**, Wails v2 (`go run github.com/wailsapp/wails/v2/cmd/wails@latest` works without a global install).

```bash
pnpm install
pnpm run desktop:resources   # mihomo sidecar, Sloth service exes, Windows icon → build/
pnpm run wails:dev           # or: pnpm run wails:build
```

`desktop:resources` writes under `apps/sloth-clash-desktop/build/` (ignored by git). On Windows, **`pnpm run icons:windows`** is included there and refreshes **`build/windows/icon.ico`** from `build/appicon.png` so installers / shortcuts pick up the right icon.

## CI

GitHub Actions: `.github/workflows/desktop-artifacts.yml` (Windows, Linux, macOS arm64 + Release) and `.github/workflows/desktop-artifacts-darwin-amd64.yml` (macOS Intel — same tag, adds zip to the same Release).

## Security

Sloth Clash ships **fail-closed, cryptographically verified updates**: the in-app updater verifies a **minisign (ed25519)** signature over `SHA256SUMS` against a public key embedded in the binary, then checks the installer's SHA-256 before launching — anything unsigned or tampered is refused (see [docs/UPDATES.md](./docs/UPDATES.md)). CI runs `govulncheck` + `pnpm audit` on every change, the mihomo core is pinned for reproducible builds, and the project is GPL-3.0 / fully auditable. The privileged helper that manages the core/TUN requires a one-time elevation to install, then runs without further prompts.

To report a vulnerability, see [SECURITY.md](./SECURITY.md) (use GitHub private vulnerability reporting — please don't open public issues for security bugs).

## Code signing policy

| <a href="https://signpath.org"><img src="https://avatars.githubusercontent.com/u/34448643?s=96" width="48" alt="SignPath" /></a> | Free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org). |
| --- | --- |

This applies to the Windows installers of releases after v0.12.0.

- Committers and reviewers: [Nemu-x](https://github.com/Nemu-x)
- Approvers: [Nemu-x](https://github.com/Nemu-x)
- [Full code signing policy](./docs/CODE_SIGNING.md) · [Privacy policy](./docs/PRIVACY.md)

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md).

## Support the project

Sloth Clash is free and **GPL-3.0**. If it's useful to you, a crypto donation helps keep development and releases going. Thank you! 🦥

| Asset | Address |
| --- | --- |
| **USDT** (TRC20) | `TPACN1kJRm2FnFF1cSqYtBnJwAmZ3qGMni` |
| **USDT** (Polygon / MATIC) | `0xD9333e859Fb74D885d22E27568589de61E4433b5` |
| **BTC** | `bc1qkkcgpqym967k2x73al6f7fpvkx52q4rzkut3we` |
| **ETH** | `0xD9333e859Fb74D885d22E27568589de61E4433b5` |

> Double-check the network before sending — wrong-network transfers are unrecoverable.

## Acknowledgements

- **Basis (upstream GUI this work descends from):** [clash-verge-rev](https://github.com/clash-verge-rev/clash-verge-rev) — Clash Verge Rev (Tauri); Sloth Clash reimplements the product direction with **Wails + Go** in this repo.
- **Proxy core (Clash Meta):** [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo).
- **Desktop shell:** [Wails](https://github.com/wailsapp/wails) — Go backend + web frontend in one binary.
- **Windows code signing:** free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org).

Also: [zzzgydi/clash-verge](https://github.com/zzzgydi/clash-verge) (original Clash Verge), and the wider Clash ecosystem.

## License

[GPL-3.0](./LICENSE)
