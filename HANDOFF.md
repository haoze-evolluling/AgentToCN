# AgentToCN 界面升级交接

## 1. 当前总目标与验收标准

在 Windows 原生界面中完成 Material 3 Expressive 升级，让用户能根据目标状态直接选择核心文件、安装或更新汉化，同时保留四个目标、三种主题、还原、启动、冲突确认和日志操作，并通过布局、对比度、弹簧动效测试及 Windows 构建。

## 2. 已完成改动清单

初版界面已在当前分支 `main` 提交为 `dad7085`。本轮复核了缩放、排版、主题与动效，并修复了两处文字在切换过程中变淡的问题。

- `src/theme.go` 的 `appTheme`、`emphasizedTitle`、`pressSpring`、`panelSpring`、`stableSpring` 统一明暗色板、强调字重与弹簧阻尼。
- `src/app.go` 的 `start` 更新初始窗口底色。原有重复状态提示整合到 `src/ui_dashboard.go` 的 `dashboardState`。`dashboardHeader`、`primaryAction`、`dashboardActions`、`pathCard` 和 `executionLog` 重新组织了工作台。
- `src/ui_components.go` 的 `mdButton`、`iconButton`、`mdBadge` 和 `statusIconBox` 更新按压、加载、禁用态及形状。`src/ui_shell.go` 的 `sidebar`、`sidebarTarget`、`navItem`、`titlebar`、`toastViewport`、`conflictDialog` 同步更新。
- `src/ui_settings.go` 的 `settingsPage`、`themeCard`、`themePreview`、`helpAbout` 和 `infoRow` 展示三种主题预览及帮助信息。
- `src/icons.go` 注册 `src/assets/icons/bloom.svg` 和 `src/assets/icons/check.svg`，用于状态标识和选中反馈。
- `src/ui_view_test.go` 更新视图断言与 `TestScreenshots`。`src/ui_expressive_test.go` 新增对比度、主操作、主题联动、响应式布局、弹簧与减少动态效果测试。
- `src/theme.go` 新增 `shapeTransition`。`src/ui_components.go` 的 `mdButton` 在支持加载状态时使用它，`src/ui_shell.go` 的 `navItem` 也使用它。反转前景与背景时颜色同步生效，缩放、圆角和阴影仍按弹簧变化。
- `src/ui_expressive_test.go` 新增 `TestActionTransitionContrast`、`TestDashboardDPI`、`TestNarrowNavigationSpring`，覆盖逐帧文字对比度、长标题和路径、选中态及减少动态效果。
- `src/ui_view_test.go` 的 `TestScreenshots` 生成 150% 缩放的明暗预览。`README.md` 根据阅读者的主题偏好展示 `docs/app-preview.png` 或 `docs/app-preview-dark.png`。

## 3. 已运行验证与真实结果

以下命令从 `src` 目录执行。

- `go tool mygo vet` 和 `gofmt -l` 检查通过。设置 `$env:SCREENSHOT_DIR="out/m3e"` 后运行 `go test -count=1 ./...`，四个包均通过，生成 12 张 PNG。重新运行 `TestScreenshots` 后，两张 1500×1020 预览与文档图片逐字节一致。
- `go build -ldflags="-H windowsgui" -o out/m3e/AgentToCN.exe .` 通过。设置 `$env:GOFLAGS="-count=1"` 后运行 `pwsh -NoProfile -File .\build.ps1 -Out out/m3e/release`，打包模式的 Go 测试、MyGo 检查和两套引擎测试（89/89、74/74）均通过，生成 Windows x64 便携版和四个词典包。两份 EXE 的 GUI 子系统与 `-help` 启动检查通过。
- 旧代码在主按钮进出加载状态、导航切换时，浅色文字对比度在中间帧最低约 1.57∶1。修复后两种主题下这些控件的采样帧均超过 4.5∶1。150% 窄窗口的页面与按钮正常回弹，开启减少动态效果后页面不位移，按钮即时到达按压尺寸。
- 用临时检查程序在 900×600、980×600、1000×680 三种逻辑尺寸，100%、125%、150% 三档缩放及深浅两种主题下渲染 Claude Desktop 已汉化、运行中、缺少文件和设置页。修复前后 72 组静态截图逐像素一致。当前 Windows 显示器为 125%，另用隐藏原生窗口的 `CapturePage` 复核两种窗口尺寸的工作台与设置页。工作台四张图与同条件 MyGo 测试图一致。临时检查代码已移除。

## 4. 未完成事项与下一步第一条指令

本轮没有遗留测试失败。100% 和 150% 由 MyGo 测试器按设备像素比例渲染，未切换系统显示设置或人工观察跨屏拖动。若后续有多台不同 DPI 的显示器可用，可从 `src` 运行 `.\out\m3e\AgentToCN.exe`，在屏幕之间移动窗口，复核字体清晰度及动效连续性。

## 5. 关键约束与已排雷结论

- 用户选择统一品牌蓝，四个目标共用配色。只有主题和操作状态改变配色。交接触发条件按会话上限的 75% 或平台预警执行。
- 保留 Go 与 MyGo 原生架构。只在当前目录和分支操作，禁止 worktree，单个代码文件不超过 1000 行。提交使用中文 Conventional Commits。
- 本地 Segoe UI Variable 字重轴范围为 300–700。中文使用 Microsoft YaHei UI 回退。MyGo 的弹簧需将动画外层时长留为零。按压时存在亚像素回弹，测试验证回弹和最终稳定尺寸。
- 布局测试覆盖 900、979、980、1000、1440 五种宽度。截图使用模拟状态。未对本机目标应用执行安装、还原、关闭进程或发布。
