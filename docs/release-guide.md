# 发布流程

> 本项目已获长期发布授权（见补充指南 0.3）：推送到 `main` 的改动验收通过后直接按 SemVer 递增版本并发布；主版本升级、破坏性变更等例外仍须先确认。本指南的“手动”指由已授权的 Agent 执行，不再逐次询问。

## 1. 发布前准备

1. 确认 `main` 分支测试与构建全部通过（CI 绿灯）。
2. 更新版本号：`Taskfile.yml` 的 `VERSION` 默认值、`main.go` 的 `var version`、`build/windows/info.json` 的 `file_version` / `product_version` / `FileVersion` / `ProductVersion`，四处保持一致（`vX.Y.Z` 去掉 `v`）。
3. 在 `docs/releases/vX.Y.Z/` 下准备五份发布说明（缺一不可，发布工作流会校验）：
   - `README.md`（简体中文，内容基准）
   - `README.en.md`
   - `README.es.md`
   - `README.zh-TW.md`
   - `README.ja.md`
4. 每份发布说明包含：顶部语言导航、新增功能、问题修复、优化改进、下载地址、安装说明、更新说明、安全提示。下载链接直接指向当前版本真实附件。
5. **更新说明必须按 `docs/releases/_shared/upgrade-migration-warning.md` 写旧标签清理迁移警告**（无论本版本是否新增数据库迁移）：已完成旧标签清理迁移的 v0.2.63 及后续版本不再重复执行；v0.2.62 或更早/尚未迁移的旧库首次打开会清理旧标签和任务标签关联，并重置按标签分组的清单；如需保留旧标签数据，在旧版「设置 → 数据 → 立即备份」→「校验」→ 将 `.db` 另存一份；旧备份恢复到新版不能承诺找回可见可用的标签，也不承诺降级/恢复路径。**禁止**“从 vX 及更早版本升级，数据不受影响”等整体数据安全声明。
6. 简体中文 `README.md` 是 GitHub Release 正文，必须包含「其他语言升级提醒」四条（English / Español / 繁體中文 / 日本語）；其余四个语言文件也各自保留本地化警告段。
7. 更新 `docs/releases/README.md` 的版本列表。
8. 运行本地强制项：`go test ./tools/releasecheck -count=1 -v`（等价 `task check:release-notes`）；它检查最新五语说明的必需警告要点、拒绝未限定的“数据不受影响”声明，并确认简体中文正文含另外四语要点。

## 2. 打标签与自动构建

```bash
git tag -a v0.1.0 -m "Todo Flow v0.1.0"
git push origin v0.1.0
```

标签推送后 `.github/workflows/release.yml` 依次执行：

1. 校验五语言发布说明与历史迁移警告（`tools/releasecheck`）及 Go/服务端测试；
2. Windows 构建、绿色版 zip、NSIS 安装包；
3. Linux/Windows 服务端二进制与 Docker 镜像构建校验；
4. 生成 `SHA256SUMS.txt`；
5. 创建 GitHub Release 并上传附件。

## 3. 发布后核对

- [ ] Release 中的附件名与发布说明中的下载链接一致；
- [ ] `SHA256SUMS.txt` 可下载且校验值匹配；
- [ ] 五语言说明链接指向同一标签下的文件；
- [ ] Release 正文（简体中文）包含历史迁移警告及「其他语言升级提醒」四条；
- [ ] Linux 服务端二进制可在 Docker 外部运行、镜像可启动；
- [ ] 桌面端从安装包安装后可启动、升级不丢数据。

## 4. 更新签名

客户端支持分离式 Ed25519 签名：构建时注入公钥后，只信任经过验签的 `SHA256SUMS.txt`，再按清单校验安装包哈希。

配置步骤（需要仓库管理员添加 Secrets）：

1. 本地生成 Ed25519 私钥（32 字节种子），立即备份，不提交、不写入日志。
2. 仓库 Secrets：
   - `UPDATE_SIGNING_KEY`：base64 编码的 32 字节私钥种子；
   - `UPDATE_PUBLIC_KEY`：base64 编码的公钥（同时用于构建客户端）。
3. 提交并推送 `vX.Y.Z` 标签。发布工作流在生成 `SHA256SUMS.txt` 后自动执行：
   `go run ./tools/sign-update -in bin/SHA256SUMS.txt -out bin/SHA256SUMS.txt.sig`
   并把 `.sig` 随 Release 上传；构建客户端时通过 `-X .../app/update.PublicKeyBase64=<公钥>` 注入。
4. 客户端下载更新时：若配置了公钥，必须先成功验签，否则拒绝安装；未配置公钥时只校验 SHA256，并在设置中心如实显示“未配置签名公钥”。

本地手动签名与验签：

```bash
UPDATE_SIGNING_KEY=<base64 seed> go run ./tools/sign-update -in bin/SHA256SUMS.txt -out bin/SHA256SUMS.txt.sig
go test ./app/update/ -run 'TestVerify' -v
```

在完成上述步骤前，不得对外宣称“已签名”或“签名已验证”。
