# AgentToCN 界面升级交接

## 1. 当前总目标与验收标准

在 Windows 原生界面中完成 Material 3 Expressive 升级，让用户能根据目标状态直接选择核心文件、安装或更新汉化，同时保留四个目标、三种主题、还原、启动、冲突确认和日志操作，并通过布局、对比度、弹簧动效测试及 Windows 构建。

## 2. 已完成改动清单

界面改动已在当前分支 `main` 提交为 `dad7085`，本轮已完成开发与自动化验收。

- `src/theme.go` 的 `appTheme`、`emphasizedTitle`、`pressSpring`、`panelSpring`、`stableSpring` 统一明暗色板、强调字重与弹簧阻尼。
- `src/app.go` 的 `start` 更新初始窗口底色。原有重复状态提示整合到 `src/ui_dashboard.go` 的 `dashboardState`。`dashboardHeader`、`primaryAction`、`dashboardActions`、`pathCard` 和 `executionLog` 重新组织了工作台。
- `src/ui_components.go` 的 `mdButton`、`iconButton`、`mdBadge` 和 `statusIconBox` 更新按压、加载、禁用态及形状。`src/ui_shell.go` 的 `sidebar`、`sidebarTarget`、`navItem`、`titlebar`、`toastViewport`、`conflictDialog` 同步更新。
- `src/ui_settings.go` 的 `settingsPage`、`themeCard`、`themePreview`、`helpAbout` 和 `infoRow` 展示三种主题预览及帮助信息。
- `src/icons.go` 注册 `src/assets/icons/bloom.svg` 和 `src/assets/icons/check.svg`，用于状态标识和选中反馈。
- `src/ui_view_test.go` 更新视图断言与 `TestScreenshots`。`src/ui_expressive_test.go` 新增对比度、主操作、主题联动、响应式布局、弹簧与减少动态效果测试。
- `README.md` 与 `docs/app-preview.png` 更新操作说明和浅色工作台预览。

## 3. 已运行验证与真实结果

以下命令从 `src` 目录执行。

- `go tool mygo vet` 通过。
- PowerShell 设置 `$env:SCREENSHOT_DIR="out/m3e"` 后执行 `go test -count=1 ./...`，主包、`internal/asar`、`internal/dict`、`internal/patcher` 全部通过。生成 10 张 PNG，含深浅色、最小窗口、缺少文件、安装前、处理中、运行中、设置页和冲突弹窗。
- `go build -ldflags="-H windowsgui" -o out/m3e/AgentToCN.exe .` 通过。产物是本地开发构建，和截图一起位于 Git 忽略目录。
- 修改的 9 个 Go 文件均通过 `gofmt -l` 检查，`git diff --cached --check` 通过。没有遗留失败项。

## 4. 未完成事项与下一步第一条指令

本轮使用 MyGo 测试器渲染和模拟交互，尚未在真实 Windows 桌面上人工检查不同 DPI 下的字体和动效。若继续复核，先完整阅读本文、项目约束及上述相关文件，再执行以下步骤。

1. 在项目根目录运行 `git status --short --branch`，进入 `src` 后用上节命令重新生成截图和开发构建。
2. 在 100%、125%、150% 显示缩放下检查 900×600 与 1000×680 窗口，重点查看 Claude Desktop 长标题、侧栏选中态、路径截断、主按钮和主题预览。确认切换深浅主题后文字清晰，减少动态效果开启时按钮不再连续缩放。
3. 仅修复可以复现的问题。修改后重新运行上述验证，更新受影响的预览图并按项目规范提交。

## 5. 关键约束与已排雷结论

- 用户选择统一品牌蓝，四个目标共用配色。只有主题和操作状态改变配色。交接触发条件按会话上限的 75% 或平台预警执行。
- 保留 Go 与 MyGo 原生架构。只在当前目录和分支操作，禁止 worktree，单个代码文件不超过 1000 行。提交使用中文 Conventional Commits。
- 本地 Segoe UI Variable 字重轴范围为 300–700。中文使用 Microsoft YaHei UI 回退。MyGo 的弹簧需将动画外层时长留为零。按压时存在亚像素回弹，测试验证回弹和最终稳定尺寸。
- 对比度测试覆盖正常文字和交互色，布局测试覆盖 900、979、980、1000、1440 五种宽度。截图用模拟状态生成，不需要修改实际安装文件。未进行真实安装、还原、关闭目标进程或发布。
