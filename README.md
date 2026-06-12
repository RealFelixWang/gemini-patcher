# Gemini Patcher

[English](#what-it-does) | [中文](#功能说明)

A cross-platform TUI tool to enable Chrome's built-in Gemini AI features for non-US users.

一个跨平台的 TUI 工具，用于为非美国用户启用 Chrome 内置的 Gemini AI 功能。

## What It Does

Enables Chrome's Gemini AI features by patching the `Local State` configuration file:

- **Enable Gemini** — Patches `is_glic_eligible`, `variations_country`, and `variations_permanent_consistency_country`
- **Auto Backup** — Creates timestamped backups before each patch (keeps last 5)
- **Restore** — One-click restore from any backup
- **Status Detection** — Checks Chrome running state and Gemini status

## 功能说明

通过修补 Chrome 的 `Local State` 配置文件来启用 Gemini AI 功能：

- **启用 Gemini** — 修改 `is_glic_eligible`、`variations_country` 和 `variations_permanent_consistency_country`
- **自动备份** — 每次修改前创建带时间戳的备份（保留最近 5 个）
- **一键恢复** — 从任意备份恢复
- **状态检测** — 自动检测 Chrome 运行状态和 Gemini 启用状态

## Installation

### Download from GitHub Releases

Download the latest binary for your platform from [Releases](https://github.com/RealFelixWang/gemini-patcher/releases).

### Build from source

```bash
git clone https://github.com/RealFelixWang/gemini-patcher.git
cd gemini-patcher
go build -o gemini-patcher
```

### 安装

从 [Releases](https://github.com/RealFelixWang/gemini-patcher/releases) 下载对应平台的二进制文件。

或从源码构建：

```bash
git clone https://github.com/RealFelixWang/gemini-patcher.git
cd gemini-patcher
go build -o gemini-patcher
```

## Usage

```bash
./gemini-patcher
```

The TUI will guide you through:

1. Checking Chrome status (must be closed)
2. Creating a backup
3. Patching the config
4. Verifying the result

### 使用方法

```bash
./gemini-patcher
```

TUI 界面将引导你：

1. 检查 Chrome 状态（需先关闭）
2. 创建备份
3. 修改配置
4. 验证结果

## Supported Platforms

| Platform | Chrome Config Path |
|----------|-------------------|
| macOS | `~/Library/Application Support/Google/Chrome/Local State` |
| Linux | `~/.config/google-chrome/Local State` |
| Windows | `%LOCALAPPDATA%\Google\Chrome\User Data\Local State` |

## Safety

- Creates backup before any modification
- Only modifies local Chrome settings
- No data uploaded, no network access
- Easily reversible

## 安全说明

- 修改前自动创建备份
- 仅修改本地 Chrome 配置
- 无数据上传，无网络访问
- 可轻松恢复

## Backup Location

Backups are stored at:

- macOS/Linux: `~/.gemini-patcher/backups/`
- Windows: `%USERPROFILE%\.gemini-patcher\backups\`

Maximum 5 backups are kept (oldest auto-deleted).

## 备份位置

备份存储在：

- macOS/Linux: `~/.gemini-patcher/backups/`
- Windows: `%USERPROFILE%\.gemini-patcher\backups\`

最多保留 5 个备份（最旧的自动删除）。

## License

[MIT](LICENSE)
