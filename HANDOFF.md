# AgentToCN 0.2.0 发布记录

AgentToCN 0.2.0 已按 [0.1.0](https://github.com/haoze-evolluling/AgentToCN/releases/tag/0.1.0) 的发布格式完成发布，并保留既有 Claude Desktop 上游实现。

## 1. 发布信息

- 发布地址：https://github.com/haoze-evolluling/AgentToCN/releases/tag/0.2.0
- 标签：`0.2.0`，指向提交 `9a56659aca2cff7e77931237cd55134ec4794a7f`
- 标题：`AgentToCN v0.2.0`
- 正文：`v0.2.0`
- 状态：公开正式版、Latest

| 附件 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `AgentToCN-v0.2.0.exe` | 14,674,944 | `028546b40e56421ccc8ba0f242bc1be210e3b3b35fc942196364d788683ea8a8` |
| `AgentToCN-antigravity-bdbe2048e1354483b5ae4397152687c9b12c7c2cfe3d1f4b5b7d26cf742bb62d.zip` | 177,475 | `bdbe2048e1354483b5ae4397152687c9b12c7c2cfe3d1f4b5b7d26cf742bb62d` |
| `AgentToCN-capy-3dd5a94fea6cb0facaa81975330626698e2b2c29e1dd215f792da6862bf926ed.zip` | 145,289 | `3dd5a94fea6cb0facaa81975330626698e2b2c29e1dd215f792da6862bf926ed` |
| `AgentToCN-claude-code-c228cd78604b4e4593165cc9ccce0d304161eed2f26461d1a5fddd0195ad5c59.zip` | 192,741 | `c228cd78604b4e4593165cc9ccce0d304161eed2f26461d1a5fddd0195ad5c59` |
| `AgentToCN-claude-desktop-072a4b2b1632f993a02d5f2dfbb059f2f03dbea3e9a2ef879bc3e2f65a6dba6d.zip` | 2,438,462 | `072a4b2b1632f993a02d5f2dfbb059f2f03dbea3e9a2ef879bc3e2f65a6dba6d` |

EXE 内嵌清单的 `BaseURL` 为 `https://github.com/haoze-evolluling/AgentToCN/releases/download/0.2.0`，四个词典包的名称、大小和 SHA-256 与上表一致。

## 2. 本轮改动

- `9a56659` `fix: 修正 0.2.0 版本标识与词典默认下载目录`：`dict.BaseURL` 默认使用不带 `v` 的标签目录并兼容带 `v` 的版本输入；同步 `src/mygo.json`、`src/app.go`、`src/ui_view_test.go`、`manifest_test.go` 与 `README.md` 到 0.2.0。
- 更早提交 `f34ad9a`、`d8ba245` 已完成内嵌资源压缩、19 份 JSON 拆分与四目标词典按需下载和缓存。
- 未修改 `src/internal/patcher` 与 `src/patches` 下的 Claude Desktop 上游实现：`Claude.exe` 完整性哈希同步、`cowork-svc.exe` 签名校验分支修补、`app.asar` 与 `ion-dist.asar` 就地改写均保持原样。

## 3. 已执行验证

- `build.ps1 -Platform windows/amd64 -Out out/release-0.2.0` 完整流程通过：Go 单元测试、MyGo vet、Antigravity 引擎 89/89、Capy 引擎 74/74；生成 14,674,944 字节 x64 EXE 与四份词典 ZIP。
- `go test -count=1 ./...` 与 `go test -count=1 -tags=packed,mygo_nowebview ./...`（指向发布词典目录）全部通过；`go vet pack_patches.go patches.go`、`go mod tidy -diff` 退出 0。
- 公开下载五个附件均返回 HTTP 200，文件大小与 SHA-256 和本地发布产物逐一匹配；EXE 文件版本为 `0.2.0`。
- 隔离环境运行公开下载的 `AgentToCN-v0.2.0.exe` 验证 Claude Code 模拟 npm 文件：首次在线下载词典并写入缓存，二次安装命中缓存，还原后 `cli.js` 与原文件一致。
- 隔离环境复制真实 Claude Desktop 19.56994.1.0 安装目录并从官方备份还原为干净状态后验证：在线下载 claude-desktop 词典、汉化前端 432 个文件共 2,523 处替换、更新 9 个运行时覆盖层、写入 `ion-dist/i18n/zh-CN.json` 与 `resources/zh-CN.json`、合并 `app.asar` 主进程词库 7,292 条、同步 `Claude.exe` 两处完整性哈希、修补 `cowork-svc.exe` 签名校验分支、写入隔离 `config.json` 的 `locale=zh-CN`；执行还原后 `app.asar`、`ion-dist.asar`、`cowork-svc.exe` 与 `claude.exe` 均与原始文件逐字节一致，中文资源移除，语言恢复为 `en-US`。真实安装目录未被修改。
- 真实 19.56994.1.0 副本上斜杠命令菜单补丁因未匹配唯一锚点被跳过，日志与上游安装器一致，其余流程正常完成。

## 4. 说明

- 本次发布仅包含 Windows x64 主程序，与 0.1.0 一致；ARM64 未构建发布。
- 词典缓存位于 `%LOCALAPPDATA%\AgentToCN\dictionaries\`；安装前需退出 Claude Desktop，真实应用升级后重新执行安装即可。
