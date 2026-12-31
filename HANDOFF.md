# AgentToCN 0.2.0 正式发布交接

## 1. 当前总目标与验收标准

用户要求沿用上一版格式发布 GitHub Release 0.2.0，同时发布可用的构建产物。本轮按要求先写交接，尚未改版本、推送、打标签、创建 Release 或上传附件。

已用 GitHub CLI 核对 [上一版正式发布](https://github.com/haoze-evolluling/AgentToCN/releases/tag/0.1.0)。上一版只有一个自上传附件，HTTP 范围请求读取 EXE 的 PE 头确认其为 x64（机器类型 `0x8664`）。

| 字段 | 上一版实际值 | 0.2.0 验收要求 |
| --- | --- | --- |
| 仓库与分支 | `haoze-evolluling/AgentToCN` 的 `main` | 同一仓库和分支，标签指向完成验证的发布提交 |
| 标签 | `0.1.0` | `0.2.0`，无前缀 v |
| 标题 | `AgentToCN v0.1.0` | `AgentToCN v0.2.0` |
| 正文 | 仅一行 `v0.1.0` | 仅一行 `v0.2.0`，不自动生成更新日志 |
| 状态 | 正式版、Latest | 公开、非预发布、Latest |
| 自上传附件 | `AgentToCN-v0.1.0.exe`，26,446,336 字节 | `AgentToCN-v0.2.0.exe`（Windows x64）和四个配套词典 ZIP，共五件 |

按上一版保留单个 x64 主程序。0.2.0 的四个词典 ZIP 是按需汉化必需的独立附件。GitHub 自动生成的源码压缩包不计入五件。验收时须核对公开页面、标签提交、五个附件的文件名、大小及 SHA-256，并用发布的 EXE 在隔离目录验证首次在线下载、缓存复用和还原。

## 2. 已完成改动清单

本轮仅更新 `HANDOFF.md`。交接前本地 `main` 为 `d8ba2458fd74`，工作区干净，领先远端 `main` 三个提交。交接文档提交后将再多一个本地提交。上一版标签 `0.1.0` 指向 `2bbf89943bff`，远端 `main` 已包含其后的图标、文件名、文档与重构等改动。

| 本地提交 | 关键文件与改动 |
| --- | --- |
| `f34ad9a` | `src/build.ps1`、`src/pack_patches.go`、`src/patches.go`、`src/patches_packed.go` 引入 Zstandard 压缩，发布构建使用 `packed,mygo_nowebview`。 |
| `a377a4c` | 上一轮体积分析交接文档。 |
| `d8ba245` | `src/pack_patches.go` 的 `dictionaryTarget`、`pack` 按四个目标拆分 19 份 JSON，内嵌 ZIP 注释保存清单。`src/internal/dict/manifest.go`、`cache.go`、`download_windows.go` 实现下载地址、WinHTTP、SHA-256 和缓存。`src/patches_packed.go` 的 `ForTarget` 与 `src/internal/patcher/targets.go` 的 `ApplyPatchFor` 在安装前准备词典。 |
| 同上 | `src/patches/capy/` 下的两个 JS 模板与三份 JSON 通过 `src/internal/patcher/capy.go` 的 `capyScripts` 组装。`src/patches_packed_test.go`、`src/internal/dict/*_test.go`、`src/internal/patcher/capy_test.go` 和 `src/scripts/test_capy_engine.js` 已覆盖新流程。 |

发布前先完整阅读 `AGENTS.md`、本文件、`README.md` 的构建与发布章节、`src/build.ps1`、`src/mygo.json`、`src/app.go`、`src/ui_view_test.go`、`src/internal/dict/manifest.go`、`src/internal/dict/manifest_test.go`、`src/pack_patches.go` 与 `src/patches_packed.go`。

## 3. 已运行验证与真实结果

本轮做了只读发布检查，尚未构建或验证 0.2.0。

- `git status --short --branch`、`git log --oneline --decorate -6`、`git tag --list` 和 GitHub API 显示远端 `main` 为 `5b98ab7aabe9`，远端仅有标签 `0.1.0`。交接时未发现 `0.2.0` 标签或 Release。
- `gh release list -R haoze-evolluling/AgentToCN`、`gh release view 0.1.0 -R haoze-evolluling/AgentToCN --json name,tagName,body,assets,url,isDraft,isPrerelease,targetCommitish` 成功。上一版附件的公网上游请求返回 HTTP 206。只读访问正常，写入权限尚未实测。
- **已发现发布阻塞项**。现有 `dict.BaseURL` 默认拼接 `/releases/download/v0.2.0`，上一版格式对应的路径是 `/releases/download/0.2.0`。当前测试也写死了带 v 的目录。若沿用默认值直接发布，客户端指向错误标签。尚未进行实际 0.2.0 公网请求。

以下来自 `d8ba245` 前的本地验收，用于回归参考。已有 EXE 版本仍是 0.1.0，不得当作 0.2.0 附件。

- Windows、Go 1.27.4、Node.js 26.13.1。此前在 `src/` 下执行 `./build.ps1`、开发及发布标签的 `go test -count=1`、MyGo vet、Antigravity 89/89、Capy 74/74 均通过。校验 106 个资源，四目标模拟离线安装并在无词典缓存时还原。HTTP 测试涵盖首次下载、损坏、版本变化、超时、断网、重定向及失败无写入。x64 EXE 配合本机服务器和模拟 Claude Code npm 目录验证通过。
- 同工具链 x64 从 17,547,264 降至 14,674,944 字节，ARM64 从 16,166,912 降至 13,290,496 字节。ARM64 仅交叉构建。内嵌 ZIP 为 626,639 字节。四包分别为 Antigravity 177,475、Capy 145,289、Claude Code 192,741、Claude Desktop 2,438,462 字节。合计 2,953,967 字节。正式版以重新构建并校验后的大小和摘要为准。
- 未验证真实 GitHub 词典下载或四款真实应用完整安装。此前清理临时输出时自动审批返回 `blocked by policy`，留下 `src/out/compare-http/`、`src/out/compare-winhttp/`、`src/out/verify-dict-KF4beA/`。这些目录已被 Git 忽略，不影响发布。

## 4. 未完成事项与下一步第一条指令

1. **第一条指令**在仓库根目录执行 `git status --short --branch`，再执行 `git fetch origin --tags`、`git log --oneline origin/main..HEAD`、`gh release list -R haoze-evolluling/AgentToCN`，复核远端与待发布改动。将 `src/internal/dict/manifest.go` 的默认目录改为无 v 的标签路径，同时更新 `src/internal/dict/manifest_test.go` 的 `TestBaseURL`，确保输入 `0.2.0` 和 `v0.2.0` 均生成 `https://github.com/haoze-evolluling/AgentToCN/releases/download/0.2.0`，保留自定义地址。同步修改 `src/mygo.json` 的 `version`、`src/app.go` 的 `appVersion` 与 `appVersionLabel`、`src/ui_view_test.go` 的 `TestDashboardView` 版本断言和 `README.md` 的版本示例与默认下载路径。仅传 `-Version` 无法同步全部版本信息。
2. **重新构建与核验**。在 `src/` 下选择本次专用的空输出目录，运行下方命令。检查 x64 PE 版本、`-help`、内嵌清单及目标地址。用 `src/patches.zip` 的 ZIP 注释读取 `BaseURL` 和 `Packs`，逐个匹配文件名、字节数和 SHA-256，并核对同一清单已嵌入 EXE。完成相关 Git 提交后从最终发布提交再生成或确认正式产物。检查工作区，避免混入无关修改。

   ```powershell
   .\build.ps1 -Platform windows/amd64 -Out out/release-0.2.0
   go test -count=1 ./...
   $env:AGENTTOCN_BUILD_DICTIONARIES = (Resolve-Path 'out/release-0.2.0/dictionaries').Path
   go test -count=1 '-tags=packed,mygo_nowebview,mygo_noinspector,mygo_nodownload' ./...
   go vet pack_patches.go patches.go
   go mod tidy -diff
   ```

   上述测试环境变量只用于当前测试进程，完成后恢复原值。构建会临时设置并恢复该变量。每条命令均须确认成功。正式 EXE 位于 `src/out/release-0.2.0/windows-amd64/AgentToCN-v0.2.0.exe`。词典在 `src/out/release-0.2.0/dictionaries/`，按清单只选 `AgentToCN-antigravity-`、`AgentToCN-capy-`、`AgentToCN-claude-code-`、`AgentToCN-claude-desktop-` 开头且带对应完整 SHA-256 的四个 ZIP。

3. **正式发布并回验**。用户已明确要求发布 0.2.0 和产物，本轮按“先写 handoff”停在交接。接手继续发布时，确认待推送提交均相关且远端没有冲突，推送当前 `main` 和指向已验证发布提交的 `0.2.0` 标签。按第一节格式用 GitHub CLI 创建草稿并上传五件附件，确认完整后转正式版并设为 Latest。若已存在同名标签或 Release，先核对提交及附件，不覆盖未知内容。通过 `gh release view 0.2.0` 和公开下载链接核对五件附件，重新下载并核对 SHA-256。在隔离用户配置、无预置 ZIP、空词典缓存的环境运行实际 x64 EXE，对模拟 Claude Code npm 核心文件执行首次安装、缓存命中和还原。最后向用户报告正式发布链接、附件、提交、验证结果和未验证项。

## 5. 关键约束与已排雷结论

- 根目录 `AGENTS.md` 要求直接在当前分支工作，禁止 worktree，单个代码文件最多 1000 行，完成后仅提交相关改动，使用中文 Conventional Commits。禁止泄露凭据、私人路径和保密信息。
- 标签为 `0.2.0`，标题、正文和 EXE 文件名中的版本带 v。必须用同一次正式构建的 EXE 和词典包。不得重命名 ZIP 或仅修改旧版 EXE 文件名。不要上传 `patches.zip`、`icon.png`、`.mygo-files`、调试或本机测试产物。
- 发布构建使用 `build.ps1`。保留 HTTPS、摘要验证、缓存及离线包支持。缓存路径为 `%LOCALAPPDATA%\AgentToCN\dictionaries\`。测试时隔离 `LOCALAPPDATA`、`APPDATA`、`USERPROFILE`、`CLAUDE_CONFIG_DIR`，不要关闭用户真实应用或改动其配置。
- 上一轮完整体积对比和功能记录可用 `git show d8ba245:HANDOFF.md` 查看。GitHub 上已发布的 0.1.0 附件大小与本地复建基线不同，对外说明时注明比较对象。
