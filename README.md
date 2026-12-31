# AgentToCN

AgentToCN 是一个面向 Windows 的简体中文汉化工具，为 Google Antigravity、Capy、Claude Desktop 与 Claude Code 提供可逆的本地化支持。项目基于 Go 与 MyGo 原生 UI 构建，提供图形界面与命令行两种用法，可自动探测核心文件、备份官方原版、安装或更新汉化补丁、还原英文原版、清理临时缓存并启动目标应用。

当前版本 0.2.0。本项目为第三方社区工具，与 Google、Scrapybara、Anthropic 均无关联。汉化会修改本机安装文件，操作前请自行评估风险并保留官方安装包。

## 核心功能

- 四目标支持：Google Antigravity、Capy 桌面版、Claude Desktop、Claude Code CLI（npm 版 `cli.js` 与原生版 `claude.exe`）。
- 自动探测与手动选择：按目标应用探测默认安装路径，也支持界面浏览选择或环境变量指定。
- 可逆汉化：首次安装自动保留官方原版备份，随时可还原英文原版。
- 多引擎汉化与内容保护：运行时 DOM 翻译、ASAR 外科手术式修补、前端语言包与硬编码替换、CLI 翻译引擎与原生二进制修补；跳过代码块、终端、编辑器、输入框与消息正文，仅翻译界面文案。
- 进程冲突处理与缓存清理：目标应用运行时弹窗确认后可关闭进程继续（命令行使用 `-force-close`）；缓存清理仅涉及渲染与编译临时目录。
- 原生桌面界面与命令行：采用 Material 3 Expressive 设计，支持跟随系统 / 浅色 / 深色主题、Mica 云母背景、自定义标题栏、目标切换、路径管理、运行日志与设置持久化。命令行支持脚本化安装、还原、清理缓存与启动。

## 系统要求

- Windows 10 / 11。
- 已安装任一目标应用：Antigravity（`resources/app.asar`）、Capy（`resources/app.asar` 与 `resources/renderer`）、Claude Desktop（`resources/app.asar` 与 `resources/ion-dist` 或 `resources/ion-dist.asar`）、Claude Code CLI（npm 版 `cli.js` 或原生版 `claude.exe`）。
- 构建需要 Go 1.27.3 或更高版本（`go.mod` 通过 `tool` 指令固定 MyGo `v1.0.0-beta.13`，无需单独安装 `mygo`）。
- Node.js 可选：用于构建时组装 `patches/preload.js`、运行引擎测试，以及 Claude Code 原生版修补与插件 Hook 运行；NSIS `makensis` 可选，仅生成安装包时需要。

## 使用方法

### 词典下载与离线使用

发布版按目标应用分别提供四个中文词典包。仅在安装或更新汉化时获取当前目标的词典。程序启动、状态检测、帮助、还原、清理应用缓存及启动目标应用均无需下载词典。

1. 先校验 `%LOCALAPPDATA%\AgentToCN\dictionaries\<目标>.zip`。每个目标保留一份压缩缓存，词典内容未变时，升级 EXE 后也能离线复用。
2. 缓存缺失或不匹配时，查找 EXE 同目录中的 `AgentToCN-<目标>-<SHA256>.zip`。离线使用时，从与 EXE 配套的 Release 或构建输出中复制所需 ZIP，保留完整文件名，无需解压。
3. 本地没有可用词典时，通过 Windows WinHTTP 从发布地址下载。程序根据内嵌的字节数和 SHA-256 校验所有来源，只将验证通过的数据写入同目录临时文件，再原子替换旧缓存。缓存无法写入时，本次安装可继续使用已校验的数据。

若断网且缺少有效的本地词典，安装会在关闭目标进程、申请写权限、备份或修改文件之前中止。日志会提示所需的文件名。界面和命令行的“清理缓存”仅清理目标应用的临时数据。需要释放词典占用时，可单独删除上述目录中对应的 ZIP，下次安装时会重新获取。

