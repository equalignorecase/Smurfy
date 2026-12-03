# Smurfy

<p align="center">
  <strong>Riot Games account switcher</strong> for Windows<br/>
  VALORANT · League of Legends · Legends of Runeterra · Riot Client
</p>

<p align="center">
  <a href="README.md">English</a> · <a href="README.ru.md">Русский</a>
</p>

<p align="center">
  <a href="https://github.com/equalignorecase/Smurfy"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-equalignorecase%2FSmurfy-FF4655?logo=github&logoColor=white" /></a>
  <a href="https://github.com/equalignorecase/Smurfy/releases"><img alt="Releases" src="https://img.shields.io/badge/Download-Releases-2ea44f?logo=github&logoColor=white" /></a>
  <img alt="Platform" src="https://img.shields.io/badge/Windows-10%2F11-0078D4?logo=windows&logoColor=white" />
  <img alt="Stack" src="https://img.shields.io/badge/Wails_v3-Go_%2B_Svelte-red" />
  <img alt="License" src="https://img.shields.io/badge/License-GPL--3.0-blue" />
</p>

**Switch Riot accounts in a couple of clicks** — no passwords typed into Smurfy, no multi-platform clutter. Save the active Riot Client session, restore it later, and get back into VALORANT or League without re-entering credentials every time.

---

## Table of contents

