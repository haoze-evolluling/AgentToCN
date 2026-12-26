# AgentToCN

Google Antigravity、Capy、Claude Desktop 与 Claude Code 简体中文汉化工具（0.1.0），基于 Go 与 [MyGo](https://github.com/egoist/mygo) 原生 UI 构建的 Windows 桌面应用。提供图形界面与命令行两种用法，可自动探测并备份官方原版核心文件、安装或更新简体中文补丁、一键还原英文原版、清理临时缓存并启动目标应用。

> 本项目为第三方社区工具，与 Google、Scrapybara、Anthropic 均无关联。汉化通过修改本机目标应用安装目录下的核心文件实现：Antigravity 与 Capy 修改 `resources/app.asar`（Capy 还会修改 `resources/renderer` 下的渲染层入口与搜索脚本）；Claude Desktop 修改 `resources/app.asar`、`resources/ion-dist`（或 `ion-dist.asar`）、语言资源与用户语言配置，并同步 `Claude.exe` 完整性哈希、修补 `cowork-svc.exe` 签名校验分支；Claude Code 修改 `~/.claude` 下的插件与 `settings.json`，并在 npm 版中改写 `cli.js`。操作前请自行评估风险并保留官方安装包。

![应用预览](docs/app-preview.png)

## 功能特性

- **四目标应用支持**：可在侧边栏切换汉化目标——Google Antigravity、Capy 桌面版、Claude Desktop 或 Claude Code CLI，切换后自动重新探测对应核心文件并持久化选择。
- **自动定位核心文件**：
  - Antigravity 默认探测 `%LOCALAPPDATA%\Programs\antigravity\resources\app.asar`、`%ProgramFiles%\Antigravity\resources\app.asar` 等路径。
  - Capy 默认探测 `%LOCALAPPDATA%\Programs\Capy\resources\app.asar`、`%ProgramFiles%\Capy\resources\app.asar` 等路径。
  - Claude Desktop 默认探测 `%LOCALAPPDATA%\AnthropicClaude\app-*\resources\app.asar`（Squirrel 安装）、Scoop 目录、MSIX/商店版与常见安装目录，也支持通过 `CLAUDE_PATH` 或 `CLAUDE_ZH_CUSTOM_PATH` 指定安装目录或 `app.asar`。
  - Claude Code 默认探测 npm 版 `%APPDATA%\npm\node_modules\@anthropic-ai\claude-code\cli.js` 与原生版 `%USERPROFILE%\.local\bin\claude.exe`、`%LOCALAPPDATA%\Programs\claude\claude.exe`，也支持通过 `ZH_CN_REAL_CLAUDE` 指定核心文件。
  - 所有目标均可在界面中手动浏览选择核心文件。
- **可逆汉化**：首次安装时自动保留原版备份；Antigravity 与 Capy 使用同目录 `app.asar.backup`，Claude Desktop 使用 `resources/.zh-cn-backups/<时间戳>/` 备份集，Claude Code 使用 `cli.js.zh-cn-backup`、`settings.json.zh-cn-backup.<时间戳>` 与插件目录记录。随时可从备份还原为官方英文原版。
- **多引擎汉化**：
  - Antigravity：向 Web UI 注入运行时汉化引擎（词典精确匹配、动态规则与上下文安全沙箱），同时修补主进程原生菜单、右键菜单、系统托盘与系统弹窗。修补 `dist/preload.js`、`menu.js`、`tray.js`、`ipcHandlers.js`、`main.js`、`updater.js`、`wsl.js`、`provisionSplash.js` 与 IDE 安装向导，汉化词库主要来源于开源项目 [antigravity-cn-community/Antigravity-Chinese-Localization](https://github.com/antigravity-cn-community/Antigravity-Chinese-Localization)（MIT 协议）。
  - Capy：采用开源项目 [NJjojoj/capy-zh](https://github.com/NJjojoj/capy-zh) 的运行时脚本与词库，注入 `resources/renderer/_shell.html` 与 `resources/renderer/capy-zh/capy-zh.js`，并为 `assets/index-*.js` 启用中文设置搜索，同时修补 `out/main/main.js` 的原生菜单、托盘与系统弹窗。
  - Claude Desktop：复制并安装开源项目 [javaht/claude-desktop-zh-cn](https://github.com/javaht/claude-desktop-zh-cn) 的 zh-CN 资源，合并前端语言包与硬编码词库、注入反向还原层与动态补译层、汉化斜杠命令菜单与语言显示名、添加运行时本地化覆盖层，并修补 `app.asar` 主进程菜单词库、`index.html`/`frame-shell.html` 默认语言与用户 `config.json` 的 `locale`。
  - Claude Code：复制并安装开源项目 [taekchef/claude-code-zh-cn](https://github.com/taekchef/claude-code-zh-cn) 的中文插件、翻译词库与设置覆盖，写入独立 Hook 与中文回复设置；对 npm 版 `cli.js` 移植上游 `patch-cli.js` 翻译引擎，修补硬编码界面文案、模板字面量与结构化补丁，并在写入前执行语法校验。
- **保护 AI 输出与用户输入**：Antigravity 按 DOM 上下文分三级处理——明确的 UI 控件完整翻译，未知区域仅允许词典精确匹配与强锚定系统规则，AI 输出、思考链、代码、终端与输入框绝对跳过；Capy 的 capy-zh 引擎会跳过 `code`、`pre`、`textarea`、`input`、`contenteditable`、`.xterm`、`.cm-editor`、`.monaco-editor`、`.font-mono` 以及 `bubble-body`、`user-message`、`captain-message` 等消息正文容器；Claude Desktop 的硬编码替换会跳过结构上下文、属性键与查找操作数，并保护 `defaultMessage` 等运行时文案；Claude Code 的 `cli.js` 补丁仅替换字符串/模板字面量中的界面文案，跳过受保护字面量，语法校验失败时保持原文件不变。
- **进程冲突处理**：检测到目标应用正在运行时，图形界面会弹出确认框，可取消或关闭对应进程（Antigravity 为 `Antigravity.exe` 与 `language_server.exe`，Capy 为 `Capy.exe`，Claude Desktop 为 `Claude.exe` 与 `cowork-svc.exe`）后继续；命令行需显式传入 `-force-close`。Claude Code 不检查进程。
- **缓存清理**：仅清理目标应用的 `Cache`、`Code Cache`、`GPUCache`、`DawnGraphiteCache`、`DawnWebGPUCache`、`GrShaderCache`、`ShaderCache`、`blob_storage` 等临时目录，不影响用户配置与账号；Claude Code 清理 `%LOCALAPPDATA%\claude-cli-nodejs` 与 `%TEMP%\claude-zh-cn` 下的临时缓存。
- **原生桌面界面**：Material Design 3 风格，支持跟随系统 / 浅色 / 深色主题、Mica 云母背景与系统窗口控制按钮，侧边栏提供目标应用切换，主界面提供状态卡片、目标路径管理、运行日志（复制/清空）与主题/目标持久化。
- **命令行模式**：支持脚本化执行安装、还原、清理缓存与启动，可通过 `-target` 指定 `antigravity`、`capy`、`claude-desktop` 或 `claude-code`。

## 系统要求

- Windows 10 / 11（默认构建 windows/amd64，支持构建 windows/arm64）
- 已安装以下任一目标应用：
  - Google Antigravity 桌面版（Electron，核心文件 `resources/app.asar`）
  - Capy 桌面版（Electron，核心文件 `resources/app.asar` 与 `resources/renderer`）
  - Claude Desktop（Electron，核心文件 `resources/app.asar` 与 `resources/ion-dist` 或 `resources/ion-dist.asar`）
  - Claude Code CLI（npm 版 `cli.js` 或原生版 `claude.exe`；原生版仅安装插件与设置）

构建环境额外需要：

- Go 1.27.3 或更高版本（`go.mod` 通过 `tool` 指令固定使用 MyGo `v1.0.0-beta.13`，无需单独安装 `mygo`）
- Node.js（可选）：用于从模块组装 `patches/preload.js` 及运行汉化引擎测试；缺失时构建脚本会回退使用仓库中已提交的 `patches/preload.js`
- NSIS `makensis`（可选）：仅在需要生成 Windows 安装包时使用

## 使用方法

### 图形界面

直接运行 `AgentToCN.exe`，程序启动后会自动探测当前目标的核心文件并展示汉化状态、核心文件与运行状态：

1. 在侧边栏“目标应用”区域选择要汉化的应用（Antigravity、Capy、Claude Desktop 或 Claude Code），程序会自动重新探测对应核心文件。
2. 确认“目标路径”指向正确的核心文件（`app.asar` 或 Claude Code 的 `cli.js`），必要时点击“浏览”手动选择。
3. 点击“安装汉化”（已汉化时显示“更新汉化”）写入简体中文补丁。
4. 点击“还原英文原版”从备份恢复官方文件。
5. 点击“启动 Antigravity / 启动 Capy / 启动 Claude Desktop / 启动 Claude Code”运行目标应用；“清理缓存”清理渲染与编译临时目录；“刷新检测”重新检测路径、备份与进程状态。
6. 在“设置”页切换“跟随系统 / 浅色模式 / 深色模式”，主题与目标应用选择保存在用户数据目录的 `settings.json` 中。

若目标应用正在运行，安装或还原前会弹出确认框：选择“关闭程序并继续”会先结束对应进程（Antigravity 为 `Antigravity.exe` 与 `language_server.exe`，Capy 为 `Capy.exe`，Claude Desktop 为 `Claude.exe` 与 `cowork-svc.exe`）；选择“取消”、按 `Esc` 或点击弹窗外部则放弃本次操作并记录日志。

### 命令行

```powershell
AgentToCN.exe -apply                          # 安装或更新 Antigravity 汉化补丁
AgentToCN.exe -restore                        # 从备份还原英文原版
AgentToCN.exe -clean-cache                    # 清理应用临时缓存
AgentToCN.exe -launch                         # 启动 Antigravity
AgentToCN.exe -target capy -apply             # 安装或更新 Capy 汉化补丁
AgentToCN.exe -target capy -restore           # 还原 Capy 英文原版
AgentToCN.exe -target capy -launch            # 启动 Capy
AgentToCN.exe -target claude-desktop -apply   # 安装或更新 Claude Desktop 汉化补丁
AgentToCN.exe -target claude-desktop -restore # 还原 Claude Desktop 英文原版
AgentToCN.exe -target claude-code -apply      # 安装或更新 Claude Code 汉化补丁
AgentToCN.exe -target claude-code -restore    # 还原 Claude Code 英文原版
AgentToCN.exe -target claude-code -launch     # 启动 Claude Code
AgentToCN.exe -path "D:\Apps\Antigravity\resources\app.asar" -apply
AgentToCN.exe -target claude-code -path "C:\Users\me\AppData\Roaming\npm\node_modules\@anthropic-ai\claude-code\cli.js" -apply
AgentToCN.exe -apply -force-close             # 客户端正在运行时自动关闭后继续
AgentToCN.exe -help                           # 显示帮助信息
```

| 参数 | 说明 |
| --- | --- |
| `-apply` | 安装汉化补丁 |
| `-restore` | 还原英文原版 |
| `-clean-cache` | 清理应用缓存 |
| `-launch` | 启动目标应用 |
| `-target <app>` | 目标应用：`antigravity`（默认）、`capy`、`claude-desktop` 或 `claude-code` |
| `-path <path>` | 指定核心文件路径（`app.asar` 或 Claude Code 的 `cli.js`/`claude.exe`），省略时自动探测；仅配合动作参数生效 |
| `-force-close` | 检测到目标应用正在运行时自动关闭进程，而不是报错退出 |
| `-help` | 显示帮助信息 |

多个动作参数可组合使用，按“清理缓存 → 安装/还原 → 启动”的顺序执行；若同时传入 `-apply` 与 `-restore`，仅执行 `-apply`。未提供任何动作参数时启动图形界面。

### 备份与还原机制

- **Antigravity / Capy**：备份文件固定为目标文件同目录下的 `app.asar.backup`。首次安装时若备份不存在且当前 `app.asar` 不含汉化标记，会先复制生成备份；若备份已存在则直接复用。若当前 `app.asar` 已包含汉化标记（例如在已汉化状态下删除了备份），安装时会跳过备份并给出警告，避免把汉化文件当作英文原版保存。还原前会检查备份本身是否包含汉化标记；若备份被污染则拒绝还原。
- **Claude Desktop**：首次安装会在 `resources/.zh-cn-backups/<时间戳>/` 下创建备份集，后续安装复用已有备份集，按需备份 `app.asar`、`ion-dist.asar`、`ion-dist` 中被修改的文件、`Claude.exe` 与 `cowork-svc.exe` 等。还原时恢复最近一次备份集，移除安装的语言资源与语言白名单项，重新同步 `Claude.exe` 完整性哈希，并将用户语言配置恢复为 `en-US`。
- **Claude Code**：npm 版 `cli.js` 首次改写前生成 `cli.js.zh-cn-backup`；`settings.json` 每次修改前生成 `settings.json.zh-cn-backup.<时间戳>` 并保留最近若干份；中文插件安装在 `~/.claude/plugins/claude-code-zh-cn`。还原时从备份恢复 `cli.js`、从 `settings.json` 移除中文设置与独立 Hook、删除插件目录与独立命令文件。

## 工作原理

安装 Antigravity 汉化时，`patcher.ApplyPatch` 依次执行：

1. 校验 `app.asar` 存在，并确认 Antigravity 已关闭（或按选项关闭）。
2. 必要时创建 `app.asar.backup` 原版备份。
3. 将 `app.asar` 解包到临时目录（`internal/asar`，读取 `app.asar.unpacked` 中的 unpacked 文件并记录清单）。
4. 读取内嵌的 `patches/preload.js`，合并 `patches/locales/zh-CN/*.json` 后注入 `/*__I18N_DICT_PLACEHOLDER__*/{}` 占位符；占位符缺失时记录警告并保持 `preload.js` 原样。
5. 执行外科手术式修补（`internal/patcher/surgical_patches.go`）：
   - `dist/preload.js` 与 `dist/ideInstall/wizardPreload.js`：注入 Web UI 汉化引擎。
   - `dist/menu.js`：注入原生菜单翻译映射，并兼容中英级联菜单匹配与更新菜单动作回退。
   - `dist/tray.js`：翻译系统托盘菜单与智能体运行计数。
   - `dist/ipcHandlers.js`：翻译工作区对话框与原生右键上下文菜单。
   - `dist/provisionSplash.js`、`dist/wsl.js`、`dist/main.js`、`dist/updater.js`、`dist/ideInstall/wizardHtml.js`：替换 WSL 部署提示、启动/退出/更新等系统弹窗与 IDE 安装向导文案。
   - 缺失的文件或未匹配的文本会被跳过，替换操作幂等；`preload.js` 注入失败会导致安装中止。
6. 重新封装 `app.asar`（保留 unpacked 条目解耦与 SHA-256 完整性块）并覆盖写回目标文件。

还原时校验备份存在且未被汉化，在确认进程关闭后将备份复制回 `app.asar`。启动 Antigravity 时在 `resources` 目录的上一级应用目录中定位 `Antigravity.exe`（兼容小写 `antigravity.exe`）。

### Capy 汉化流程

安装 Capy 汉化时，`patcher.ApplyPatchFor("capy", ...)` 依次执行：

1. 校验 `app.asar`、`resources/renderer/_shell.html` 与内嵌的 `patches/capy/capy-zh.js` 存在，并确认 `Capy.exe` 已关闭（或按选项关闭）。
2. 必要时创建 `app.asar.backup` 原版备份。
3. 将 `app.asar` 解包到临时目录，清理旧版 `out/preload/index.cjs` 中注入的 preload 汉化引擎（若存在），并向 `out/main/main.js` 注入主进程补丁（包装 `Menu.buildFromTemplate`、`dialog.showMessageBox`、`showOpenDialog`、`showSaveDialog`、`showErrorBox`，翻译原生菜单、托盘与系统弹窗）。
4. 重新封装 `app.asar` 并覆盖写回目标文件。
5. 将 `patches/capy/capy-zh.js` 部署到 `resources/renderer/capy-zh/capy-zh.js`，备份原始 `_shell.html` 后注入 `<script src="/capy-zh/capy-zh.js"></script>`。
6. 备份并修补 `resources/renderer/assets/index-*.js`，让设置搜索支持中文关键词。

还原时校验 `app.asar.backup` 存在且未被汉化，在确认进程关闭后将备份复制回 `app.asar`，同时从 `_shell.html.backup` 与 `index-*.js.backup` 还原渲染层文件并移除 `capy-zh` 目录；若仅安装了渲染层补丁且没有 `app.asar` 备份，也会单独还原渲染层。启动时定位应用目录下的 `Capy.exe`（兼容小写 `capy.exe`）。

### Claude Desktop 汉化流程

安装 Claude Desktop 汉化时，`patcher.ApplyPatchFor("claude-desktop", ...)` 依次执行：

1. 校验 `resources/app.asar` 存在，并确认 `resources/ion-dist` 或 `resources/ion-dist.asar` 前端资源可用；确认 `Claude.exe` 与 `cowork-svc.exe` 已关闭（或按选项关闭）。
2. 在 `resources/.zh-cn-backups/<时间戳>/` 创建备份集，记录将被修改的文件。
3. 处理前端资源：
   - 目录模式：直接修补 `resources/ion-dist`，备份被修改的文件。
   - ASAR 模式：解包 `ion-dist.asar` 到临时目录，修补后重新封装并写回，同时备份原 `ion-dist.asar`。
   - 合并 `frontend-zh-CN.json` 与目标机器 `en-US.json`，写入 `i18n/zh-CN.json` 与 `i18n/en-US.json`；安装 `desktop-zh-CN.json`、`desktop-extra-zh-CN.json` 等独立窗口词库。
   - 修补前端 JS：语言白名单、硬编码文案（Aho-Corasick 多模式匹配 + 结构上下文保护）、反向还原层与动态补译层、斜杠命令菜单、语言显示名与运行时本地化覆盖层。
   - 更新 `index.html` 与 `frame-shell.html` 的默认语言与词表注册。
4. 修补 `app.asar` 内的主进程菜单词库（`resources/i18n/en-US.json` 与 `zh-CN.json`）。
5. 同步 `Claude.exe` 中 `app.asar` 与 `ion-dist.asar` 的完整性哈希；按需修补 `cowork-svc.exe` 的 Go `pclntab` 签名校验分支。
6. 写入用户 `config.json` 的 `locale=zh-CN`（以及 `account_profile.locale`，若存在）。

还原时恢复最近一次备份集，移除安装的语言文件与语言白名单项，重新同步 `Claude.exe` 完整性哈希，并将用户语言配置恢复为 `en-US`。启动时在 `resources` 目录的上一级应用目录中定位 `Claude.exe`（兼容小写 `claude.exe` 与 `app/Claude.exe`）。

### Claude Code 汉化流程

安装 Claude Code 汉化时，`patcher.ApplyPatchFor("claude-code", ...)` 依次执行：

1. 创建 `~/.claude` 配置目录，将 `patches/claude-code/plugin/` 同步到 `~/.claude/plugins/claude-code-zh-cn/`。
2. 合并 `settings-overlay.json` 与 `cli-translations.json` 到 `~/.claude/settings.json`：设置中文回复语言、spinner 动词与提示、独立 `UserPromptSubmit` Hook，并保留用户已有配置；修改前备份 `settings.json`。
3. 写入独立命令文件，避免依赖官方插件市场。
4. 若核心文件是 npm 版 `cli.js`：
   - 首次改写前生成 `cli.js.zh-cn-backup`。
   - 移植上游 `patch-cli.js` 翻译引擎：扫描字符串与模板字面量，按规则排序匹配，处理单引号拆分、动态翻译、受保护字面量与结构化补丁（`claude_code_structural.go`）。
   - 写入前执行语法校验；校验失败则保持原文件不变并记录警告。
   - 原子写入并在插件目录记录已修补版本。
5. 若核心文件是原生版 `claude.exe`：仅安装中文插件与设置，不改写原生二进制，并在日志中明确提示。

还原时从 `cli.js.zh-cn-backup` 恢复 `cli.js`，从 `settings.json` 移除中文设置与独立 Hook，删除插件目录与独立命令文件；若没有 `cli.js` 备份，会提示可通过 `npm install -g @anthropic-ai/claude-code` 重新安装。启动时优先运行核心文件对应的 `claude.exe`，否则通过 `cmd.exe /c start "Claude Code" cmd.exe /k claude` 启动。

## 项目结构

```text
.
├── README.md
├── AGENTS.md
├── docs/
│   └── app-preview.png          应用预览截图
└── src/
    ├── main.go                  入口：CLI 参数解析与 GUI 启动
    ├── app.go                   应用状态、日志、主题持久化与交互动作
    ├── theme.go                 Material Design 3 浅色/深色主题与系统外观映射
    ├── ui_shell.go              标题栏、侧边栏、主内容区、Toast 与冲突弹窗
    ├── ui_dashboard.go          汉化工作台页面
    ├── ui_settings.go           设置页面
    ├── ui_components.go         M3 组件封装（按钮、徽章、卡片等）
    ├── icons.go                 SVG 图标嵌入
    ├── ui_view_test.go          原生 UI 视图测试与截图生成
    ├── mygo.json                MyGo 应用配置（名称、标识、版本、输出目录）
    ├── go.mod / go.sum
    ├── assets/                  Logo 与 Material 图标
    ├── resources/icon.png       应用图标
    ├── build.ps1 / build.bat    构建脚本
    ├── internal/
    │   ├── asar/                ASAR 解包/封装（SHA-256 完整性、unpacked 解耦）
    │   └── patcher/             补丁流程、目标应用抽象、进程/缓存/备份管理与各目标补丁实现
    │       ├── targets.go       目标应用常量、别名、路径探测与分发
    │       ├── claude_desktop*.go  Claude Desktop 路径、备份集、语言资源、前端与 ASAR 补丁
    │       ├── claude_code*.go  Claude Code 插件/设置、cli.js 翻译引擎与结构化补丁
    │       └── *_test.go        各目标补丁与还原测试
    ├── patches/
    │   ├── preload.js           由 src/preload 组装并内嵌的 Antigravity 汉化引擎
    │   ├── src/preload/         引擎源码模块（01_header ~ 05_hooks）
    │   ├── locales/zh-CN/       Antigravity 模块化词典（通用/对话/设置/工作区，源自 Antigravity-Chinese-Localization，MIT）
    │   ├── capy/
    │   │   ├── capy-zh.js       Capy 运行时汉化引擎与词库（复制自 NJjojoj/capy-zh，MIT）
    │   │   └── main_patch.js    Capy 主进程原生菜单/托盘/弹窗补丁
    │   ├── claude-desktop/      Claude Desktop zh-CN 语言包、硬编码词库、动态/反向层与运行时脚本（复制自 javaht/claude-desktop-zh-cn，MIT）
    │   └── claude-code/         Claude Code 中文插件、翻译词库与许可文件（复制自 taekchef/claude-code-zh-cn，MIT）
    └── scripts/                 词库维护、引擎测试与开发辅助脚本
```

## 构建

构建脚本位于 `src/`，默认执行完整流程：组装 `preload.js` → Go 单元测试 → `mygo vet` → 汉化引擎测试 → `go tool mygo build -skip-installer`。

```powershell
cd src
.\build.ps1
```

也可运行 `src\build.bat`（自动优先使用 `pwsh`，否则回退到 `powershell`）。

| 参数 | 说明 |
| --- | --- |
| `-SkipPreload` | 跳过重新组装 `patches/preload.js` |
| `-SkipTests` | 跳过 Go 测试、`mygo vet` 与汉化引擎测试 |
| `-Installer` | 同时生成 NSIS 安装包（需要 `makensis`，缺失时 MyGo 会尝试下载） |
| `-DebugBuild` | 使用 MyGo 调试构建 |
| `-Platform windows/arm64` | 指定目标平台，默认 `windows/amd64` |
| `-Version 5.1` | 仅覆盖本次构建的版本号 |
| `-Out <dir>` | 覆盖输出目录（相对路径以 `src` 为基准），默认使用 `mygo.json` 的 `out` |

默认输出为 `src/out/windows-amd64/AgentToCN-v<version>.exe`（例如 `AgentToCN-v0.1.0.exe`，同时复制 `icon.png` 等资源）。使用 `-Installer` 时安装包输出到同一目录，命名为 `agenttocn-setup-<version>-<arch>.exe`。构建默认输出目录时若检测到 `AgentToCN` 正在运行会提前报错，避免输出目录被占用；可使用 `-Out` 输出到其他目录。

手动构建等价命令：

```powershell
cd src
node scripts/build_preload.js
go test ./...
go tool mygo vet
node scripts/test_engine.js
node scripts/test_capy_engine.js
go tool mygo build -skip-installer
```

手动执行 `go tool mygo build` 只会生成 `AgentToCN.exe`；使用 `build.ps1` 构建时会按 `mygo.json` 的 `version`（或 `-Version` 覆盖值）自动重命名为 `AgentToCN-v<version>.exe`。

版本号需要同步修改 `src/mygo.json` 的 `version`（写入 Windows 文件版本信息、安装包命名与便携版可执行文件命名）以及 `src/app.go` 中的 `appVersion`、`appVersionLabel`（界面标题栏徽章）。

## 汉化引擎与词库维护

### 引擎源码

`patches/preload.js` 由 `patches/src/preload/` 下五个模块按顺序拼接生成（`scripts/build_preload.js`），并由 Go 通过 `//go:embed all:patches` 内嵌进可执行文件：

- `01_header.js`：词典占位符、大小写索引、字符串缓存与 `@` 提及分类白名单
- `02_pipeline.js`：翻译分发管道（特殊长句、动态规则、词典精确/大小写不敏感/空格规范化匹配，以及受信任上下文中的末尾标点模糊匹配）
- `03_guards.js`：DOM 安全沙箱与三级上下文判定（`TRUSTED` / `STRICT` / `SKIP`）
- `04_dom.js`：文本节点、属性（`placeholder`、`title`、`aria-label`、`data-tooltip`、`data-placeholder`、按钮 `value`）与 Shadow DOM 遍历
- `05_hooks.js`：`MutationObserver`、Shadow DOM `attachShadow` 挂钩、SPA 路由监听、焦点/可见性恢复与渐进挂载兜底

修改引擎后请编辑 `patches/src/preload/` 下的源码并重新运行 `node scripts/build_preload.js`，不要直接修改生成的 `patches/preload.js`。

### 模块化词典

词典位于 `patches/locales/zh-CN/`，按界面范畴拆分为四个 JSON 模块，当前共 7052 条词条：

| 文件 | 条数 |
| --- | --- |
| `通用.json` | 3371 |
| `对话.json` | 1593 |
| `工作区.json` | 1296 |
| `设置.json` | 792 |

词典在安装补丁时由 Go 合并并注入 `preload.js`，修改词典后重新安装补丁即可生效；由于 `patches/` 目录内嵌在可执行文件中，发布前仍需重新构建。

Antigravity 汉化词库主要来源于开源项目 [antigravity-cn-community/Antigravity-Chinese-Localization](https://github.com/antigravity-cn-community/Antigravity-Chinese-Localization)（MIT 协议），通过 `scripts/import_dictionary.js` 从其 `src/dictionary.js` 同步并按模块拆分；上游许可文本保留在 `patches/locales/LICENSE.Antigravity-Chinese-Localization`。

Capy 汉化引擎与词库直接复制自开源项目 [NJjojoj/capy-zh](https://github.com/NJjojoj/capy-zh)（MIT 协议），位于 `patches/capy/capy-zh.js`，当前包含 8553 条词条与 138 条动态规则，并在原文基础上补充了少量缺失词条与规则（如 `Main branch`、`Find sessions on this PC, then choose which become threads` 等）。安装补丁时由 Go 将 `capy-zh.js` 部署到 `resources/renderer/capy-zh/` 并注入 `_shell.html`；`patches/capy/main_patch.js` 内另有一份原生菜单/托盘/弹窗专用映射表。

Claude Desktop 汉化资源复制自开源项目 [javaht/claude-desktop-zh-cn](https://github.com/javaht/claude-desktop-zh-cn)（MIT 协议），位于 `patches/claude-desktop/`，包含 `frontend-zh-CN.json`、`frontend-js-zh-CN.json`、`frontend-hardcoded-zh-CN.json`、`desktop-zh-CN.json`、`desktop-extra-zh-CN.json`、`statsig-zh-CN.json`、`frame-shell-zh-CN.json`、动态/反向层脚本、斜杠命令词表与运行时本地化脚本；许可文本保留在 `patches/claude-desktop/LICENSE.claude-desktop-zh-cn`。

Claude Code 汉化资源复制自开源项目 [taekchef/claude-code-zh-cn](https://github.com/taekchef/claude-code-zh-cn)（MIT 协议），位于 `patches/claude-code/`，包含 `plugin/` 插件目录（Hook、设置覆盖、翻译词库与 `patch-cli.js`）与 `cli-translations.json`；许可文本保留在 `patches/claude-code/LICENSE.claude-code-zh-cn`。

### 开发脚本

位于 `src/scripts/`，均以 `src` 为工作目录运行：

| 脚本 | 用途 |
| --- | --- |
| `build_preload.js` | 将 `patches/src/preload` 模块组装为 `patches/preload.js` |
| `test_engine.js` + `mock_dom.js` | 在 Node VM 与模拟 DOM 中运行 Antigravity 汉化引擎测试（89 项断言） |
| `test_capy_engine.js` | 在 Node VM 与模拟 DOM 中运行 capy-zh 汉化引擎与主进程原生补丁测试 |
| `import_dictionary.js <dictionary.js> [--write]` | 从上游词表（`dictionary` 与 `coreWords`）导入词条，按范畴路由到四个模块，过滤自映射、含中文、占位符或全角标点的键；默认仅预览，追加 `--write` 写回 |
| `prune_locales.js [--bundle <dir>] [--log <path>] [--write]` | 对照当前 Antigravity 前端包裁剪不再存在的词条；未指定 `--bundle` 时从 Antigravity 日志中查找本地服务地址并下载前端包；`locale_allowlist.json` 中的键始终保留；默认仅预览 |
| `audit_locales.js` | 检查跨文件重复词条、末尾标点变体与连字符/空格变体 |
| `sort_locales.py [dir]` | 按键名排序词典 JSON（需要 Python，默认处理 `patches/locales/zh-CN`） |

## 测试

```powershell
cd src
go test ./...                       # Go 单元测试：ASAR 封装、补丁流程、Claude Desktop/Code 补丁与原生 UI 视图
node scripts/test_engine.js         # Antigravity 汉化引擎测试（89 项断言）
node scripts/test_capy_engine.js    # Capy 汉化引擎（capy-zh）与原生补丁测试
go tool mygo vet                    # Go vet 与原生 UI 检查
```

设置环境变量 `SCREENSHOT_DIR` 后运行 `go test -run TestScreenshots .`，可将各主题与状态下的界面截图输出到指定目录，用于检查主题与布局。

## 已知限制

- 仅支持 Windows：进程枚举/结束依赖 Win32 API，打开所在文件夹依赖 `explorer.exe`，窗口使用 Mica 云母材质。
- 原生菜单与系统弹窗的修补基于 Antigravity 当前版本的文本特征；Antigravity 升级后部分文本可能不再匹配而被跳过，需要更新 `surgical_patches.go` 与词库。
- Capy 的 Web UI 汉化依赖 capy-zh 运行时 DOM 翻译与词库覆盖，未收录的英文文案会保持原样；Capy 升级后可按需补充 `patches/capy/capy-zh.js` 中的 `DICT` 或 `RULES`。
- Claude Desktop 汉化基于上游 `claude-desktop-zh-cn` 的资源与脚本移植，Claude Desktop 升级后语言包键名、前端 bundle 结构、`Claude.exe` 完整性哈希或 `cowork-svc.exe` 符号布局可能变化，导致部分补丁被跳过或需要更新资源与匹配逻辑；`ion-dist.asar` 重新封装使用项目内置 ASAR 实现，未在真实安装包上完整验证。
- Claude Code 原生版 `claude.exe` 暂不改写二进制，仅安装中文插件、设置与独立 Hook；npm 版 `cli.js` 的硬编码文案补丁依赖上游翻译规则与当前版本结构，升级后可能出现少量未覆盖文案，语法校验失败时会自动保持原文件不变。
- Antigravity、Capy、Claude Desktop 或 Claude Code 自动更新可能覆盖已修改文件，导致汉化失效；重新执行“安装汉化”即可。
- 汉化通过修改本地安装文件实现，建议保留官方安装包以便彻底恢复。

## 致谢

- Antigravity 汉化词库主要来源于开源项目 [antigravity-cn-community/Antigravity-Chinese-Localization](https://github.com/antigravity-cn-community/Antigravity-Chinese-Localization)（MIT 协议），感谢 aabbWei 与社区贡献者的整理与维护。
- Capy 汉化引擎与词库基于开源项目 [NJjojoj/capy-zh](https://github.com/NJjojoj/capy-zh)（MIT 协议），感谢其作者与社区贡献者的整理与维护。
- Claude Desktop 汉化资源与安装逻辑基于开源项目 [javaht/claude-desktop-zh-cn](https://github.com/javaht/claude-desktop-zh-cn)（MIT 协议），感谢其作者与社区贡献者的整理与维护。
- Claude Code 汉化插件、词库与 `cli.js` 翻译引擎基于开源项目 [taekchef/claude-code-zh-cn](https://github.com/taekchef/claude-code-zh-cn)（MIT 协议），感谢其作者与社区贡献者的整理与维护。
- 感谢 [MyGo](https://github.com/egoist/mygo) 提供原生 UI 框架。

## 许可证

本项目基于 MIT 协议开源，所引用的上游项目许可文本分别保留在 `patches/locales/LICENSE.Antigravity-Chinese-Localization`、`patches/capy/LICENSE.capy-zh`、`patches/claude-desktop/LICENSE.claude-desktop-zh-cn` 与 `patches/claude-code/LICENSE.claude-code-zh-cn`。Google Antigravity、Capy、Claude 与 Claude Code 为其各自权利人的商标与产品，本项目与 Google、Scrapybara、Anthropic 均无关联。
