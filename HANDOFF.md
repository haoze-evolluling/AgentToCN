# AgentToCN 体积优化交接

## 1. 当前总目标与验收标准

在现有 Windows x64 发布版 17,547,264 字节的基础上继续减小 EXE，用同一工具链和构建参数报告优化前后的字节数、首次下载量及缓存占用，确保四个目标的汉化与还原测试通过，并验证所选方案的离线行为。

用户提出可以考虑把词典托管在云端、需要时再下载，随后要求先写交接文档。目前只完成了第二轮的体积分析，尚未确定托管方案、修改下载逻辑或上传任何资源。

## 2. 已完成改动清单

第一轮优化已提交到当前分支 `main`，提交为 `f34ad9a perf: 压缩内嵌汉化资源并移除发布版未使用的 WebView2 加载器`。交接前工作区干净，尚未推送。

| 路径 | 关键符号与改动 |
| --- | --- |
| `src/patches.go` | `!packed` 下的 `patchFiles()` 通过 `//go:embed all:patches` 和 `fs.Sub` 提供原始资源，供开发构建和打包工具共用。 |
| `src/pack_patches.go` | `main()` 遍历资源，用 Zstandard 逐文件压缩，生成 `src/patches.zip`。 |
| `src/patches_packed.go` | `packed` 下的 `patchFiles()` 内嵌 ZIP，注册 Zstandard 解压器，通过 `fs.FS` 按需读取。 |
| `src/main.go` | `main()` 打开资源并处理错误，CLI 和 `runGUI()` 共用同一个文件系统。 |
| `src/build.ps1` | 发布前重新打包，合并 `packed,mygo_nowebview` 构建标签，退出时恢复原有 `GOFLAGS`。`-DebugBuild` 保留原始资源和开发特性。 |
| `src/patches_packed_test.go` | `TestPackedPatches` 对比完整目录遍历结果和每个文件的字节内容。 |
| `src/go.mod` | 将已有的 `github.com/klauspost/compress v1.18.6` 改为直接依赖。 |
| `.gitignore`、`README.md` | 忽略生成的 ZIP，更新构建流程、手动命令和调试说明。 |

第二轮只读分析发现，`src/patches.zip` 共 3,579,991 字节。按 ZIP 条目的压缩后大小统计如下，未计 ZIP 目录和文件头。

| 资源范围 | 压缩后字节数 |
| --- | ---: |
| Claude Desktop 全部 JSON | 2,440,222 |
| 其中 `claude-desktop/frontend-zh-CN.json` | 1,777,214 |
| Claude Code 全部 JSON，含插件配置 | 202,204 |
| Antigravity 的 `locales/` JSON | 176,879 |
| Capy 的 `capy/capy-zh.js`，脚本与词典混合 | 139,933 |

Claude Desktop 单个前端词典占整个 ZIP 约一半，适合作为优先测量对象。全项目 JSON 共 2,819,305 字节，约 2.69 MiB，其中包含配置和清单。实际收益还取决于新增下载、校验和缓存代码的大小。

## 3. 已运行验证与真实结果

以下为第一轮实际结果。使用 Windows、Go 1.27.4、Node.js 26.13.1，在 `src/` 下运行。

| 命令或检查 | 结果 |
| --- | --- |
| 改动前 `./build.ps1 -Out out/size-baseline -SkipTests`，改动后 `./build.ps1` | x64 从 26,428,928 降至 17,547,264 字节，减少 8,881,664 字节，即 33.61%。临时对比目录已清理。 |
| `./build.ps1` 完整流程 | Go 测试、`go tool mygo vet`、Antigravity 89/89 和 Capy 72/72 均通过。103 个资源的路径及内容完全一致。 |
| `go test -count=1 ./...` 和 `go test -count=1 '-tags=packed,mygo_nowebview,mygo_noinspector,mygo_nodownload' ./...` | 开发与发布标签下三个 Go 包均通过。 |
| `go vet pack_patches.go patches.go`、`go mod tidy -diff` | 通过，模块文件无待整理差异。重复打包得到相同内容。 |
| `./build.ps1 -SkipTests -SkipPreload -Platform windows/arm64` | 交叉构建成功，16,166,912 字节，未在 ARM64 设备运行。 |
| `./build.ps1 -DebugBuild -SkipTests -SkipPreload -Out out/size-debug` | Windows PowerShell 5.1 下调试构建成功，26.27 MiB。 |
| x64 EXE 隔离验证 | 将 EXE 单独复制到临时目录，隔离用户配置，验证帮助、两次安装到模拟 Claude Code npm 文件、隐藏插件文件和还原。原文件与配置恢复一致。 |

两种架构均在提交后重新构建，产物位于 `src/out/windows-amd64/` 和 `src/out/windows-arm64/`。没有未解决的构建或测试失败。尚未验证真实云端、断网下载或四款真实应用的完整安装流程。

## 4. 未完成事项与下一步第一条指令

1. 先读本文件和上表中的构建、资源加载代码，再查看 `src/app.go` 中的 `a.patchesFS`、`src/internal/patcher/targets.go` 中的 `ApplyPatchFor` 及 `src/internal/patcher/claude_desktop.go` 中的 `cdValidatePatchResources`。从仓库根目录执行 `git status --short --branch`，再进入 `src/` 执行 `./build.ps1`，复核当下的 x64 基线。
2. 按项目规则向用户列出方案并等待选择。可优先考虑仅外置 Claude Desktop 大词典，其他目标仍可首次离线安装。也可按目标拆分更多词典，进一步降低 EXE 大小，但增加发布和缓存维护工作。若要求首次完全离线，可保留内嵌资源并继续分析二进制依赖。明确是否接受首次联网、托管位置和离线导入需求。
3. 若选择按需下载，先用本地测试服务器验证。建议仅在安装或更新对应目标前获取数据，按版本和内置摘要校验，限制下载大小和超时，校验通过后原子写入缓存。测试首次下载、命中缓存、断网、损坏、版本变化以及失败时目标文件未被修改。分别测量 EXE、下载量和缓存大小，重新跑完整构建和测试。

## 5. 关键约束与已排雷结论

- 遵循根目录 `AGENTS.md`。直接在当前分支工作，禁止使用 worktree，单个代码文件最多 1000 行。仅提交已完成且相关的改动，提交信息使用中文 Conventional Commits。避免输出凭据和私人路径。
- 原生窗口使用 `WindowOptions.Content`。MyGo 发布模式已经设置 `-s -w -trimpath`，第一轮还移除了未使用的 WebView2 加载器。重复添加这些参数没有额外收益。
- 直接运行 `go build` 或未带标签的 `go tool mygo build` 会内嵌原始资源。比较发布体积用 `./build.ps1`。修改资源后，单独运行带 `packed` 的测试前需先执行 `go run pack_patches.go patches.go`。
- `src/main.go` 在启动时调用 `patchFiles()`。若引入网络请求，避免在这里直接下载，保证启动、查看帮助、还原和清理缓存不依赖网络。保留 `fs.ReadDir`、`fs.WalkDir` 和隐藏目录 `.claude-plugin` 的行为。
- 项目有 GitHub 仓库链接，尚未确认可用的资源发布地址。用户未授权上传、推送或创建 Release。脚本、插件和配置不能一概当作词典外置。保留上游许可文本。