### 图形界面

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/app-preview-dark.png">
  <img src="docs/app-preview.png" width="1000" alt="AgentToCN 汉化工作台，展示已汉化状态、更新入口、原版备份和运行日志">
</picture>

直接运行 `AgentToCN.exe`，程序启动后会自动探测当前目标的核心文件并展示汉化状态、核心文件路径与运行状态。

1. 在侧边栏“目标应用”选择 Antigravity、Capy、Claude Desktop 或 Claude Code，程序会重新探测对应核心文件。
2. 确认“目标路径”指向正确的核心文件。未找到文件时，点击工作台的“选择核心文件”。点击“浏览”可更改文件，路径右侧的两个图标可复制路径或打开所在文件夹。
3. 点击“安装汉化”（已汉化时显示“更新汉化”）写入补丁；点击“还原英文原版”从备份恢复官方文件。
4. 点击“启动 <目标应用>”运行目标应用；点击“清理缓存”清理临时目录；点击“刷新检测”重新检测路径、备份与进程状态。
5. 在侧边栏底部点击“设置”，可预览并切换主题，查看备份与还原说明、上游项目链接与仓库地址。

四个目标共用品牌蓝。工作台会随操作状态调整底色、图标和说明。按钮按压与面板切换使用弹簧动效，开启 Windows 的减少动态效果设置后会减少位移和缩放。

主题与目标应用选择保存在用户数据目录的 `settings.json` 中。若目标应用正在运行，安装或还原前会弹出确认框：选择“关闭程序并继续”会先结束对应进程；选择“取消”、按 `Esc` 或点击弹窗外部则放弃本次操作并记录日志。

### 命令行

```powershell
AgentToCN.exe -apply                          # 安装或更新 Antigravity 汉化补丁
AgentToCN.exe -restore                        # 从备份还原英文原版
AgentToCN.exe -clean-cache                    # 清理应用临时缓存
AgentToCN.exe -launch                         # 启动 Antigravity
AgentToCN.exe -target capy -apply             # 安装或更新 Capy 汉化补丁
AgentToCN.exe -target claude-desktop -apply   # 安装或更新 Claude Desktop 汉化补丁
AgentToCN.exe -target claude-code -apply      # 安装或更新 Claude Code 汉化补丁
AgentToCN.exe -target claude-code -restore    # 还原 Claude Code 英文原版
AgentToCN.exe -path "D:\Apps\Antigravity\resources\app.asar" -apply
AgentToCN.exe -apply -force-close             # 目标应用正在运行时自动关闭后继续
AgentToCN.exe -help                           # 显示帮助信息
```

- `-apply` / `-restore` / `-clean-cache` / `-launch`：安装、还原、清理缓存、启动目标应用。
- `-target <app>`：目标应用，可选 `antigravity`（默认）、`capy`、`claude-desktop`、`claude-code`，支持常见别名。
- `-path <path>`：指定核心文件路径（`app.asar`、`cli.js` 或 `claude.exe`），省略时自动探测；仅配合动作参数生效。
- `-force-close`：检测到目标应用正在运行时自动关闭进程，而不是报错退出。
- `-help`：显示帮助信息。

多个动作参数可组合使用，按“清理缓存 → 安装/还原 → 启动”的顺序执行；同时传入 `-apply` 与 `-restore` 时仅执行 `-apply`。未提供任何动作参数时启动图形界面。

## 汉化机制

四个目标均通过修改本机安装文件实现汉化，首次安装自动保留原版备份，支持一键还原。Antigravity 与 Capy 的备份为同目录 `app.asar.backup`，还原前会校验备份未被汉化；Claude Desktop 使用 `resources/.zh-cn-backups/<时间戳>/` 备份集；Claude Code 使用 `cli.js.zh-cn-backup`、`claude.exe.zh-cn-backup`、`settings.json.zh-cn-backup.<时间戳>`（保留最近 5 份）与插件目录记录。缓存清理仅删除各目标应用数据目录下的 `Cache`、`Code Cache`、`GPUCache`、`DawnGraphiteCache`、`DawnWebGPUCache`、`GrShaderCache`、`ShaderCache`、`blob_storage` 等临时目录，不影响用户配置与账号。

