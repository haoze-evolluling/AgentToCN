# AgentToCN 体积优化验收记录

## 1. 当前总目标与验收标准

按用户确认的方案 C 和随后追加的 Capy 拆分要求，四个目标各自按需获取词典，减小 Windows 便携版 EXE，并以实际发布构建、安装与还原、下载与缓存、离线行为和字节数对比验收。本地验收已完成，未上传、推送或创建 Release。

## 2. 已完成改动清单

第一轮提交 `f34ad9a` 引入 Zstandard 压缩的内嵌 ZIP 和原生 UI 构建标签，x64 从 26,428,928 降至 17,547,264 字节。本轮沿用相同工具链和发布参数。

| 路径 | 本轮改动 |
| --- | --- |
| `src/pack_patches.go`、`src/build.ps1`、`.gitattributes` | `dictionaryTarget`、`pack` 分离 19 份 JSON。内嵌 ZIP 注释记录下载目录、各包大小及 SHA-256。固定现有词典换行格式。构建参数 `-DictionaryBaseUrl` 可覆盖默认 GitHub Releases 目录。 |
| `src/internal/dict/manifest.go`、`src/app.go` | `Manifest`、`Pack`、`BaseURL` 管理资源清单、文件名及下载地址，仓库链接共用 `Repository`。 |
| `src/internal/dict/cache.go`、`src/internal/dict/download_windows.go`、`src/go.mod` | `Manifest.Load`、`saveCache`、`download` 实现缓存、EXE 同目录导入、WinHTTP 下载、超时与长度限制、校验和临时文件替换。已有的 `golang.org/x/sys` 改为直接依赖。 |
| `src/patches_packed.go`、`src/internal/patcher/targets.go` | `packedFS.ForTarget` 按本次安装合并 ZIP 目录索引。`ApplyPatchFor` 先准备词典，再执行关闭进程、提权、备份及写入。GUI 与 CLI 共用此入口。 |
| `src/patches/capy/capy-zh.js`、`main_patch.js`、`renderer-zh-CN.json`、`rules-zh-CN.json`、`native-zh-CN.json`、`src/internal/patcher/capy.go` | Capy 渲染层、动态规则、主进程标签和文案移入三份 JSON。`capyScripts` 在安装前组装内嵌模板。 |
| `src/patches_packed_test.go`、`src/internal/dict/cache_test.go`、`src/internal/dict/manifest_test.go`、`src/internal/patcher/capy_test.go`、`src/scripts/test_capy_engine.js` | 覆盖本机 HTTP、缓存、离线失败保护、四目标离线安装还原、Capy 词典组装与动态规则。 |
| `README.md`、`HANDOFF.md` | 使用、构建、分发说明与验收结果。 |

## 3. 已运行验证与真实结果

Windows x64，Go 1.27.4，Node.js 26.13.1。从 `src/` 运行。

| 产物 | 优化前（字节） | 优化后（字节） | 减少 |
| --- | ---: | ---: | ---: |
| Windows x64 EXE | 17,547,264 | 14,674,944 | 2,872,320（16.37%） |
| Windows ARM64 EXE | 16,166,912 | 13,290,496 | 2,876,416（17.79%） |
| 内嵌 patches.zip | 3,579,991 | 626,639 | 2,953,352 |

x64 使用本轮开始和结束时的 `./build.ps1` 实测值。ARM64 使用上一轮记录为基线，本轮执行 `./build.ps1 -SkipPreload -SkipTests -Platform windows/arm64`，仅完成交叉构建与清单校验。

| 目标 | 首次下载及压缩缓存各占（字节） | x64 EXE 加单包（字节） |
| --- | ---: | ---: |
| Antigravity | 177,475 | 14,852,419 |
| Capy | 145,289 | 14,820,233 |
| Claude Code | 192,741 | 14,867,685 |
| Claude Desktop | 2,438,462 | 17,113,406 |
| 全部 | 2,953,967 | 17,628,911 |

以上为文件长度，不计 HTTP 头、文件系统分配单元、应用安装文件或备份。缓存命中时请求次数与下载量均为零。若四包全部下载，EXE 与词典合计比旧版多 81,647 字节。

- `./build.ps1` 完整通过，包含 Go 测试、MyGo vet、Antigravity 89/89、Capy 74/74。重复打包内容相同。核对两份 EXE 内嵌清单、默认下载目录及四包 SHA-256，全部匹配。
- `go test -count=1 ./...` 与 `go test -count=1 '-tags=packed,mygo_nowebview,mygo_noinspector,mygo_nodownload' ./...` 四个包均通过。逐字节比对 106 个资源。四目标在隔离目录完成发布版资源离线安装，删除缓存后还原核心文件，验证 404 失败时目标目录无变化。
- 本地 HTTP 测试通过，覆盖首次下载、缓存命中、校验失败、超长或截断响应、重定向、超时、断网、缓存修复、版本替换与离线包导入。
- 自定义 `-Version 0.1.1 -DictionaryBaseUrl` 临时构建配合本机服务器，用 x64 EXE 对模拟 Claude Code npm 安装执行帮助、缓存清理、错误摘要、安装、重复安装、服务器关闭后更新、无缓存还原、断网首次失败及 EXE 旁导入，均通过。未操作用户的真实应用或配置。
- 与拆分前的 Capy 资源比对，8553 个静态词条、138 条动态规则、330 个原生标签、35 个角色及 375 个原生菜单样例一致。
- `go vet pack_patches.go patches.go`、发布标签下 `go vet`、`go mod tidy -diff`、Windows PowerShell 5.1 调试构建均通过。无遗留测试失败。

## 4. 未完成事项与下一步第一条指令

本轮授权范围内的开发与验证已完成。若用户随后要求正式发布，先确认发布版本，检查 `src/out/dictionaries/` 与 EXE 的版本及资源清单，再按授权将对应的四个 ZIP 原样发布到相同版本的 GitHub Release 并实测公网下载。目前没有上传资源，离线使用请把配套 ZIP 原样放在 EXE 同目录。尚未进行真机 ARM64 运行或四款真实应用的完整安装验证。

## 5. 关键约束与已排雷结论

- 遵守 `AGENTS.md`。当前分支直接开发，不用 worktree。只提交相关已完成的改动。生成物在 `src/out/` 和 `src/patches.zip`，无需提交。
- 使用 Go `net/http` 的试验版 x64 为 16,603,136 字节，改用系统 WinHTTP 后进一步减少 1,928,192 字节。保持证书校验，公网下载只允许 HTTPS，明文 HTTP 仅用于本机回环测试。
- 缓存位于 `%LOCALAPPDATA%\AgentToCN\dictionaries\<目标>.zip`。同一目标仅保留一份，按摘要识别版本。失效时先检查离线包，再请求服务器。不要让启动、还原或清理应用缓存依赖词典。
- 脚本、插件配置与上游许可仍内嵌。调试构建直接内嵌源资源。修改词典后执行 `./build.ps1`，或先执行 `go run pack_patches.go patches.go` 再运行带 `packed` 标签的测试。
