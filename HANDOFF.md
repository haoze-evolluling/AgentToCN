# AgentToCN 0.2.0 交接记录

本轮按用户最新要求停在交接。保留上游 Claude Desktop 的现有实现，保留工作区内 6 个文件的修改，仅提交本交接文档。没有推送、打标签、创建草稿或发布附件。

## 1. 当前总目标与验收标准

原目标是沿用 [0.1.0 的发布格式](https://github.com/haoze-evolluling/AgentToCN/releases/tag/0.1.0) 交付 AgentToCN 0.2.0，并验证用户能在线获取词典、复用缓存和还原原版。当前只完成了本地版本与下载目录修正及部分验证，正式发布仍待处理。

| 项目 | 原定验收标准 |
| --- | --- |
| 仓库与分支 | `haoze-evolluling/AgentToCN` 的 `main`，标签指向经验证的发布提交 |
| 版本标识 | 标签为 `0.2.0`，标题为 `AgentToCN v0.2.0`，正文仅一行 `v0.2.0` |
| 发布状态 | 公开正式版、Latest |
| 附件 | Windows x64 的 `AgentToCN-v0.2.0.exe` 及 Antigravity、Capy、Claude Code、Claude Desktop 各一个词典 ZIP，共五件 |
| 一致性 | EXE 版本、内嵌清单和下载目录一致，附件名称、大小、SHA-256 与实际文件逐一匹配 |
| 功能 | 隔离配置、无预置 ZIP、空缓存，使用模拟 Claude Code npm 文件验证首次下载、缓存命中和还原后文件一致 |

## 2. 已完成改动清单

写入本交接前，本地 `main` 为 `1a71968`，领先 `origin/main`（`5b98ab7aabe9`）4 个提交。提交本文件后会再增加一个文档提交。此前 `f34ad9a` 已完成内嵌资源压缩，`d8ba245` 已完成 19 份 JSON 拆分、四目标词典下载与缓存，无需重新实现。

以下 6 个文件均为本轮修改，**保留在当前工作区，未暂存、未提交**。仅拉取 Git 提交无法取得这些修改。请在当前目录接手，先核对差异。

| 路径 | 实际修改 |
| --- | --- |
| `src/internal/dict/manifest.go` | `BaseURL` 默认使用无 `v` 的标签目录，仍接受带 `v` 的版本输入。自定义目录和原有校验规则保持不变。 |
| `src/internal/dict/manifest_test.go` | `TestBaseURL` 覆盖 `0.2.0` 和 `v0.2.0` 生成同一地址，并验证显式指定的目录不会被版本覆盖。 |
| `src/mygo.json` | `version` 更新到 `0.2.0`。 |
| `src/app.go` | `appVersion` 更新到 `0.2.0`，`appVersionLabel` 引用 `appVersion`。 |
| `src/ui_view_test.go` | `TestDashboardView` 的显示版本断言改为 `0.2.0`。 |
| `README.md` | 更新版本示例、词典默认目录及版本同步说明。 |

已通过 `git diff --quiet HEAD -- src/internal/patcher src/patches` 确认补丁实现和上游资源无改动。讨论过的 Claude Desktop 行为变更没有写入代码。

## 3. 已运行验证与真实结果

- 在仓库根目录执行了 `git fetch origin --tags`、`git log --oneline origin/main..HEAD`、`git ls-remote` 和 `gh release list`。核对时远端仅有 `0.1.0`，没有发现 `0.2.0` 标签或 Release。上一版标题、正文和单个 EXE 的命名已通过 `gh release view 0.1.0` 核实。
- 在 `src/` 先修改测试，再执行 `go test -count=1 -run '^TestBaseURL$' ./internal/dict`。两个输入均复现错误目录 `/releases/download/v0.2.0`。修复后期望目录为 `/releases/download/0.2.0`。
- `go test -count=1 -v ./internal/dict` 和 `go test -count=1 -tags=packed -v ./internal/dict` 均通过，覆盖地址、缓存修复、版本变化、异常响应、重定向、大小限制和超时。
- `go vet pack_patches.go patches.go` 和 `go mod tidy -diff` 均退出 0，模块文件无差异。
- `go test -run '^TestDashboardView$' -count=1 -v .` 已收取后台进程的最终结果，测试通过，退出 0。
- `git diff --check` 通过。Git 提示两个词典 Go 文件下次检出时会转为 CRLF。`gofmt -l` 列出 `app.go` 和 `ui_view_test.go`，两者工作区均为 CRLF。本轮未对整文件做格式化。
- 本轮未执行全量测试、MyGo 检查、JS 引擎回归或正式构建。`src/out/release-0.2.0/` 尚不存在。未验证实际发布附件、公开下载、隔离 EXE 安装还原或四款真实应用。旧版构建和此前的模拟测试不能作为本版验收结果。

## 4. 未完成事项与下一步第一条指令

1. 在原工作区先执行 `git status --short --branch`，再执行 `git diff -- README.md src/app.go src/mygo.json src/ui_view_test.go src/internal/dict/manifest.go src/internal/dict/manifest_test.go`。确认上述 6 个文件的改动仍在，避免覆盖或重复修改。
2. 核对用户对上游逻辑的最新要求。既有 Claude Desktop 流程涉及第三方程序签名验证和资源完整性检查，本轮没有更改这些行为。用户要求保留原实现。有关发布范围与签名验证的分歧仍未解决，接手时先说明边界，不要自行移除、替换或调整上游实现。
3. 用户本轮最后要求仅交接。后续先明确允许继续的范围，再决定如何处理这 6 个文件和未完成的验收。当前没有可标为已验证的发布提交或产物。

## 5. 关键约束与已排雷结论

- 按根目录 `AGENTS.md` 在当前分支工作，不使用 worktree。代码文件不超过 1000 行，只提交已完成且相关的修改，提交信息使用中文 Conventional Commits。
- 用户已明确要求保留既有上游逻辑。此前关于修改签名验证相关行为的讨论已被用户后续要求取代。本次交接不代表授权公开发布。
- 版本标签不带 `v`，标题、正文与 EXE 文件名中的版本带 `v`。单独传入 `-Version` 无法同步界面版本。
- 保护真实用户环境。功能测试需隔离 `LOCALAPPDATA`、`APPDATA`、`USERPROFILE` 和 `CLAUDE_CONFIG_DIR`，不关闭真实应用，不写入用户配置。不要记录凭据、个人路径或其他敏感信息。
- 更早的体积对比与历史验证见 `d8ba245` 的 `HANDOFF.md`。该记录仅供对照，旧输出目录及其中的 0.1.0 文件均保留原状。