核心文件探测支持环境变量（Claude Desktop：`CLAUDE_PATH` / `CLAUDE_ZH_CUSTOM_PATH`；Claude Code：`ZH_CN_REAL_CLAUDE`）、常见安装目录、Squirrel/Scoop/MSIX、npm 全局目录与 `PATH`，也可在界面中手动浏览选择。

### Antigravity

安装时校验 `app.asar` 与进程状态，必要时创建 `app.asar.backup`；解包 `app.asar`（`internal/asar`，保留 unpacked 文件与清单），将内嵌 `patches/preload.js` 与词典包中的 `locales/zh-CN/*.json` 合并后注入 `dist/preload.js` 与 `dist/ideInstall/wizardPreload.js`，并修补 `dist/menu.js`、`tray.js`、`ipcHandlers.js`、`provisionSplash.js`、`wsl.js`、`main.js`、`updater.js`、`ideInstall/wizardHtml.js` 等文件，覆盖原生菜单、托盘、右键菜单、系统弹窗与 IDE 安装向导；最后重新封装 `app.asar`（保留 unpacked 解耦与 SHA-256 完整性块）并写回。缺失文件或未匹配文本会被跳过，替换幂等；`dist/preload.js` 注入失败会中止安装。

Web UI 引擎按 DOM 上下文分三级处理（`TRUSTED` / `STRICT` / `SKIP`）：明确的 UI 控件完整翻译，未知区域仅允许词典精确匹配与强锚定系统规则，AI 输出、思考链、代码、终端与输入框跳过；支持文本节点、常见属性、Shadow DOM、`MutationObserver`、`attachShadow` 挂钩、SPA 路由监听与渐进挂载兜底。还原时校验备份未被汉化并复制回 `app.asar`；启动时在 `resources` 上一级目录定位 `Antigravity.exe`（兼容小写）。

### Capy

安装时校验 `app.asar`、`resources/renderer/_shell.html`，再将独立词典中的界面词条、动态规则和原生菜单文案填入两个内嵌脚本模板，必要时创建 `app.asar.backup`；解包 `app.asar`，清理旧版 `out/preload/index.cjs` 中的 preload 引擎，向 `out/main/main.js` 注入主进程补丁（包装 `Menu.buildFromTemplate` 与 `dialog` 弹窗方法，翻译原生菜单、托盘与系统弹窗）后重新封装写回；将 `capy-zh.js` 部署到 `resources/renderer/capy-zh/capy-zh.js`，备份 `_shell.html` 后注入脚本标签；备份并修补 `resources/renderer/assets/index-*.js` 以支持中文设置搜索。

Web UI 汉化由 capy-zh 运行时脚本完成，包含 8553 条词条与 138 条动态规则；脚本跳过代码块、终端、编辑器、输入框与消息正文容器（如 `code`、`pre`、`textarea`、`input`、`contenteditable`、`.xterm`、`.cm-editor`、`.monaco-editor`、`bubble-body`、`user-message`、`captain-message`），仅翻译界面文案与常见属性。还原时校验 `app.asar.backup` 并恢复 `app.asar`，同时从 `_shell.html.backup` 与 `index-*.js.backup` 还原渲染层并移除 `capy-zh` 目录；仅安装渲染层补丁时也可单独还原。启动时定位应用目录下的 `Capy.exe`（兼容小写）。

### Claude Desktop

