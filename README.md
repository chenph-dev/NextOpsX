<div align="center">

<img src="resources/icon.png" alt="NextOpsX" width="112" />

# NextOpsX

**One desktop ops workbench for hosts, databases, caches, search, and AI-assisted operations.**

Built on the MyGo native UI — a single Go codebase, no WebView required.

[![CI](https://img.shields.io/github/actions/workflow/status/chenph-dev/NextOpsX/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/chenph-dev/NextOpsX/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/chenph-dev/NextOpsX?style=flat-square&label=release)](https://github.com/chenph-dev/NextOpsX/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.27.3%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![Platforms](https://img.shields.io/badge/platform-Linux%20%7C%20Windows%20%7C%20macOS-4D4D4D?style=flat-square)](#requirements)
[![Native UI](https://img.shields.io/badge/UI-native%20%C2%B7%20no%20WebView-7C3AED?style=flat-square)](#why-nextopsx)
[![Download](https://img.shields.io/badge/download-latest%20release-2ea44f?style=flat-square&logo=github&logoColor=white)](https://github.com/chenph-dev/NextOpsX/releases/latest)
[![License](https://img.shields.io/github/license/chenph-dev/NextOpsX?style=flat-square)](LICENSE)

**English** · [简体中文](README_CN.md)

[Why NextOpsX](#why-nextopsx) · [Showcase](#showcase) · [Architecture](#architecture) · [Features](#features) · [Connections](#supported-connections) · [Quick start](#quick-start) · [Build](#build--package) · [Data & credentials](#data--credentials) · [Auto-update](#auto-update) · [Development](#development) · [Project layout](#project-layout)

</div>

---

## Why NextOpsX

| | |
| --- | --- |
| 🪟 **One workbench, not scattered tabs** | Assets, terminals, database consoles, and AI assistance share the same window and stay alive while you switch assets. |
| 🔒 **Local-first** | Assets, command history, and credentials are stored on your machine by default. Secrets are encrypted with AES-256-GCM. |
| 🛡️ **Controlled execution** | AI-suggested commands follow approval policies; model calls, tool calls, and commands are audited. |
| 🖥️ **Native desktop integration** | Native menu, tray, notifications, themes, UI scaling, and a Chinese/English interface. |

## Showcase

<div align="center">
  <a href="resources/screenshots/hero.png"><img src="resources/screenshots/hero.png" alt="NextOpsX workbench: asset tree, SSH terminal, and AI operations drawer" width="100%" /></a>
  <br/>
  <sub><strong>The workbench</strong> — asset tree, SSH terminal, SFTP, and AI operations share one persistent window.</sub>
</div>

<br/>

| | |
| :---: | :---: |
| <a href="resources/screenshots/terminal.png"><img src="resources/screenshots/terminal.png" alt="SSH terminal with multiple tabs and SFTP drawer" width="100%" /></a><br/><sub><strong>SSH terminal &amp; SFTP</strong> — multi-tab sessions with a side SFTP browser</sub> | <a href="resources/screenshots/database.png"><img src="resources/screenshots/database.png" alt="Database workbench with object tree, SQL editor, result grid, and AI drawer" width="100%" /></a><br/><sub><strong>Database workbench</strong> — object tree, SQL tabs, result grid, CSV export, SSH tunnels</sub> |
| <a href="resources/screenshots/ai-ops.png"><img src="resources/screenshots/ai-ops.png" alt="AI operations plan waiting for approval before execution" width="100%" /></a><br/><sub><strong>AI operations</strong> — plans and commands wait for approval before execution</sub> | <a href="resources/screenshots/sftp.png"><img src="resources/screenshots/sftp.png" alt="SFTP drawer and standalone online editor window" width="100%" /></a><br/><sub><strong>SFTP &amp; online editor</strong> — browse, transfer, and edit remote files in place</sub> |

<div align="center">
  <a href="resources/screenshots/settings-theme.png"><img src="resources/screenshots/settings-theme.png" alt="Settings: language, theme, UI scaling, and data directory" width="62%" /></a>
  <br/>
  <sub><strong>Settings</strong> — language, theme, UI scaling, and data directory</sub>
</div>

## Architecture

```mermaid
flowchart TB
    subgraph Desktop["Desktop shell · MyGo native UI"]
        Shell["ui/shell<br/>window, tabs, protocol routing"]
        Views["ui/views<br/>AI · DB · Redis · ES · SFTP · Hosts · Terminal · WinRM · Settings"]
        State["ui/state<br/>view models and actions"]
        Shared["ui/components · primitives · theme"]
        Shell --> Views --> State
        Shared -.-> Views
    end

    subgraph Services["Feature services"]
        Backend["service/backend<br/>composition root"]
        Connectors["hosts · terminal · sftp · rdp"]
        Data["db · redis · es"]
        Assistant["ai · skills · snippets"]
        Ops["audit · policy · history · settings"]
    end

    subgraph Core["Domain & storage"]
        Domain["domain<br/>connectors · executors · SFTP · skills"]
        Agent["agent<br/>sessions · models · tools · prompts"]
        Store["store<br/>SQLite · AES-256-GCM · migrations"]
    end

    State --> Backend
    Backend --> Connectors & Data & Assistant & Ops
    Connectors & Data & Assistant --> Domain
    Assistant --> Agent
    Domain & Ops & Agent --> Store
```

## Features

### 🗂️ Assets & connections

- Asset tree with folders and hosts: create, edit, move, rename, search, and test connections
- Protocol picker with per-protocol defaults and field schemas
- Windows assets can launch the system Remote Desktop client (from the Windows app)
- Restores the previous layout and selected asset after restart

### 💻 Terminal & files

- Multiple SSH terminal tabs — sessions stay alive while switching assets (`Ctrl`+`Tab` / `Ctrl`+`Shift`+`Tab`)
- SFTP drawer for browsing and transfer tasks, plus a **standalone online editor** with remote-change detection and overwrite confirmation
- Command history and favorites recorded from both the AI assistant and in-app execution:
  - merged, de-duplicated suggestions while typing (<kbd>↑</kbd> / <kbd>↓</kbd> to select, <kbd>Tab</kbd> to insert)
  - search, output inspection, re-run, and templates with `{{host}}`, `{{user}}`, and more

### 🗄️ Databases, caches & search

- **SQL workbench** for MySQL, PostgreSQL, SQLite, ClickHouse, and SQL Server: object tree, multiple SQL tabs, result grid, paging, and CSV export
- **Redis**: key space, key details, TTL, command console, and INFO
- **Elasticsearch**: indices, Query DSL, REST console, and cluster information
- Database and cache assets can connect through an **SSH tunnel**

### 🤖 AI operations

- Multiple model providers with streaming replies
- Command and plan approval; an approved plan can continue by executing ordinary commands
- Injects terminal output and database panel context into the assistant
- Conversation history and AI call audit
- **Skills**: install from ZIP, enable/disable, delete, and preview `SKILL.md`

> [!NOTE]
> Conversation context is sent to the configured model provider when you use the assistant.

### 🖥️ Desktop

- Approval policies, desktop notifications, native menu, and tray
- System / light / dark themes, UI scaling, and Chinese/English UI
- In-app updates from GitHub Releases

## Supported connections

| Protocol | Capabilities |
| --- | --- |
| **SSH** | Interactive terminal (multi-tab), SFTP, command execution, AI operations |
| **WinRM** | Command console, AI operations |
| **MySQL / PostgreSQL / ClickHouse / SQL Server** | SQL workbench, object tree, CSV export |
| **SQLite** | Local database workbench |
| **Redis** | Key browser, key details, TTL, command console, INFO |
| **Elasticsearch** | Index browser, Query DSL, REST console, cluster information |

## Requirements

- **Go 1.27.3 or newer**
- **Linux desktop**: GTK runtime; the tray also needs `libayatana-appindicator3` (without it, only the tray is unavailable)
- **Packaging**: Windows installers need NSIS (fetched automatically by `mygo build` on Windows); macOS signing and DMG packaging require macOS

## Quick start

Download a prebuilt package from [GitHub Releases](https://github.com/chenph-dev/NextOpsX/releases/latest), or run from source:

```bash
go run .
```

Hot reload during development:

```bash
go tool mygo dev
```

Build and verify:

```bash
go build ./...
go test ./...
go tool mygo vet .
```

## Build & package

```bash
go tool mygo build                    # current platform
go tool mygo build -platform linux/amd64,linux/arm64,windows/amd64,windows/arm64,darwin/arm64,darwin/amd64
```

Artifacts are written to `build/`:

| Platform | Artifacts |
| --- | --- |
| **Linux** | Executable, `.deb`, `.tar.gz`, standalone `install.sh`, and `.flatpak` bundles (x86_64 / aarch64) with `flatpak-release.json` |
| **Windows** | Executable and NSIS installer |
| **macOS** | `.app` and `.dmg` (signing and notarization require macOS) |
| **All** (with `updates`) | Signed update archives and one `update-<platform>.json` per build target |

## Data & credentials

By default, data is stored in a `nextopsx/` directory under the platform configuration directory:

| Platform | Path |
| --- | --- |
| **Linux** | `~/.config/nextopsx` |
| **Windows** | `%APPDATA%\nextopsx` |
| **macOS** | `~/Library/Application Support/nextopsx` |

The SQLite database is `nextopsx.db`.

- `NEXTOPSX_DATA_DIR` overrides the directory, for testing or portable deployments.
- Passwords and private keys are encrypted with **AES-256-GCM**. The master key is stored in the OS keyring when available, with a `master.key` file (mode `0600`) as fallback.

> [!WARNING]
> Back up the master key if you rely on the fallback file — losing it makes encrypted credentials unrecoverable.

## Auto-update

### Installing updates

Builds produced by `go tool mygo build` with `updates` configured can update themselves: open **Settings → About**, check for a new version, download it, and restart. The manifest is fetched from the latest GitHub release, the download is verified against the public key embedded in the build, and the app is replaced in place.

> [!NOTE]
> In-app updates need a writable installation directory. Versions installed by a system package manager (for example a `.deb` under `/opt`) are updated by that package manager instead, and the app reports that self-update is unavailable.

### Publishing a release

<details>
<summary><strong>Signing key, local publishing, and CI release flow</strong></summary>

The signing key pair is created by `mygo keygen`:

```text
<config-dir>/mygo/update-keys/mygo-update.key   # secret key; back it up offline, never commit it
<config-dir>/mygo/update-keys/mygo-update.pub   # public key; already configured in mygo.json
```

`<config-dir>` is the platform configuration directory used by MyGo; on Linux it is `~/.config`.

To publish from a local machine (`gh` logged in, or `GH_TOKEN`/`GITHUB_TOKEN` set):

```bash
MYGO_UPDATER_PRIVATE_KEY="$(cat ~/.config/mygo/update-keys/mygo-update.key)" \
  go tool mygo build -platform linux/amd64,linux/arm64,windows/amd64,windows/arm64,darwin/arm64,darwin/amd64 -upload
```

> [!CAUTION]
> Losing the secret key prevents installed users from receiving further updates; leaking it lets anyone publish updates they will accept.

**CI release flow**

1. Add the secret key to the repository: `gh secret set MYGO_UPDATER_PRIVATE_KEY < ~/.config/mygo/update-keys/mygo-update.key`
2. Update `version` in `mygo.json` and the matching section in `CHANGELOG.md`, then commit.
3. Tag and push: `git tag v0.2.0 && git push origin v0.2.0`
4. `.github/workflows/release.yml` checks that the tag matches `mygo.json`, builds the Linux and Windows targets on Ubuntu and the macOS targets on macOS, then uploads the artifacts to a draft release. Review it, then **publish it and mark it as the latest release**.
5. `.github/workflows/ci.yml` runs build, tests, and vet on pushes and pull requests.

Each update manifest is tied to one build target (for example `update-linux-amd64.json`), and its URL is compiled into the binary. Published architectures must match the manifests: a `darwin/universal` build needs `update-darwin-universal.json`, or it cannot check for updates. This repository publishes `darwin/arm64` and `darwin/amd64` separately.

</details>

## Development

<details>
<summary><strong>Optional SSH terminal test</strong></summary>

```bash
NEXTOPSX_SSH_TEST_HOST=<host> \
NEXTOPSX_SSH_TEST_USER=<user> \
NEXTOPSX_SSH_TEST_KEY=$HOME/.ssh/<key> \
go test -run TestSSHTerminal -v ./service/terminal
```

</details>

<details>
<summary><strong>Commit message hook</strong></summary>

The repository filters automated co-author trailers and generation notices from commit messages. Enable the hook once after cloning:

```bash
git config core.hooksPath .githooks
```

The hook lives in `.githooks/commit-msg`; ordinary commits are unaffected. Use `git commit --no-verify` when the original message must be kept.

</details>

## Project layout

<details>
<summary><strong>Repository structure</strong></summary>

```text
cmd/nextopsx       Composition root: window, menu, tray, icons
ui/shell           Window shell: composition root, tabs, theme application, protocol routing
ui/views/ai        AI operations panel
ui/views/db        Database workbench
ui/views/redis     Redis panel
ui/views/es        Elasticsearch panel
ui/views/sftp      SFTP drawer
ui/views/hosts     Asset tree, forms, welcome page
ui/views/terminal  Terminal completion and command history panel
ui/views/winrm     WinRM console
ui/views/settings  Settings sections
ui/state           UI state and actions (view model); no rendering or direct I/O
ui/components      Shared controls: status text, icon buttons, terminal output, result grid
ui/primitives/markdown  Native Markdown rendering
ui/primitives/ansi      ANSI SGR parsing
ui/primitives/text      Text truncation and live output tailing
ui/theme           Theme, UI scale and terminal palette
ui/assets          Embedded icons (icons/ UI glyphs, protocols/ protocol and brand icons)
i18n               zh-CN / en-US string catalogs
service/backend    Composition root for feature services
service/hosts      Assets, folders, connection tests
service/ai         AI sessions and providers
service/db         Database queries and schema
service/sftp       SFTP browsing and transfer tasks
service/skills     Operations skills
service/snippets   Command favorites
service/settings   UI settings
service/audit      AI call audit
service/policy     Approval policies
service/history    Command history
service/rdp        External RDP launcher
service/terminal   Interactive terminal adapter
service/executor   Connector executor resolution
domain             Connectors, executors, SFTP, skills
agent              AI sessions, models, tools, prompts
store              SQLite, encryption, migrations, domain stores
resources          Application icon sources
```

</details>

---

<div align="center">

[Releases](https://github.com/chenph-dev/NextOpsX/releases) · [Issues](https://github.com/chenph-dev/NextOpsX/issues) · [Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT License](LICENSE)

</div>
