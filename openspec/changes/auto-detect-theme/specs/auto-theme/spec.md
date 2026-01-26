## ADDED Requirements
### Requirement: 用户配置主题

用户**SHALL**通过配置文件设置主题偏好。

#### Scenario: 配置文件指定亮色主题
- **WHEN** `~/.cmdfinder/config.json` 包含 `"theme": "light"`
- **THEN** 应用应使用亮色主题

#### Scenario: 配置文件指定暗色主题
- **WHEN** `~/.cmdfinder/config.json` 包含 `"theme": "dark"`
- **THEN** 应用应使用暗色主题

#### Scenario: 配置文件使用自动检测
- **WHEN** `~/.cmdfinder/config.json` 包含 `"theme": "auto"`
- **THEN** 应用应自动检测终端主题

### Requirement: macOS 终端自动检测

在 macOS Terminal 或 iTerm2 中**SHALL**通过环境变量自动检测主题。

#### Scenario: 暗色终端
- **WHEN** `COLORFGBG` 环境变量以 "0" 结尾（如 "15;0"）
- **THEN** 自动检测结果为暗色主题

#### Scenario: 亮色终端
- **WHEN** `COLORFGBG` 环境变量以 "15" 结尾（如 "0;15"）
- **THEN** 自动检测结果为亮色主题

### Requirement: 主题持久化

用户手动切换的主题**SHALL**被记住。

#### Scenario: 手动切换后更新配置
- **WHEN** 用户按 Ctrl+T 切换主题
- **THEN** 应用应更新配置文件中的主题设置

#### Scenario: 使用配置文件主题
- **WHEN** 配置文件存在且主题设置为 "light" 或 "dark"
- **THEN** 应用应使用配置文件中的主题，忽略自动检测