安装时校验 `resources/app.asar` 与 `resources/ion-dist`（或 `ion-dist.asar`），确认 `Claude.exe` 与 `cowork-svc.exe` 已关闭；若位于 MSIX/WindowsApps 等受保护目录，通过 UAC 提权接管所有权并授予当前用户完全控制。随后在 `resources/.zh-cn-backups/<时间戳>/` 创建或复用备份集，修补前端资源（目录模式直接修补 `ion-dist`；ASAR 模式解包 `ion-dist.asar` 修补后重新封装写回），合并 `frontend-zh-CN.json` 与 `frontend-js-zh-CN.json` 写入 `i18n/zh-CN.json` 并覆盖 `i18n/en-US.json`，安装 statsig、dynamic、frame-shell 与独立窗口词库，修补前端 JS 中的语言白名单、硬编码文案（Aho-Corasick + 结构上下文保护）、反向还原层与动态补译层、斜杠命令菜单、语言显示名与运行时本地化覆盖层，并更新 `index.html` 与 `frame-shell.html` 的默认语言与词表注册。

最后修补 `app.asar` 内的主进程菜单词库，同步 `Claude.exe` 中 `app.asar` 与 `ion-dist.asar` 的完整性哈希，按需修补 `cowork-svc.exe` 的 Go `pclntab` 签名校验分支，并写入用户 `config.json` 的 `locale=zh-CN`（以及 `account_profile.locale`，若存在）。还原时恢复备份集，移除语言文件与语言白名单项，重新同步 `Claude.exe` 完整性哈希，并将用户语言配置恢复为 `en-US`。启动时在 `resources` 上一级目录定位 `Claude.exe`（兼容小写与 `app/Claude.exe`）。

### Claude Code

安装时创建 Claude 配置目录（默认 `~/.claude`，可通过 `CLAUDE_CONFIG_DIR` 指定），将 `patches/claude-code/plugin/` 同步到 `plugins/claude-code-zh-cn/`，并将 `hooks.json` 中的 Hook 入口改写为 Windows `.cmd` 包装脚本；合并 `settings-overlay.json`、`verbs/zh-CN.json` 与 `tips/zh-CN.json` 到 `settings.json`（中文回复语言、spinner 动词与提示、独立 `SessionStart` / `Notification` / `UserPromptSubmit` Hook，保留用户已有配置，修改前备份）；写入独立命令文件 `commands/chinese.md`、`english.md`、`zh.md`、`en.md`（不覆盖已有用户命令）。

CLI 界面补丁按核心文件类型执行：npm 版 `cli.js` 首次改写前生成 `cli.js.zh-cn-backup`，移植上游 `patch-cli.js` 翻译引擎，处理字符串与模板字面量、动态翻译、受保护字面量与结构化补丁，写入前执行 JS 语法校验，失败时保持原文件不变，原子写入并记录已修补版本；原生版 `claude.exe` 调用插件自带的 `scripts/native-repair.js` 修补，生成 `claude.exe.zh-cn-backup` 与 `claude.exe.zh-cn-repair.json`，需要 Node.js，缺失或失败时记录警告，插件与中文设置仍生效。插件 Hook 支持 `/chinese`、`/zh`、`/english`、`/en` 语言切换，并在会话启动时自动维护 CLI 补丁。还原时从备份恢复 `cli.js` 与 `claude.exe`，从 `settings.json` 移除中文设置与插件 Hook，删除独立命令文件与插件目录；启动时优先运行核心文件对应的 `claude.exe`，否则通过 `cmd.exe /c start "Claude Code" cmd.exe /k claude` 启动。

## 技术架构

### 技术栈

