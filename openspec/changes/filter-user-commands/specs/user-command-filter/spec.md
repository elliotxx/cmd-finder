## ADDED Requirements
### Requirement: 系统目录过滤

扫描时**SHALL**自动排除系统目录中的命令。

#### Scenario: 排除系统命令
- **WHEN** 扫描 `/usr/bin/ls` 命令
- **THEN** 该命令不应出现在命令列表中

#### Scenario: 排除系统/sbin目录
- **WHEN** 扫描 `/sbin/mount` 命令
- **THEN** 该命令不应出现在命令列表中

### Requirement: 用户目录识别

用户安装命令的常见目录**SHALL**被正确识别和保留。

#### Scenario: Homebrew 安装的命令
- **WHEN** 扫描 `/usr/local/bin/` 目录
- **THEN** 该目录中的命令应正常显示

#### Scenario: npx/cargo 安装的命令
- **WHEN** 扫描 `~/.local/bin/` 或 `~/.cargo/bin/` 目录
- **THEN** 该目录中的命令应正常显示

#### Scenario: macOS ARM Homebrew
- **WHEN** 扫描 `/opt/homebrew/bin/` 目录
- **THEN** 该目录中的命令应正常显示

### Requirement: 平台兼容

过滤逻辑**SHALL**根据操作系统调整。

#### Scenario: macOS 系统目录
- **WHEN** 操作系统是 macOS
- **THEN** 应排除 `/usr/bin`, `/bin`, `/usr/sbin`, `/sbin`

#### Scenario: Linux 系统目录
- **WHEN** 操作系统是 Linux
- **THEN** 应排除 `/usr/bin`, `/bin`, `/usr/sbin`, `/sbin`, `/usr/local/bin`