- [Why Smurfy?](#why-smurfy)
- [Features](#features)
- [How it works](#how-it-works)
- [Installation](#installation)
- [Usage](#usage)
- [Command line](#command-line)
- [Build from source](#build-from-source)
- [Data & configuration](#data--configuration)
- [Disclaimer & safety](#disclaimer--safety)
- [Contributing](#contributing)
- [Credits](#credits)
- [License](#license)

---

## Why Smurfy?

Riot Client keeps **one** logged-in session at a time. If you juggle smurfs, alts, a coaching account, or a shared PC, that usually means signing out and typing passwords again.

Smurfy copies the session files Riot already stores on your machine into `%AppData%\V-Shift`, then puts the right set back when you pick an account. You stay in control of your credentials; the app only moves files you already have locally.

| | |
| --- | --- |
| **Passwords** | Never requested or stored by Smurfy |
| **Model** | Local session swap (save → restore) |
| **Focus** | Riot Games only (VALORANT, LoL, LoR, Riot Client) |
| **Stack** | [Wails v3](https://v3.wails.io/) + Go + Svelte |

---

## Features

- **One-click swap** — save the current Riot session; switch back instantly later
- **Riot-first UI** — opens on the Riot account list (no multi-platform home screen)
- **Game shortcuts** — pin VALORANT / League / LoR launches from the action bar
- **Themes & system tray** — keep the switcher nearby without cluttering the desktop
- **CLI tokens** — `r`, `riot`, or `riotgames` for shortcuts and scripts
- **Installed or portable** — installer (`Smurfy Setup.exe`) or a self-contained folder layout
- **Local-first data** — settings and saved sessions live under `%AppData%\V-Shift` by default

---

## How it works

```text
┌─────────────────┐     Save current      ┌──────────────────────┐
│  Riot Client    │ ───────────────────►  │  %AppData%\V-Shift   │
│  (active login) │                       │  (session snapshot)  │
└─────────────────┘                       └──────────────────────┘
         ▲                                          │
         │              Login / switch              │
         └──────────────────────────────────────────┘
```

1. Sign into Riot Client with the account you want to keep.
2. In Smurfy, choose **Save current** — the app snapshots the session files Riot uses.
3. When you need that account again, select it and **Login** — Smurfy restores those files and relaunches Riot Client.

Nothing is uploaded as part of a normal switch. Optional network features (updates, anonymous stats, crash reports) are controlled in settings; see [PRIVACY.md](PRIVACY.md).

---

## Automatic updates (GitHub Releases)

Smurfy checks **[equalignorecase/Smurfy](https://github.com/equalignorecase/Smurfy/releases)** for newer versions (startup + **Check for updates**). It does **not** use the old tcno.co / TCNOco Acc-Switcher update APIs.

### Tag / version scheme

1. Set `info.version` in [`build/config.yml`](build/config.yml) (semver, e.g. `5.0.1`).
2. Create an annotated git tag matching that version with a `v` prefix: **`v5.0.1`**.
3. Publish a GitHub Release for that tag (CI on `v*` tags, or `gh release create`).

The updater compares the running app version to the release tag (leading `v` stripped).

### Required release assets (Windows amd64)

| Asset | Purpose |
| --- | --- |
| **`Smurfy.exe`** | Portable binary the in-app updater downloads |
| **`SHA256SUMS`** | Checksums (line: `<sha256>  Smurfy.exe`) |
| **`Smurfy.exe.sig2`** | Optional Ed25519 signature (CI with `UPDATER_KEY`) |
| `Smurfy Setup.exe` / `Smurfy Installer.exe` | Manual installer for users |
| `Smurfy-Portable.zip` | Manual portable zip |

Without `Smurfy.exe` (+ checksums), Check for updates cannot install automatically even if a newer tag exists.

---

## Installation

### Setup installer (recommended)

1. Open [Releases](https://github.com/equalignorecase/Smurfy/releases) and download **`Smurfy Setup.exe`**  
   (after packaging locally it is typically produced at `dist\Smurfy Setup.exe`).
2. Run the installer. The WebView2 runtime is bootstrapped if it is missing.
3. Launch **Smurfy** from the Start Menu or desktop shortcut.

### Portable

1. Build or obtain `Smurfy.exe` (or download `Smurfy-Portable.zip` from packaging / Releases).
2. Ensure a sibling `V-Shift\` data folder next to the exe **before** the first run, **or** enable **Settings → Portable Mode**, **or** use the portable zip (it already includes that folder).
3. Run `Smurfy.exe` — no system-wide install required.

> **Tip:** Prefer the installer if you want Start Menu entries, uninstaller metadata, and a standard `%AppData%\V-Shift` data path.

---

## Usage

### GUI

1. Start Riot Client and sign in with the account you want to save.
2. Open Smurfy → **Save current**.
3. Later: select the account → **Login**. Riot Client reopens on that session.
4. Repeat for each account you use on this PC.

### Everyday tips

- Close or let Smurfy close Riot Client cleanly before a switch so session files are not locked.
- Give each saved account a clear display name so alts are easy to tell apart.

---

## Command line

Short platform codes for Riot:

```text
Smurfy.exe r
Smurfy.exe riot
Smurfy.exe riotgames
```

Examples:

```powershell
# Open the Riot flow
.\Smurfy.exe riot

# See the full flag set
.\Smurfy.exe --help
```

CLI behaviour mirrors the upstream switcher’s argument style; Riot is the supported platform surface in this fork.

---

## Build from source

### Prerequisites

| Tool | Notes |
| --- | --- |
| [Go](https://go.dev/dl/) | See `go.mod` (currently Go 1.26.x) |
| [Node.js](https://nodejs.org/) 20+ | Frontend toolchain |
| [pnpm](https://pnpm.io/) | `pnpm -C frontend install` |
| [Wails v3 CLI](https://v3.wails.io/) | `wails3` |
| [Task](https://taskfile.dev/) | `task` / `wails3 task` |
| [NSIS](https://nsis.sourceforge.io/) | Windows Setup installer only |

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

### Development

```powershell
pnpm -C frontend install
wails3 task dev
# or
task dev
```

### Production binary

```powershell
task build
# → bin\Smurfy.exe
```

### Windows Setup package

```powershell
task package
# → dist\Smurfy Setup.exe
```

Manual NSIS (after `task build`):

```powershell
mkdir dist -Force
makensis "-DARG_WAILS_AMD64_BINARY=$PWD\bin\Smurfy.exe" build\windows\nsis\project.nsi
# → dist\Smurfy Setup.exe
```

Product metadata:

- `build/config.yml` — `productName: Smurfy`, `productIdentifier: com.equalignorecase.smurfy`
- `build/windows/info.json` — Windows version resources


---

## Data & configuration

| Item | Location / note |
| --- | --- |
| App data (default) | `%AppData%\V-Shift` |
| Settings | `V-Shift.settings.json` (under the data folder) |
| Product id | `com.equalignorecase.smurfy` |
| Passwords | **Never stored** — Riot Client session files + a local ID marker only |
| Portable data | Beside `Smurfy.exe` when using a portable layout |

Privacy details (network, logs, optional stats): [PRIVACY.md](PRIVACY.md) · [PRIVACY.ru.md](PRIVACY.ru.md)

---

## Disclaimer & safety

Smurfy is an **account convenience tool**. It is not a cheat client, injector, rank booster, or anything that modifies game memory or network traffic for unfair advantage.

- Use it in line with [Riot’s Terms of Service](https://www.riotgames.com/en/terms-of-service).
- You are solely responsible for how you use this software on your accounts and devices.
- Trademarks (Riot, VALORANT, League of Legends, etc.) belong to their owners; this project is **not** affiliated with or endorsed by Riot Games.

Full text: [DISCLAIMER.md](DISCLAIMER.md) · [DISCLAIMER.ru.md](DISCLAIMER.ru.md)  
Third-party notices: [OPEN_SOURCE_LICENSES.txt](OPEN_SOURCE_LICENSES.txt)

---

## Contributing

Bug reports, ideas, and pull requests are welcome.

- Issues: [GitHub Issues](https://github.com/equalignorecase/Smurfy/issues)

Please keep changes focused, describe the problem clearly, and match existing project style.

---

## Credits

- **[Nanda070](https://github.com/Nanda070)** — V-Shift ([Nanda070/V-Shift](https://github.com/Nanda070/V-Shift))

---

## License

Distributed under the terms of the [GNU General Public License v3.0](LICENSE).  
Also see [OPEN_SOURCE_LICENSES.txt](OPEN_SOURCE_LICENSES.txt) for bundled dependency notices.

---

<p align="center">
  <a href="README.ru.md">Читать на русском →</a>
</p>