- 语言与 UI：Go 1.27.3 + MyGo `v1.0.0-beta.13` 原生 UI，Material 3 Expressive 主题，Mica 云母窗口背景，自定义标题栏与系统窗口控制按钮。
- 资源与 ASAR：发布版将脚本、插件、配置和许可压缩后嵌入 EXE，19 份词典 JSON 按目标生成四个独立的 ZIP。内嵌包与词典包均采用 Zstandard 逐文件压缩。安装时合并内嵌包与当前目标词典包的文件索引，补丁引擎通过 `fs.FS` 按需解压读取。开发版直接嵌入 `patches/`。ASAR 解包与封装由 `internal/asar` 实现，支持 unpacked 文件解耦与 SHA-256 完整性块。
- 补丁引擎：`internal/patcher` 按目标应用分发，包含路径探测、进程检测与关闭、备份管理、缓存清理、ASAR 外科手术式修补、Claude Desktop 前端与二进制修补、Claude Code 插件与 CLI 翻译引擎。
- 前端脚本：Node.js 脚本用于组装 Antigravity preload 引擎、运行引擎测试与维护词典。

### 目录结构

```text
src/
├── main.go / app.go / theme.go       入口、状态管理、主题与持久化
├── ui_*.go / icons.go                原生 UI 页面、组件与图标
├── ui_*_test.go                      原生 UI 布局、对比度、动效测试与截图生成
├── internal/dict/                    词典清单、WinHTTP 下载与缓存校验
├── internal/asar/                    ASAR 解包/封装
├── internal/patcher/                 补丁流程、目标分发与各目标实现
├── patches/                          汉化资源源文件（preload、词典、各目标脚本与插件）
├── scripts/                          构建、测试与词典维护脚本
├── assets/ / resources/              图标与资源
└── build.ps1 / build.bat / mygo.json 构建配置
```

### 汉化资源

- Antigravity：词典位于 `patches/locales/zh-CN/`，按通用、对话、工作区、设置拆分为四个 JSON 模块，共 7052 条词条；主要来源于 `antigravity-cn-community/Antigravity-Chinese-Localization`（MIT）。
- Capy 基于 `NJjojoj/capy-zh`（MIT）。`patches/capy/renderer-zh-CN.json` 保存 8553 条界面词条，`rules-zh-CN.json` 按匹配顺序保存 138 条动态规则，`native-zh-CN.json` 保存菜单、托盘、弹窗、角色标签与动态文案。`capy-zh.js` 与 `main_patch.js` 保留翻译逻辑。
- Claude Desktop：资源位于 `patches/claude-desktop/`，包含前端语言包、硬编码词库、动态/反向层脚本、斜杠命令词表与运行时本地化脚本；基于 `javaht/claude-desktop-zh-cn`（MIT）。
- Claude Code 的 Go 引擎和插件共用 `patches/claude-code/plugin/cli-translations.json`。插件及词表基于 `taekchef/claude-code-zh-cn`（MIT）。

上游许可文本分别保留在 `patches/locales/LICENSE.Antigravity-Chinese-Localization`、`patches/capy/LICENSE.capy-zh`、`patches/claude-desktop/LICENSE.claude-desktop-zh-cn` 与 `patches/claude-code/LICENSE.claude-code-zh-cn`。

## 构建与开发

### 构建

构建脚本位于 `src/`，默认依次组装 `preload.js`、压缩汉化资源、运行 Go 测试与 `mygo vet`、运行汉化引擎测试，最后调用 MyGo 构建便携版。发布构建使用 `packed` 和 `mygo_nowebview` 标签，内嵌压缩包并省去原生界面用不到的 WebView2 加载器。每次发布都会重新生成内嵌包 `src/patches.zip` 和四份独立的词典包。内嵌包无需单独分发。

```powershell
cd src
.\build.ps1
```

也可运行 `src\build.bat`（自动优先使用 `pwsh`，否则回退到 `powershell`）。

参数：

- `-SkipPreload` / `-SkipTests`：跳过 preload 组装，或跳过 Go 测试、`mygo vet` 与汉化引擎测试。
- `-DictionaryBaseUrl <HTTPS 目录>` 覆盖发布版词典下载目录，直接在目录后拼接包名。地址会写入 EXE，请勿包含凭据、查询参数或片段。本地集成测试也支持 `http://127.0.0.1:<端口>` 或 IPv6 回环地址。
- `-Installer` / `-DebugBuild`：同时生成 NSIS 安装包（需要 `makensis`，缺失时 MyGo 会尝试下载），或使用保留开发特性、直接内嵌原始资源的 MyGo 调试构建。
- `-Platform windows/amd64` 或 `windows/arm64`：指定目标平台，默认 `windows/amd64`。
- `-Version <version>` / `-Out <dir>`：覆盖本次构建版本号或输出目录（相对路径以 `src` 为基准，默认使用 `mygo.json` 的 `out`）。

默认输出为 `src/out/windows-amd64/AgentToCN-v<version>.exe`（例如 `AgentToCN-v0.2.0.exe`，同时复制 `icon.png` 等资源）。使用 `-Installer` 时安装包输出到同一目录。构建默认输出目录时若检测到 `AgentToCN` 正在运行会提前报错，避免输出目录被占用。可使用 `-Out` 输出到其他目录。

### 发布词典包

GitHub Release 标签使用不带 `v` 的版本号。版本来自 `mygo.json` 或 `-Version`，输入 `0.2.0` 或 `v0.2.0` 时，默认词典下载目录均为 `https://github.com/haoze-evolluling/AgentToCN/releases/download/0.2.0/`。也可在构建时指定自有 HTTPS 文件目录。

```powershell
.\build.ps1 -Version 0.2.0 -DictionaryBaseUrl https://example.org/agenttocn/dictionaries
```

构建脚本只生成文件，不执行上传。发布时，将本次构建列出的四份 `AgentToCN-<目标>-<SHA256>.zip` 原样放入对应版本的 GitHub Release 或指定目录，并分发匹配的 EXE。ZIP 默认在 `src/out/dictionaries/`，使用 `-Out` 时位于该输出目录的 `dictionaries/` 子目录。相同内容的词典包可供 x64 和 ARM64 共用。修改词典后须重新构建 EXE，确保内嵌摘要与新包匹配。请保留旧版 EXE 仍需下载的资源。

### 手动构建

在没有自定义 `GOFLAGS` 的 PowerShell 中，可手动执行以下发布步骤。

```powershell
cd src
node scripts/build_preload.js
go run pack_patches.go patches.go
try {
    $env:GOFLAGS = '-tags=packed,mygo_nowebview'
    go test ./...
    go tool mygo vet
    node scripts/test_engine.js
    node scripts/test_capy_engine.js
    go tool mygo build -skip-installer
} finally {
    Remove-Item Env:GOFLAGS
}
```

手动构建生成 `AgentToCN.exe`。未设置上述构建标签时，`go build`、`go test` 和 `go tool mygo build` 均可直接使用原始资源。使用 `build.ps1` 构建时会按 `mygo.json` 的 `version`（或 `-Version` 覆盖值）自动重命名为 `AgentToCN-v<version>.exe`。发布前需同步更新 `src/mygo.json` 的 `version`、`src/app.go` 的 `appVersion` 和 `TestDashboardView` 的版本断言。界面的 `appVersionLabel` 直接使用 `appVersion`。

### 测试

```powershell
cd src
go run pack_patches.go patches.go   # 生成内嵌包和四个独立词典包
go test -count=1 -tags=packed,mygo_nowebview ./...  # 本机 HTTP、缓存、离线包与四目标安装还原
go test ./...                       # Go 单元测试：ASAR、补丁流程、Claude Desktop/Code 补丁与原生 UI 视图
node scripts/test_engine.js         # Antigravity 汉化引擎测试（89 项断言）
node scripts/test_capy_engine.js    # Capy 汉化引擎与主进程补丁测试（74 项）
go tool mygo vet                    # Go vet 与原生 UI 检查
```

设置环境变量 `SCREENSHOT_DIR` 后运行 `go test -count=1 -run TestScreenshots .`，可将各主题与状态下的界面截图输出到指定目录。其中 `dashboard-light-150.png` 和 `dashboard-dark-150.png` 是按 150% 缩放渲染的 README 预览图。

### 开发脚本

位于 `src/scripts/`，脚本通过相对自身路径定位资源，可在仓库根目录或 `src` 目录运行：

- `build_preload.js`：将 `patches/src/preload` 模块组装为 `patches/preload.js`。
- `test_engine.js` + `mock_dom.js`、`test_capy_engine.js`：在 Node VM 与模拟 DOM 中运行 Antigravity 与 Capy 汉化引擎测试。
- `import_dictionary.js <dictionary.js> [--write]`：从上游词表导入词条，按范畴路由到四个模块，过滤自映射、含中文、占位符或全角标点的键；默认仅预览，追加 `--write` 写回。
- `prune_locales.js [--bundle <dir>] [--log <path>] [--write]`：对照当前 Antigravity 前端包裁剪不再存在的词条；`locale_allowlist.json` 中的键始终保留；默认仅预览。
- `audit_locales.js` / `sort_locales.py [dir]`：检查跨文件重复词条与标点/空格变体，或按键名排序词典 JSON（需要 Python）。

修改 Antigravity 引擎后请编辑 `patches/src/preload/` 下的源码并重新运行 `node scripts/build_preload.js`，不要直接修改生成的 `patches/preload.js`。

## 已知限制

- 仅支持 Windows：进程枚举/结束依赖 Win32 API，打开所在文件夹依赖 `explorer.exe`，窗口使用 Mica 云母材质。
- Antigravity 原生菜单与系统弹窗的修补基于当前版本的文本特征；升级后部分文本可能不再匹配而被跳过，需要更新 `surgical_patches.go` 与词库。
- Capy 的 Web UI 汉化依赖 capy-zh 运行时 DOM 翻译与词库覆盖，未收录的英文文案会保持原样；升级后可按需补充 `patches/capy/` 中的词典 JSON。
- Claude Desktop 汉化基于上游 `claude-desktop-zh-cn` 的资源与脚本移植，升级后语言包键名、前端 bundle 结构、`Claude.exe` 完整性哈希或 `cowork-svc.exe` 符号布局可能变化，导致部分补丁被跳过或需要更新资源与匹配逻辑；`ion-dist.asar` 重新封装使用项目内置 ASAR 实现，未在真实安装包上完整验证。
- Claude Code 原生版 `claude.exe` 修补依赖插件脚本 `native-repair.js` 与 Node.js，当前上游脚本仅支持 `win32-x64` 等平台；修补失败或缺少 Node.js 时仅安装中文插件与设置，界面文案可能保持英文。npm 版 `cli.js` 的硬编码文案补丁依赖上游翻译规则与当前版本结构，升级后可能出现少量未覆盖文案，语法校验失败时会自动保持原文件不变。
- 目标应用自动更新可能覆盖已修改文件，导致汉化失效；重新执行“安装汉化”即可。汉化通过修改本地安装文件实现，建议保留官方安装包以便彻底恢复。

## 许可证与致谢

本项目基于 MIT 协议开源，所引用的上游项目许可文本分别保留在 `patches/locales/LICENSE.Antigravity-Chinese-Localization`、`patches/capy/LICENSE.capy-zh`、`patches/claude-desktop/LICENSE.claude-desktop-zh-cn` 与 `patches/claude-code/LICENSE.claude-code-zh-cn`。Google Antigravity、Capy、Claude 与 Claude Code 为其各自权利人的商标与产品，本项目与 Google、Scrapybara、Anthropic 均无关联。

上游项目：`antigravity-cn-community/Antigravity-Chinese-Localization`（Antigravity 词库）、`NJjojoj/capy-zh`（Capy 引擎与词库）、`javaht/claude-desktop-zh-cn`（Claude Desktop 资源与安装逻辑）、`taekchef/claude-code-zh-cn`（Claude Code 插件、词库与 CLI 翻译引擎），均为 MIT 协议；感谢 MyGo 提供原生 UI 框架。
