# Todo Flow 项目上下文与交接总结

> 生成时间：2026-12-07（Asia/Shanghai）
> 仓库：`C:\Users\Administrator\Desktop\project\todo-flow`
> GitHub：`https://github.com/TaoJinGe/todo-flow`（公开）
> 正式版本：`v0.1.0`（2026-12-08）、`v0.1.1`（2026-12-09，安装程序改造）、`v0.1.2`（2026-12-09，安装程序修复），说明见 `docs/releases/`
> 最新提交：以仓库 HEAD 为准（发布对应提交 `bf24a81`）
> 当前状态：功能与验证完成，GitHub Actions 云端 CI 全绿（5/5），v0.1.0 已发布；仅 Docker 容器实跑与 macOS/Linux/ARM64 实机运行仍受外部条件限制。
> 安全/完整性未完成项与回归清单见 `docs/known-issues.md`。

## 1. 项目目标

从零开发一款可日常使用的桌面待办/时间管理软件 Todo Flow，作为滴答清单/TickTick 的替代：

- Wails 3 + Go + SQLite 桌面端
- Vue 3 + TypeScript + Vite + Pinia + Vue I18n 前端
- Go + Gin + PostgreSQL 同步服务端（Docker 部署）
- 浏览器 Web 客户端（IndexedDB 本地优先）
- 五语言界面与五语言 README
- 文件索引、功能链路索引、TODO 清单、CI 与发布配置
- 所有功能真实可用，不造假数据、假按钮、假设置

项目属性：桌面软件 / Web 应用 / 后端服务；SEO 禁用；新标签页导航禁用；GitHub 文档国际化启用；安装包发布启用；自动更新启用；界面国际化启用。

## 2. 当前交付状态

### 已完成并可验证

- Windows 桌面端完整可用：任务、子任务、清单/文件夹、标签、优先级、日期/时间、重复、提醒、附件、回收站
- 列表 / 看板 / 日历 / 四象限四种视图，拖拽排序、跨列移动、日历改期、象限覆盖
- 全局快捷键（默认、录制、单项禁用、恢复默认、冲突回退）
- 托盘菜单全部命令、单实例、开机自启、关闭/最小化/启动方式、置顶、窗口状态
- 系统通知、提醒调度、免打扰延迟补发、专注悬浮窗
- 专注（番茄/正计时/倒计时）、习惯打卡、统计趋势
- 设置中心 13 类、94 个设置键全部有真实读取方
- 备份/恢复、自动备份、JSON/CSV/ICS 导入导出、滴答清单 CSV、导入失败整体回滚、CSV 去重
- Web 客户端：登录/注册、IndexedDB 本地优先、离线队列、恢复同步、同步冲突提示
- 服务端：Argon2id、JWT、设备管理、幂等 push、游标 pull、LWW、墓碑、Docker/Compose
- 五语言界面、五语言 README、Web 客户端文档
- Windows 安装包（NSIS）、绿色版 zip、服务端二进制、SHA256SUMS
- 四类索引：4 ROOT_MAP / 66 TREE_MAP / 3 FLOW_ROOT / 17 FLOW_TREE（约 99 个 FLOW_ID）
- CI 与 Release 工作流（actionlint 通过；云端 CI 已全绿运行）
- 正式发布 `v0.1.0`：Windows 安装版/绿色版、服务端 Windows/Linux 二进制、`SHA256SUMS.txt` 共 5 个附件，五语言发布说明

### 未完成 / 受外部条件阻塞

- Docker 容器实际启动、镜像实际构建（本机无 Docker CLI）
- macOS/Linux/ARM64 实机运行（仅交叉编译通过）
- 更新签名密钥未配置（代码与工具已完成，仓库无 Secret）
- 少量人工验收：托盘语言/同步状态图标、通知权限拒绝、同列手动拖拽边界

## 3. 技术栈与运行环境

| 项 | 版本/位置 |
| --- | --- |
| OS | Windows 10 19045 |
| Go | 1.26.4（CGO_ENABLED=0） |
| Wails | v3.1.0 |
| WebView2 | 158.0.4370.61 |
| Node | v24.x |
| 前端 | Vue 3 + TS + Vite + Pinia + Vue I18n |
| 桌面数据库 | SQLite（`modernc.org/sqlite`，WAL） |
| 服务端 | Go + Gin + pgx v5 + PostgreSQL 16/17 |
| PostgreSQL 本地 | `C:\Program Files\PostgreSQL\16\bin`（系统服务运行中） |
| NSIS | `C:\Program Files (x86)\NSIS` |
| Docker CLI/Compose | 已通过 winget 安装 Compose v5.8.1；无 Docker 守护进程 |

Go 构建需设置：

```powershell
$env:GOPROXY="https://goproxy.cn,direct"
$env:GOSUMDB="off"
```

## 4. 目录与关键文件

```text
main.go / cli.go / app_options.go / shortcuts_guard.go
app/
  platform/   窗口、托盘、快捷键、自启、通知、DPAPI、悬浮窗、语言
  store/      任务/清单/标签/习惯/专注/统计/设置/changes/同步应用
  service/    Wails 绑定服务
  sync/       同步协议、客户端、引擎、自动同步、冲突
  reminder/   提醒调度
  backup/     备份、恢复、JSON/CSV/ICS 导入导出、回滚
  update/     检查更新、下载、Ed25519 验签
  db/         连接、迁移、WAL
frontend/
  src/platform/desktop.ts     桌面适配器（Wails 绑定）
  src/platform/web/           Web 适配器（IndexedDB/同步协议）
  src/views/                  页面
  src/components/             布局/任务/看板/日历/设置/Web
  src/locales/                五语言资源
server/                       Go module（cmd/server, internal/*）
docker/                       Dockerfile.server、compose、.env.example
scripts/ui-smoke.mjs          CDP 界面冒烟（28 项）
scripts/sync-e2e/main.go      双设备同步 e2e
scripts/checksums.ps1         发布校验
tools/gen-web-schema         生成 Web 设置 schema
tools/sign-update            Ed25519 发布签名
docs/                        架构、同步协议、Web、发布、索引、TODO
```

关键文档：

- `docs/architecture.md`：架构、数据模型、设置、同步、平台差异、实测记录
- `docs/sync-protocol.md`：同步协议
- `docs/frontend-contract.md`：前端契约
- `docs/web-client.md`：Web 客户端使用与限制
- `docs/research.md`：竞品与许可证调研
- `docs/release-guide.md`、`docs/releases/README.md`：发布流程
- `docs/server-deployment.md`：服务端部署
- `docs/todo/`：总任务与 11 个子任务；`docs/todo/completed/` 归档
- `docs/root` / `docs/tree` / `docs/flow-root` / `docs/flow-tree`：四类索引

## 5. 架构要点

- 桌面端本地 SQLite 为事实源，所有写操作同时写 outbox（`changes` 表）。
- 同步：记录级 LWW + 墓碑 + `hard` 硬删除 + 幂等 mutationId + 游标 pull。
- 设置 schema 权威在 Go（`app/settings/schema.go`），Web 通过 `tools/gen-web-schema` 生成 JSON 镜像。
- Web 端不新增后端 CRUD：任务/清单/设置写入 IndexedDB + outbox，按同步协议推拉。
- 平台判定：WebView2 `window.chrome.webview`、WebKit `messageHandlers`、`wails.localhost`；避免 Wails 异步注入 `_wails.environment` 误判。
- Wails 事件回调参数是 `WailsEvent`，桌面适配器统一解包 `event.data`。
- 提醒：调度器 30 秒扫描；DND/通知关闭时**不消费**提醒，恢复后补发；触发后写 `sent=1` 并记录 outbox。

## 6. 真实验证证据

### 性能

- 5000 任务：列表查询 79 ms，搜索 2 ms
- 冷启动 538 ms；快捷键响应约 125 ms
- 隐藏窗口 10 秒 CPU 增量 0 ms，工作集约 40 MB

### 桌面 UI

- `scripts/ui-smoke.mjs` 28 项全部通过：11 个路由、五语言切换、深色主题、侧栏折叠、看板/列表切换、快速添加、详情、完成
- 看板：任务跨列拖拽、列头排序、列折叠（56px）、隐藏空列（4→2→4）
- 列表：手动拖拽排序刷新后保持
- 设置：搜索“主题”出现“外观”；恢复本页默认不丢任务；默认页面/清单/视图重启生效
- 时区：关闭跟随系统后应用 `America/New_York`（单测）
- 工作时间：周视图 5 条工作时间带、周末置灰、09:00–18:00 高亮 432px
- 快捷键：录制 `Ctrl+Alt+J`、单项清除、恢复默认均即时重注册

### 时间管理与通知

- 提醒：到期后 7 秒写 `sent=1`，Windows 通知中心出现“任务提醒 + 任务标题”
- DND：窗口内 `sent=0`；关闭 DND 后 30 秒内补发 `sent=1`
- 系统通知：`wpndatabase.db` 中查到 `Todo Flow / 任务提醒` Toast
- 日历拖拽：00:10 → 10:00，刷新保持
- 四象限拖拽：移动到“重要不紧急”，刷新保持
- 习惯：创建/打卡 1/1、连续 1 天、累计 1 次
- 专注：1 分钟番茄完成，`focus_sessions` +1

### 数据

- UI 备份生成快照；UI 恢复成功，18 个任务保持
- 自动备份：`last_backup=2020` 启动后备份文件 4→5
- JSON 导出 20033 字节（18 任务/1 习惯）
- CSV 导入：预览 1 条，确认后落库
- ICS 导出：Python `icalendar` 独立解析出 16 个 VEVENT
- ICS 导入：Python 生成的事件导入为任务，日期 2026-12-09 正确
- 批量完成 2 项后撤销，待办数 15→17

### 同步

- 双设备 e2e（真实 PostgreSQL + 服务端）：注册/推送/拉取/墓碑/幂等全部通过
- 桌面端设置中心对真实服务端注册/登录/手动同步，PostgreSQL `entities` 查到任务
- Web 登录/创建/刷新/同步：真实服务端下 2 条任务落库
- Web 离线：断网 outbox=1、服务端仍 1 条；恢复后 outbox=0、服务端 2 条
- 冲突：本地离线编辑 + 第二设备较新版本 → Toast“同步冲突 1 条”，采纳服务端标题并即时刷新详情

### 构建与发布

- NSIS 安装包静默安装 → 启动（标题 Todo Flow）→ 卸载
- 绿色版 zip、SHA256SUMS
- 交叉编译：darwin amd64/arm64、linux amd64/arm64、windows arm64（仅编译）
- Ed25519 签名工具与验签单测通过
- `actionlint` 通过；`docker compose config` 通过

## 7. 本轮修复的关键缺陷（防止回归）

1. Wails 事件未解包 `WailsEvent.data` → 托盘导航、通知、同步状态、提醒事件失效
2. WebView2 不支持 `window.prompt` → 导入“选择文件”无反应；改为原生 `PickImportFile`
3. 桌面/浏览器判定误判 → 依据 WebView2/WebKit 标记
4. DND/通知关闭时先标记 sent 再发通知 → 提醒永久丢失；改为压制期间不消费
5. 同步冲突后详情不刷新 → 补发 `tasks:changed` + `reloadSelection` + 标题 watcher
6. Web 冲突路径未广播刷新事件
7. 导入失败无整体回滚 / CSV 重复 → `ApplyWithRollback` + 标题+日期去重
8. 删除墓碑缺 `hard`、设备列表解码、登出未吊销等（更早已修）

## 8. 阻塞条件（需要用户处理）

### Docker

尝试过：

- 安装 Docker Compose CLI（winget）
- `docker compose config` 通过
- 安装 WSL2 内核 MSI：返回 **1603**
- 解包 kernel 并配置 `.wslconfig`：`wsl --import` 仍失败
- 检查：无管理员权限；CPU 虚拟化固件/SLAT 不可用

结论：本机无法运行 Docker 守护进程；需一台可运行 Docker 的机器或远程 Docker 主机。

### GitHub Actions

- 仓库已设为公开，Actions 使用免费额度，云端运行已打通。
- 提交 `bf24a81` 上 CI 五个 job 全部通过：Go 测试与静态检查、服务端测试、前端类型检查/测试与构建、跨平台交叉编译、Windows 桌面端构建。
- 修复过的两处 CI 环境问题：
  1. `go` job 原跑 ubuntu，`go vet` 需要 GTK4/WebKitGTK → 迁到 `windows-latest`，并在 job 内先构建前端（`go:embed all:frontend/dist`）。
  2. Windows 检出 `core.autocrlf=true` 把源码转成 CRLF，`gofmt -l` 因此把**每个** Go 文件判为未格式化 → 在 `.gitattributes` 按类型显式声明 `eol=lf`（可覆盖 autocrlf），并已用真实克隆复现验证。
- `frontend`/`cross` job 使用仓库内随源码一起提交的 `frontend/bindings/`，不再安装 Wails CLI，避免 Ubuntu 缺 GTK 依赖。

### Release

- `v0.1.0` 已正式发布：https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.0
- 发布方式：按补充指南 14.2.1，先尝试 GitHub Actions；此前 Actions 因账户计费被阻塞，故先按“本地等价构建”完成全部校验与产物，等 Actions 恢复并全绿后打标签发布。标签 `v0.1.0` 指向 CI 全绿提交 `bf24a81`。
- 附件 5 个，字节数与本地一致，下载后 SHA-256 与 `SHA256SUMS.txt` 逐条比对一致：
  - `todoflow-0.1.0-windows-amd64-setup.exe`（NSIS，VersionInfo 0.1.0）
  - `todoflow-0.1.0-windows-amd64.zip`
  - `todoflow-server-linux-amd64`
  - `todoflow-server-windows-amd64.exe`
  - `SHA256SUMS.txt`
- 发布说明：`docs/releases/v0.1.0/` 五份（中/英/西/繁/日），正文含新增功能、问题修复、优化改进、下载地址、安装说明、更新说明、安全提示，下载地址为指向真实附件的直链。
- 发布时临时禁用 Release 工作流避免与本地发布竞争，发布完成后已重新启用；`.github/workflows/release.yml` 仍负责后续 tag 的自动发布。
- 更新包签名密钥仍未配置，发布说明中已如实声明“未签名”。

## 9. 继续任务时的建议顺序

1. 用户提供 Docker 环境 → 运行 `docker compose up -d --build`，验证健康检查/Web 登录
2. 人工收尾：托盘语言/同步状态图标、通知权限拒绝、macOS/Linux 实机
3. 配置更新签名密钥 → 后续版本改为已签名发布
4. 可选增强：PWA/Service Worker、Go 错误码本地化、智能清单更多规则

## 10. 常用命令

```powershell
# 依赖/构建
$env:GOPROXY="https://goproxy.cn,direct"; $env:GOSUMDB="off"
wails3 generate bindings -ts -i -clean=true
cd frontend; npm run build; cd ..
go build -tags production -trimpath -ldflags "-w -s -H windowsgui" -o bin/todoflow.exe .

# 测试
go test ./... -count=1
cd server; go test ./...; go build -trimpath -o ..\bin\todoflow-server.exe ./cmd/server
cd frontend; npx vue-tsc --noEmit; npx vitest run; npm run build

# UI 冒烟
$env:TF_DEBUG_CDP="1"; Start-Process .\bin\todoflow.exe
node scripts\ui-smoke.mjs

# 打包（需 NSIS 在 PATH）
$env:Path="C:\Program Files (x86)\NSIS;"+$env:Path
wails3 task windows:create:nsis:installer ARCH=amd64
wails3 task package:zip
wails3 task checksums
```

服务端本地运行：

```powershell
$env:DATABASE_URL="postgres://postgres@127.0.0.1:5432/todo_flow?sslmode=disable"
$env:JWT_SECRET="至少32字符的密钥"
$env:PORT="8080"
$env:ALLOW_REGISTRATION="true"
.\bin\todoflow-server.exe
```

## 11. 环境与操作注意事项

- PowerShell 禁止 `.ps1` shim 时用 `cmd /c "npm ..."` / `pnpm.cmd`
- go-task 内 `pwsh` 可能不在 PATH，Taskfile 已改用 `powershell`
- `wails3 task` 需要 PATH 含 NSIS 才能打安装包
- 本地测试数据位于 `%LOCALAPPDATA%\TodoFlow`（当前含 QA 数据：任务 22、清单 6、习惯 1、专注 2 等）；交付给最终用户前可清空
- 临时 PostgreSQL 测试集群使用 5543x 端口；服务端测试使用 1808x 端口；Web 预览 417x；Chrome CDP 933x
- 索引审计：`FILES=417 INDEXED=489 MISSING=0`（EXTRA 为索引文件本身）
- 单文件 ≤300 行；`settings-schema.json` 为生成文件例外

## 12. 项目规则提醒

- 修改前先读 `docs/AI_SYSTEM_RULES.md`、补充指南、相关 ROOT/TREE/FLOW 索引
- 改文件/按钮/API/状态后同步四类索引
- TODO 验证后才打钩；完成后归档到 `docs/todo/completed/`
- 新文件必须进入 TREE_MAP，否则审计 MISSING
- 提交信息用中文；正式发布已获长期授权（补充指南 0.3）：验证全绿后直接递增补丁版本、打标签并发布，不再逐次询问

## 13. 结论

Todo Flow 已具备日常使用的完整功能与可复现验证记录，Windows 安装包与服务端二进制已生成，`v0.1.0` 已正式发布且附件哈希可在下载后复核。GitHub Actions 云端 CI 已全绿。当前仅剩 Docker 容器实跑、macOS/Linux/ARM64 实机运行与更新签名密钥配置三项受外部条件限制。
## 14. 2026-12-07 审查修复追加

- 完成三轮只读审计（安全、前端体验、数据完整性），问题与状态见 `docs/known-issues.md`。
- 已修复：打开路径命令注入、附件路径穿越、远端设置越权、备份恢复源校验与 outbox/游标重置、更新校验/安装路径、同步 HTTPS/重定向、冲突强制应用、habit_log 同日合并、墓碑 updatedAt、删除清单迁移回收站任务、CSV 按清单去重、复制任务 outbox、重复实例去重。
- 前端修复：回收站刷新覆盖、备注切换落盘、请求竞态、弹层窄屏/Esc、快速添加防重复、看板日期本地化、12/24 小时制、托盘同步状态与语言。
- 单测新增：SafeJoin、附件/设置作用域、备份恢复、更新下载/安装路径、同步 URL、冲突应用、habit_log 合并、复制 outbox 等。
- 仍未完成的高优先级项见 known-issues 第 1 节（恢复并发隔离、refresh token 重放、外键/孤儿、ICS UID、亚秒时间戳）。

## 15. 滴答清单 UI 对齐（2026-12-07）

- 实测方式：Windows UI Automation + OCR + 鼠标点击本机 TickTick；基准见 `docs/todo/002-滴答清单UI复刻.md`。
- 已完成：白底/橙色主题、紧凑侧栏、顶栏搜索图标化、50px 任务行、38px 看板列头、浮动详情面板、五语言“未分组”。
- 已完成自定义分组全链路：SQLite v3/v4 迁移（`task_sections` + `tasks.section_id`）、分组 CRUD/排序、列表/看板按分组展示、列表与看板新建分组、任务落入分组、拖拽写 sectionId、备份恢复包含分组、`task_section` 同步实体、Web IndexedDB 分组。
- 验证：分组单测、列表新建分组/组内任务/拖拽到未分组后 SQLite 检查、UI 冒烟 28 项、索引 MISSING=0。
- 仍待：详情内部日期/时间段面板、62px 图标栏 + 浮层侧栏、分组重命名/删除 UI、Web 分组运行时验证、真实鼠标拖拽复核。

## 16. 品牌 logo 统一（2026-12-07）

- 唯一源文件：`frontend/src/assets/logo.svg`（蓝色圆角方块 `#5A97FF→#1B45C9`、白色对勾、半透明 flow 弧线）。
- 由该 SVG 经无头 Chrome 渲染 1024px，再用 Pillow LANCZOS 生成 16/24/32/48/64/128/256 七档并打包：
  - `build/appicon.png`（1024，用于应用/通知图标）
  - `build/windows/icon.ico`（多尺寸，用于窗口、任务栏、托盘、安装包）
- 界面侧：`frontend/src/components/common/AppLogo.vue` 内联同一组路径，用于 50px 图标栏、展开侧栏、Web 登录页；`frontend/public/logo.svg` 作为 favicon。
- 验证：exe 内嵌全部 7 档 ICO 与 appicon.png；安装包图标已提取确认为新 logo；主窗口左上角/标题栏/侧栏截图确认为新 logo；UI 冒烟 28 项通过。
- 注意：Windows 11 默认把新托盘图标放进“显示隐藏的图标”溢出区，需用户在任务栏设置里固定才常驻可见。

## 17. 正式发布 v0.1.0（2026-12-08）

- 发布地址：https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.0
- 标签：`v0.1.0`（annotated）→ 提交 `bf24a81`（该提交 CI 五项全绿）。
- 触发前置：CI 在 `bf24a81` 上完整通过；发布时临时停用 Release 工作流以避免与本地上传竞争，完成后恢复。
- 附件与本地构建逐字节一致（大小 + SHA-256 下载后复核）：

| 附件 | 大小（字节） | SHA-256 |
| --- | --- | --- |
| `todoflow-0.1.0-windows-amd64-setup.exe` | 9315257 | `9cd8ae1931cceb7110d559583d395084e5241efc9d35e5e8fcf19110da94d20e` |
| `todoflow-0.1.0-windows-amd64.zip` | 7483535 | `45b50acc99b8c4aa9c2670f2043608c38bd9bfab7ebd8d63e0d862bab601319d` |
| `todoflow-server-linux-amd64` | 19607714 | `3c201c15b7f30d85a299efcf2d5152c1ae1ec856bafb813b8501490b16a84569` |
| `todoflow-server-windows-amd64.exe` | 20148736 | `16b1697fd3dd9bb5dc7bfbf52777f9c1a8679f48e5c78f7e3afcf2c2a3734c94` |
| `SHA256SUMS.txt` | 402 | `6dbcc6956a85c27e53eea0a6708410560b8be7bfd6a862afea0fd219e47499b8` |

- 验证记录：5 条 `releases/download/v0.1.0/...` 直链均可下载；下载后 4 个二进制哈希与清单条目一致；`SHA256SUMS.txt` 本地/远端逐行相同；安装包 VersionInfo 为 `Todo Flow` / `0.1.0`。
- 未随版本发布：macOS/Linux 桌面端、Windows ARM64（仅交叉编译验证），发布说明已写明。
- 发布说明未宣称已签名更新；签名密钥仍未配置。

## 18. 安装程序改造：多语言与安装盘符（2026-12-09）

目标：安装界面不再全英文，支持选择安装语言与安装盘符，默认装到 `C:\Program Files (x86)\Todo Flow`。

改动文件（均在 `build/windows/nsis/`）：

- `project.nsi`：五语言 MUI；首个页面为语言选择；目录页替换 MUI 默认页；默认目录 `$PROGRAMFILES32\Todo Flow`；写入 `InstallLocation` 供升级沿用；卸载前 `SetOutPath $TEMP`，修复卸载后残留空目录。
- `lang_strings.nsh`：新增，五语言文案（语言页、目录页、WebView2 明细、平台/架构提示）。
- `install_lang_page.nsh`：新增，语言选择页。NSIS 语言表在向导创建时固定，页面内改 `$LANGUAGE` 不会重绘，因此选择与当前语言不同时以 `/TF_LANG=<id>` 重启一次安装器，新进程在 `.onInit` 里设语言；同语言（中文系统默认）不重启。
- `install_dir_page.nsh`：新增，目录页。枚举 A–Z 的真实盘符并调用 `GetDriveType`，只收固定盘(3)与可移动盘(2)（`subst` 盘与光驱不会出现）；切换盘符只替换盘符、保留 `\Program Files (x86)\Todo Flow`；显示目标盘真实可用空间；浏览按钮同步盘符下拉。

真实验证（本机 Windows，安装器为提权进程，自动化脚本同以提权方式驱动）：

- 编译：`makensis 3.13` 通过，5 个语言表，4 个页面。
- 语言页：中文标题“选择安装语言”、说明“选择安装时使用的语言。”、下拉含 简体中文/English/繁體中文/日本語/Español，按钮为“确定/取消”。
- 目录页：默认 `C:\Program Files (x86)\Todo Flow`；下拉列出 C:、E:（E: 为临时挂载的 VHD 固定盘，验证后已卸载删除）；切到 E: 后路径为 `E:\Program Files (x86)\Todo Flow`（仅盘符变化），可用空间随之从 4346 MB 变为 242 MB。
- 英文：语言页选 English 后以 `/TF_LANG=1033` 重启，标题变为 `Todo Flow Setup`、按钮 `Back/Next/Cancel`、目录页为 `Choose Install Location`。
- 安装：静默 `/S` 落到 `C:\Program Files (x86)\Todo Flow\todoflow.exe`（18,250,240 B），注册表 `DisplayName=Todo Flow`、`DisplayVersion=0.1.0`、`InstallLocation` 正确，开始菜单与公共桌面快捷方式生成。
- 卸载：静默卸载后目录、注册表、快捷方式全部清除（此前会残留空目录，已修）。
- 未做的事：安装包未做代码签名（仍如实标注未签名）；本次改造随 `v0.1.1` 正式发布（2026-12-09），`v0.1.0` 的附件保持原样未替换。

### 18.1 v0.1.1 发布后修复的安装器缺陷（2026-12-09）

- **现象 1**：在目录页用鼠标从下拉里选 `D:`，下拉已显示 `D:`，但左侧路径仍是 `C:\...`。
  根因：`CBN_SELCHANGE` 触发时组合框编辑区文本尚未更新，处理函数用 `WM_GETTEXT` 读到的是旧值 `C:`，于是算出与原值相同的路径、看起来"没反应"。
  修复：改为读取选中索引（`CB_GETCURSEL`），再按与填充时相同的枚举规则还原盘符；真实鼠标点击已复现并验证（C:↔E: 双向切换，路径仅盘符变化）。
- **现象 2**：下拉框文字可被划选变蓝，像可编辑输入框。
  根因：`nsDialogs.nsh` 的 `${NSD_CreateComboBox}` 使用 `CBS_DROPDOWN`（可编辑）。
  修复：改用 `nsDialogs::CreateControl` 以 `CBS_DROPDOWNLIST` 创建，文本不可编辑、不会被划选；点击展开列表、点选即切换。
- 验证：`bin/todoflow-amd64-installer.exe` 重新构建后，真实鼠标点击下拉项（不带任何合成消息）切换成功；静默安装/卸载仍正常（`todoflow.exe` 版本 0.1.1，卸载后目录与注册表清空）。
- 发布：上述修复已随 `v0.1.2` 正式发布（2026-12-09）；`v0.1.1` 的安装包保留但存在这两个缺陷，发布索引中已标注「请使用 v0.1.2」。
## 19. 界面精简与任务浮窗（2026-12-09）

- 侧栏主导航从 5 个入口（今天/最近七天/收集箱/明天/全部任务）精简为 1 个“待办”入口（跳转 `/all`），清单树与图标栏保持不变。
- 看板每列把已完成任务折叠到列底部：`已完成 N` 可展开，按 `completedAt` 倒序最多渲染 20 条；列头计数只统计未完成任务。
- 点击任务改为居中浮窗（560px，半透明遮罩 `rgba(17,20,26,0.28)`），支持关闭按钮、Esc 与点击遮罩关闭；不再是右侧窄面板。
- 后端修复：`inbox`/`today`/`tomorrow`/`next7` 视图此前把 `status='todo'` 写死、忽略 `IncludeCompleted`，导致看板永远拿不到已完成任务；已改为按 `IncludeCompleted` 决定。既有调用方只用到 `View:"all"`，行为不受影响。
- 发布：以上改动随 `v0.1.3` 正式发布（2026-12-09），5 个附件下载后 SHA-256 与清单一致。
- 验证：CDP 驱动真实桌面界面截图（侧栏仅 1 项、列底部“已完成 4”、浮窗与遮罩、Esc 关闭），`typecheck`/`vitest 61`/`go vet`/`go test ./app/...` 全部通过；测试期间勾选的两条任务已还原，数据库回到 `done=2 / todo=51`。
## 20. 勾选框改为圆角方形（2026-12-09，v0.1.4）

- 全局 `.checkbox` 由圆形（`border-radius: 50%`）改为 5px 圆角方形；未勾选为 1.5px 描边空框，悬停描边变主题蓝；勾选后为蓝底 + 白色对勾，与应用 logo 的方形圆角一致。
- 修复真实缺陷：`.checkbox` 内的 SVG 作为 flex 子项被压缩成 0 宽（`svgW=0`），导致勾选后只看到纯色方块；已加 `padding: 0` 与 `.checkbox svg { flex: none }`。
- 日历任务胶囊的小勾选框同步改为 4px 圆角方形。
- 验证：CDP 放大截图确认两种状态；`vue-tsc` 0 错误、生产构建通过、`go vet`/`go test ./app/...` 通过；随 `v0.1.4` 发布，下载后 SHA-256 与 `SHA256SUMS.txt` 一致。
## 21. 单页看板与体验修复（2026-12-09）

- 应用精简为单页：/ 即「待办」看板，列 = 清单（默认 groupBy=list），列内仍是任务卡片；旧路径（今天/明天/最近七天/日历/四象限/专注/习惯/统计/清单）全部兜底回 /。
- 删除展开侧栏及其组件（AppSidebar/SidebarNav/SidebarLists/SmartListModal/ListEditorModal）；左侧仅保留 50px 图标栏：logo、待办、底部 已完成/回收站/设置。
- 托盘重复图标根因：CreateWindow 建过一次托盘，紧接着 settingsService.ApplyNow() 遍历全部设置键，general.language 又调 CreateTray()；Wails 的托盘注册延迟到 pp.Run，先 Destroy() 再 New() 会留下一个移除不掉的图标。修复：语言未变直接返回（实测启动只创建 1 次）。
- 勾选框恢复 1:1：ox-sizing: border-box，实测 18×18（此前 21.6×18，视觉偏扁）。
- 安装完成页新增「立即运行 Todo Flow」勾选（五语言本地化）：v0.2.2 起**默认勾选**，取消勾选则不启动；实测默认状态 `BM_GETCHECK=1`，点完成后进程数为 1。
- 日历/四象限/专注/习惯/统计等视图实现保留但已无路由入口，TREE_MAP 已标注。
- 已随 `v0.2.0` 正式发布（2026-12-09）：5 个附件下载后 SHA-256 与清单一致，安装包 VersionInfo 为 0.2.0。
## 22. v0.2.0 回档：恢复图标栏入口（2026-12-10，v0.2.1）

- 反馈：v0.2.0 把「展开侧栏」删掉的同时，把最左侧图标栏的图标也一并删了；需求只是删展开侧栏的功能。
- 回档：图标栏恢复为 logo + 待办看板 + 今天/收集箱/日历/四象限/专注/习惯/统计 + 底部 已完成/回收站/设置（共 11 个按钮）；路由同步恢复这些页面与 /list/:id，未知路径仍兜底 /。
- 启动页：general.defaultPage 默认改为 board（映射到 /），general.restoreLastLocation 默认改为 false，保证打开落在待办看板；这两项用户仍可在设置里改。
- 保留：展开侧栏与其 5 个组件仍是删除状态；首页仍是看板（列 = 清单）。
- 验证：CDP 实测 route=#/、图标栏 11 个按钮、.sidebar 不存在、看板 4 列；点击图标栏第 2 个进入 /today（46 张卡片）正常。
- 发布：已随 v0.2.1 正式发布（2026-12-10），5 个附件下载后 SHA-256 与清单一致。
## 23. 看板「添加分组」与空分组底色（2026-12-10，v0.2.3）

- 看板最后一列后新增「添加分组」按钮：按清单分组时新建一列清单，按分组时新建一个分组；点击后行内输入名称，回车即创建并刷新。
- 空分组（无任务）使用浅灰圆角面板（实测 rgb(247,247,247)），与白色页面背景区分；列间距改为 10px。
- 实测：点击按钮→输入名称→回车，列数 4→5；新列背景与页面背景不同。测试用的临时分组已删除，数据无残留。
- 已随 v0.2.3 发布。
## 24. 移除「今日」「收集箱」入口与页面（2026-12-10，v0.2.4）

- 左侧图标栏去掉「今日」「收集箱」两个图标，现为：待办看板 / 日历 / 四象限 / 专注 / 习惯 / 统计 + 底部 已完成 / 回收站 / 设置（共 9 个）。
- 页面与功能同步移除：删除 `/today`、`/inbox` 路由；旧链接与 `tf.lastRoute` 记录落到这两个地址时统一回到 `/`；登录后跳转改为 `/`。
- 配套清理：托盘菜单去掉「今天」；全局快捷键去掉 `shortcuts.global.inbox` / `shortcuts.global.today` 两个动作（设置页不再出现）；`general.defaultPage` 选项去掉「今天 / 收集箱」。
- 数据不受影响：任务仍按清单分列显示在待办看板里（Inbox 列照常显示）；后端 `buildTaskWhere` 的 today/inbox 查询分支保留，供智能清单等内部复用。
- 验证：CDP 实测图标栏 9 项、`.sidebar` 不存在；`#/today` 与 `#/inbox` 均自动跳回 `#/`；设置页默认页选项为 全部任务/看板/日历/专注/上次页面。
## 25. 精简右上角图标与托盘唤回修复（2026-12-10，v0.2.5）

- 右上角图标全部移除：`TopBar` 只剩标题（搜索/新建/同步/设置/隐藏 5 个按钮删除），`ListHeader` 只剩标题 + 列表/看板切换 + 排序/分组选择（已完成/批量选择/更多/新建 4 个按钮与批量操作条删除）。
- **托盘唤回 bug 根因**：Wails v3 的 `HandleWindowEvent` 先同步跑 hook，再把 listener 丢进 goroutine 并发执行。窗口创建时 Wails 已用 `OnWindowEvent(WindowClosing)` 注册「销毁窗口」，所以业务代码在 `OnWindowEvent` 里 `e.Cancel()` 拦不住 —— 点 X 后窗口被真正销毁，托盘图标还在，`Show()` 对已销毁窗口无效，表现为托盘左键与右键「打开主界面」都没反应。
- 修复一：关闭拦截改用 `RegisterHook`，在事件分发前取消，窗口只隐藏不销毁。
- 修复二：托盘语言切换不再 `Destroy()` 重建（销毁是异步的，会在通知区留下没有点击处理函数的幽灵图标），改为复用实例只重建菜单。
- 验证：`WM_CLOSE` 后 `IsWindow=True / IsWindowVisible=False / 进程存活`；向托盘隐藏窗口投递 `wmUserSystray(0x0401)+WM_LBUTTONUP` 后窗口恢复可见；`runtime-status.json` 显示 `trayReady=true`、`windowAlive=true`、托盘菜单 10 项完整。
- 保留能力：新建任务（列内「添加任务」/ `N`）、设置（图标栏齿轮 / `Ctrl+Shift+,`）、搜索（`Ctrl+Shift+F`）、隐藏窗口（最小化 / 托盘菜单）。
## 26. 极简任务详情与统一日期选择器（2026-12-10，v0.2.6）

- 任务详情改为极简结构：标题 → **常驻日期行** → 备注 → 子任务 → 提醒 → 附件 → 属性（移动到清单/优先级/四象限/标签）。
- 新增统一日期选择器（`DatePickerPopover` 重写）：日期 / 时间段 两个页签、今天/明天/下周/选择日期 四个快捷入口、月历（今天高亮、选中填充）、时间行、重复行、确定/清除。用 Teleport + 固定定位，避免被看板列或列表的 overflow 裁切。
- 新增 `DueDateChip`：列表行与看板卡片左下角的日期都可点击，打开同一个选择器；详情里的常驻日期行也复用它。
- 顺带修复：`AppIcon` 的 SVG 作为 flex 子项会被压扁（日期选择器左右箭头实测宽度只有 4.4px，几乎看不见），统一加 `svg { flex: none }`。
- 五语言新增 `task.setDate / task.nextWeek / task.pickDate / task.ok / task.clear`。
- 拆分：月历网格抽到 `DateCalendarGrid.vue`，`DatePickerPopover.vue` 264 行、`DateCalendarGrid.vue` 123 行，均满足 ≤300 行。
- 验证：看板 47 个日期胶囊；选择「明天」→ 确定后胶囊文案变「明天」且浮层关闭（测试后已把该任务日期还原为 `2026-12-07`，核对无残留）；箭头宽度 4.4px → 16px。
## 27. 无边框窗口与看板交互（2026-12-10，v0.2.7）

- 无边框窗口：Windows/Linux `Frameless: true`，标题栏改由 `TopBar.vue` 自绘（最小化 / 最大化还原 / 关闭），双击标题栏切换最大化；macOS 保留系统红绿灯。
- 自绘关闭按钮走新增的 `DesktopService.CloseWindow` → `Desktop.CloseRequest`，与系统叉号共用 `window.closeAction` 设置。
- 看板列内「添加任务」移到任务列表上方；分组模式下点击列标题可就地改名（系统分组如「未分组」不可改）。
- 看板样式抽到 `styles/board-column.css`、`styles/board-view.css`。
- 发布规则同步补强（`docs/AI项目开发补充指南.md` §0.3）：每次推送到 main 且验收通过后必须立即发版，不再逐次确认版本号。
## 28. 看板视觉对齐（2026-12-10，v0.2.8）

- 去掉逾期卡片的左侧红条：`TaskCard` 的 `border-left: 3px var(--danger)` 与 `TaskRow` 的 `inset 3px 0 0` 内阴影全部删除；逾期只靠左下角日期文字变红（实测 `rgb(229,72,77)`）。
- 「添加任务」改成占满列宽的整条按钮：`styles/board-column.css` 里 `.add-row` 改为 `background: var(--bg-hover)` + 1px 内描边 + 7px 圆角，悬停加深。
- 验证：CDP 实测卡片左边框 0.8px（普通描边）、无红色投影；添加条背景 `rgb(245,245,245)`。
## 29. 日期文案改为具体日期（2026-12-10，v0.2.9）

- `dateLabel` 新增 `dateForPast` 选项：为 true 时过去日期（含「昨天」）不再返回「已逾期 / 昨天」，而是格式化成 `M月D日`（跨年带年份）。
- `DueDateChip` 与 `QuadrantTaskItem` 传入 `dateForPast: true`；逾期仍由 `.due.late` 的红色表达。
- 「今天 / 明天」保留友好文案；按到期日分组时的列标题（已逾期/今天/明天/最近七天）属于分组名，保持不变。
- 验证：看板日期胶囊显示 `12月7日` 等具体日期、颜色 `rgb(229,72,77)`，页面文本中不再出现「已逾期」。
## 30. 交互与外观优化（2026-12-10，v0.2.10）

- **Shift + 滚轮横滑**：`BoardView` 在 `.scroller` 上以 `{ passive:false }` 注册 wheel，Shift 按下时 `scrollLeft += deltaY` 并阻止默认纵向滚动。
- **任务栏图标**：根因是 Wails 在 Windows 上把窗口类图标固定为 `IDI_APPLICATION`，且 `windowsApp.setIcon` 是空实现（`Options.Icon` 在 Windows 无效）。新增 `app/platform/window_icon_windows.go`：`EnumWindows` 找到本进程可见的 `WailsWebviewWindow`，用 `ExtractIconExW` 从 exe 取图标，`WM_SETICON` 设大/小图标；同时 `SetCurrentProcessExplicitAppUserModelID("com.todoflow.app")`。非 Windows 用 `window_icon_other.go` 空实现。
- **Logo 同源**：`AppLogo.vue` 改为直接引用 `frontend/src/assets/logo.svg`（打包内联为 data URI）；`build/appicon.icon/Assets/wails_icon_vector.svg` 从 Wails 模板「W」替换为本项目 logo。
- **侧栏贴顶 + 去重复标题**：`SidebarRail` 去掉 `border-right` 与顶部内距；`TopBar` 去底色与分隔线；`ListHeader` 删除 `<h2>` 与 `title` 属性，页面标题只保留顶部一处。
- 验证：Shift+滚轮 `scrollLeft 0→200→80`，不按 Shift 保持 0；图标栏 `x=0,y=0` 且高度等于窗口高度；`.view-head h2` 数量 0；`WM_GETICON(ICON_BIG)` 非零。
## 31. 界面细节打磨（2026-12-10，v0.2.11）

- 添加任务条：`--bg-subtle`（浅色 `#fafafa` / 深色 `rgba(255,255,255,0.035)`）替代 `--bg-hover`，`margin: 0 -6px` 让它在卡片基础上左右各外扩 6px（实测 266→278 宽），圆角与卡片统一 8px。
- 习惯图标：原来是和「统计」几乎相同的柱状图，改为圆圈打勾（`M12 21a9 9 0 1 1 0-18 9 9 0 0 1 0 18Zm-4.2-9.4 2.7 2.7 5.5-5.6`）。
- 图标栏悬停提示：原生 `title` 约 1 秒才出现，改为 `Teleport to body` 的自绘气泡（`.rail-tip`，`transition: 0s`），`mouseenter` 即显示，去掉按钮上的 `title` 避免双重提示。
- 验证：提示 20ms 内出现、`transition-duration=0s`；习惯与统计的 svg path 已不同。
## 32. 图标栏重绘（2026-12-10，v0.2.12）

- 新增 `frontend/src/components/layout/RailIcon.vue`：图标栏专用图标集（24 栅格、1.6 描边、圆头圆角），每个图标是 `string[]` 多路径，避免与 `AppIcon` 的通用图标互相牵制。
- 九个图标全部按功能重画：todo（清单+勾）、calendar（装订耳+表头）、quadrant（四格）、focus（同心靶心+中心点）、habits（循环箭头）、stats（基线+三根递增柱）、completed（圆圈勾）、trash（带盖垃圾桶）、settings（齿轮+中心孔）。
- `SidebarRail` 改用 `RailIcon`，尺寸 19 → 21。
- 验证：9 个 SVG 宽度属性均为 21，路径数 2–7；放大截图逐个核对形状与含义、无重复。
## 33. 添加任务/添加分组交互对齐（2026-12-11，v0.2.13）

- 输入框聚焦不再发光：`.quick-add input:focus`、`.group-input:focus` 覆盖全局 `input:focus` 的 `box-shadow`，只保留蓝色边框。
- 宽度统一：去掉 `.add-row`/`.quick-add` 的 `margin: 0 -6px`，添加条与输入框宽度等于卡片（266px，x=68）。
- 「添加分组」整条化：较宽 266×32、浅底细描边、与各列「添加任务」同一水平线（`.add-column` 上下 padding 32px/8px）。
- 修复 `BoardView` 未导入 `AppIcon` 导致 `<appicon>` 未知标签、加号图标从未显示的问题。
- 撤销整列 `:hover` 背景（理解错了滴答清单）：列背景恒透明，悬停只作用于 `.card:hover` 与两条 add 条。
## 34. 任务右键菜单与列标题改名（2026-12-11，v0.2.14）

- 新增 `composables/useTaskMenu.ts`（模块级单例 state）与 `components/task/TaskContextMenu.vue`（Teleport 到 body、贴边内收、Esc/外点关闭）；`TaskCard`、`TaskRow` 加 `@contextmenu.prevent="menu.open(task, $event)"`，`App.vue` 挂载菜单。
- 菜单项只用真实支持的能力：优先级旗标（5/3/1/0）、今天/明天、清除日期、移动到清单（内联子菜单）、完成/取消完成、复制任务、任务详情、删除（二次确认）。文案全部复用既有 i18n 键，无新增翻译。
- 列标题改名：`BoardColumn` 新增 `listMode` 属性，`canRename = (sectionMode || listMode) && key !== 'ungrouped'`；`BoardView.renameSection` 按 `groupBy === 'list'` 路由到 `lists.update`，否则 `tasks.renameSection`。
- 「添加分组」移到列标题那一行：`.add-column` 去顶部偏移，按钮与输入框高度 32 → 30，与 `.col-head` 对齐（实测 y=92 h=30）。
## 35. 详情极简化与子任务拖拽（2026-12-11，v0.2.15）

- `TaskDetail` 只保留 标题 / 日期 / 正文 / 子任务 + 「更多」折叠区（提醒、附件、清单/优先级/四象限/标签），实测 body 子节点为 `title-block, due-row, notes-input, subtasks, more-toggle`。
- `NotesEditor` 去掉编辑/预览双标签，改为无边框 `textarea.notes-input`，随内容长高（max 420px），500ms 防抖 + 失焦落盘。
- 新增 `composables/useTaskDrag.ts` 单例拖拽状态；`SubtaskList` 行可拖，`TaskCard` 可作落点；`BoardView.dropOnCard` 设 `parentId` + `listId`，`dropTo` 在 `parentId` 非空时额外清空（拖出即独立）。
- 修复 `BoardColumn` 丢失的 `@dragstart`/`draggable`（卡片此前根本拖不动），新增 `dragEnd` 收尾。
## 36. 列内分割线（2026-12-11，v0.2.16）

- `BoardColumn` 把「添加任务」条/输入框包进 `.add-block`（纵向 flex + `border-bottom`），任务列表与添加区之间有一条可见分割线。
- 空列 `.column.empty` 底色是 `#f7f7f7`，与 `.add-row` 的 `#fafafa` 太接近，因此 `.column.empty .add-block { border-bottom-color: var(--border-strong) }`（实测 `rgb(217,217,217)`）。
- `.add-row` 描边由 `color-mix(...65%)` 提升为完整 `--border`。
- 回归：包容器后按钮退化为按内容宽度，靠 `.add-block { display:flex; flex-direction:column }` 恢复 266px（实测条/卡片/容器 `x=68 w=266`）。
## 37. 撤销列内分割线（2026-12-11，v0.2.17）

- 上一版（v0.2.16）把空列整列铺 `#f7f7f7` 并在添加区下方画 1px 线，属于理解偏差：需求是「添加条自身浅灰、下方纯白」的色差分隔。
- 现在的做法：`.column.empty` 不再有任何背景；`.add-block` 无边框；`.add-row` 用 `var(--bg-sidebar)` 无描边填充。
- 实测：列背景 `rgba(0,0,0,0)`、`.add-block` 边框 `0px`、添加条 `rgb(247,247,247)` + `box-shadow:none`、页面 `rgb(255,255,255)`。
- 教训：把中文注释写进 CSS 时用 `edit`/`write` 工具，别用 PowerShell 字符串过滤（会截断注释头，产生 `Unexpected '/'` 构建错误）。
## 38. 改名输入框统一（2026-12-11，v0.2.18）

- 根因：`.rename-input` 与 `.group-input` 都没有 `type="text"`，而 base.css 的输入框基础样式用的是 `input[type="text"]` 等属性选择器，于是两者都落到浏览器默认样式（`inset` 粗边框 + `outline: auto`），改名框因此又小又黑。
- 修复：两处模板补 `type="text"`；`.rename-input` 改为 `flex:1; min-width:0; height:30px; padding:0 9px; border-radius:8px; font-size:12px`，与 `.group-input` 一致；`:focus` 只保留边框变色。
- 实测两者计算样式完全一致（高 30、内距 0 9px、圆角 8、字号 12、白底、0.8px solid、聚焦 accent、无 box-shadow、无 outline）。
## 39. 详情正文化 + 死代码清理（2026-12-11，v0.2.19）

- `TaskDetail` 去掉「更多」折叠区，body 只剩 `title-block / due-row / notes-input / checklist` 四段。
- `SubtaskList` 重写为正文里的待办行（缩进、勾选、可拖、末尾内联新增），不再有独立区块标题。
- 删除零引用组件：`ReminderList.vue`、`AttachmentList.vue`、`DetailSchedule.vue`、`TagPicker.vue`、`TimePickerPopover.vue`。
- 全量扫描结论：`views/` 无孤立文件；`components/` 仅上述 5 个组件无引用（已删）。提醒/附件/标签/四象限的后端接口与数据结构保留（同步与数据迁移依赖），因此 store 与 platform 的同名方法暂未删除。
## 40. 看板子任务预览（2026-12-11，v0.2.20）

- 看板查询加 `includeSubtasks: true`；`BoardView.columns` 把子任务从列里摘出，按 `parentId` 归到 `children`，列只保留顶层任务（已完成子任务不参与）。
- `BoardColumn` 把 `children[task.id].slice(0,3)` 作为 `preview` 传给 `TaskCard`；卡片下方渲染缩进浅灰行（`.preview`），勾选框仅作装饰、不可点击。
- 详情面板的添加控件改成与看板同款的「添加任务」浅灰条（`SubtaskList.add-line`），回车后输入框保持打开以连续添加。
## 41. 编辑浮窗四项调整（2026-12-11，v0.2.21）

- `DetailTitle` 去掉标题前的 `TaskCheckbox`（勾选属于看板/列表操作）。
- `SubtaskList` 把「添加任务」条挪到待办行之前（模板顺序调换，`margin-bottom` 替代 `margin-top`）。
- `NotesEditor` 高度上限 420 → 320px，`overflow: hidden` → `overflow-y: auto`，并加 `word-break: break-word`，超长内容内部滚动。
- `TaskDetail` 给 `.due-row :deep(.due)` 加描边胶囊样式，无日期时显示「设置日期」，仍复用同一个 `DatePickerPopover`。
## 42. 添加条与正文间距（2026-12-11，v0.2.22）

- `.add-line` 改 `margin: 12px 0 4px`，正文底到添加条的实测间距 8px → 20px。
## 43. 滴答清单 CSV 双向兼容（2026-12-11，v0.2.23）

- 真实备份格式（v7.2）：3 条元信息 + 25 列表头（Folder/List/Title/Kind/Tags/Content/Is Check list/Start/Due/Reminder/Repeat/Priority/Status/Created/Completed/Order/Timezone/Is All Day/Is Floating/Column Name/Column Order/View Mode/taskId/parentId/projectKind）。
- 解析：`import_csv_parse.go` 不再用「第一列非空」判有效行（滴答的 Folder Name 常整列为空）。
- 映射：`import_csv_map.go` —— Status(2=完成) → done；时间戳换算本地时区再取日期；`Column Name` → section；`FREQ=...` → `repeat.Rule` JSON；`Kind=CHECKLIST` 的 `▫` 行（含 `\r` 分隔）→ 子任务；Start Date、Tags 一并映射。
- 导出：`export.go` ToCSV 改为滴答清单 v7.2 原生格式（元信息 + 官方表头 + RRULE），往返一致；`dump.go` 新增 Sections()。
- 顺带修前端重复规则：`DatePickerPopover` 原来写纯关键字，后端要求 JSON，保存必失败。
- 验证：`app/backup/import_dida_real_test.go`（`TF_DIDA_CSV` 指定文件，未设置则跳过），真实 761 行备份 → 753 任务 / 38 分组 / 0 错误，往返 748→748。
## 44. 导入按看板列分列 + 列头去折叠（2026-12-11，v0.2.24）

- 教训：本项目看板首页按「清单」分列（`ListView` 无 listId 时 `groupBy = "list"`），分组（section）默认不展示。把滴答的 `Column Name` 建成 section 会导致导入后只有一列。
- 修正：`ensureList` 优先用 `column name` 作为清单名（一个清单 = 看板一列），不再创建 section。
- 判重随列分开（不同列的同名同日任务不再互相判重）。
- `BoardColumn.vue` 删除 `.collapse` 按钮，列不可折叠。
## 45. 看板三项修复（2026-12-11，v0.2.25）

- 删列：`ListService.DeleteWithTasks` → `ListStore.DeleteWithTasks`（事务内软删任务+分组+清单，写同步变更，返回条数）；`BoardView.removeSection` 在 `groupBy === "list"` 时走它；`BoardColumn` 标题右键 `openMenuAt` 打开 `⋯` 菜单。
- 列宽：`.column { flex: 0 0 auto; height: 100% }`，空列不再被挤窄。
- 滚动：根因是 `.content` 无高度约束（实测整条链 2977px），补 `.content { flex:1 1 auto; min-height:0; overflow:hidden }`，列体 `flex:1 1 auto; min-height:0`，`.scroller` 改 `align-items: stretch`；CDP 真实滚轮验证 0→400→800。
- 教训：看板/列表类布局问题先量 `.content → .view → .view-body → .board → .scroller → .column → .col-body` 的高度链，再改局部 CSS。
## 46. 清空本列与错误回显（2026-12-12，v0.2.26）

- 现象：右键删除 Inbox → 确认 → 无反应。原因：`ListStore.Delete`/`DeleteWithTasks` 对 `model.ListInbox` 直接返回错误，异常没被 catch，界面无提示。
- 修复：`BoardView.removeSection`/`clearSection` 全部 try/catch + `ui.toast(errorText(error))`。
- 新增 `ListStore.ClearTasks` → `ListService.ClearTasks`：事务内软删清单内全部任务（进回收站），清单保留；列菜单新增「清空本列」。
- 教训：凡是后端会拒绝的操作（收集箱、内置项），前端必须回显错误，否则用户只会看到「没反应」。
## 47. 列滚动条悬停显示（2026-12-12，v0.2.27）

- 现象：想看列内滚动条却始终是带箭头的原生样式，且常驻。
- 根因：`base.css` 的 `.scroll { scrollbar-width: thin }` —— 一旦设置标准属性，Chromium 会**忽略** `::-webkit-scrollbar` 自定义样式。
- 修复：移除该属性；`board-column.css` 里 `.col-body` 用 `scrollbar-gutter: stable` 预留槽位，滑块默认透明，`.column:hover` / `.col-body.scrolling` 时才显示（`BoardColumn` 在 wheel/scroll 时加 900ms 的 `scrolling` 类）。
- 验证提示：截图是物理像素，`devicePixelRatio` 为 1.25，裁剪坐标要乘 1.25 才对准元素。
## 48. 浮窗标题自适应 + 正文混排（2026-12-12，v0.2.28）

- 标题：`DetailTitle` 的 textarea 自动长高（`scrollHeight`），外层 `.title-area { flex: 0 1 auto; min-height: 0; overflow-y: auto }` 负责"长到一定程度才滚动"。
- 正文：`BodyEditor.vue` 把 notes 解析成有序块（`utils/bodyDoc.ts`），文字块渲染成 textarea、子任务块渲染成勾选行；行首 `+` 在 afterIndex 处插入 `[[tf:<id>]]` 标记并创建子任务。
- 保底：`.doc-body { flex: 1 1 auto; min-height: 128px }`，实测超长标题时正文恰好 128px。
- 兼容：导出 CSV 时 `stripBodyMarks` 剔除标记，子任务仍按 parentId 独立成行；打开旧任务时子任务自动补到正文末尾。
- 教训：Vue 模板里写了组件标签但忘了改 import，会渲染成未解析的自定义元素（`<bodyeditor>`），build 与 vue-tsc 都不报错 —— 改完组件名要顺手核对 import。
## 49. 看板列拖拽排序（2026-12-12，v0.2.29）

- 交互：`BoardColumn` 的 `.col-head` 可拖（`draggable`），拖到某列时按 `clientX` 与该列中点比较得出 `before/after`，emit `columnHover` 给 `BoardView` 存 `dropTarget`，再由 prop 回传渲染 `.drop-before/.drop-after` 的主色竖条（`::before/::after` + 光晕）。
- 排序：`onColumnDrop(key, side)` 先按去源后的顺序定位目标下标，`after` 时 `+1`，再按分组方式写库（list → `lists.reorder`，section → `sections.reorder`，跳过 `ungrouped`）。
- 反馈：`.column.dragging { opacity: .4; transform: scale(.98) }`，`setDragImage` 用列自身。
- 注意：`.column` 需要 `position: relative` 才能让吸附条贴边定位。
## 50. 收集箱可"删除"与列隐藏（2026-12-12，v0.2.30）

- 现象：右键删除 Inbox → 弹「收集箱不能删除」，什么都没发生（v0.2.26 已加提示，但仍是死路）。
- 修复：`BoardView.removeSection` 对 `id === "inbox"` 走「清空任务（clearTasks）+ 从看板隐藏」，文案说明无法真正删除。
- 新增「隐藏本列」：任意清单列可隐藏，不删数据。
- 隐藏状态存 `localStorage["tf.hiddenColumns"]`（纯视图偏好，不写库、不同步）；看板末尾出现「已隐藏 N 列，点这里恢复」。
- 教训：`settings.set` 只接受 schema 内已知键，未知键会返回「未知设置项」而被静默吞掉——纯前端偏好别硬塞进 settings，用 localStorage。
## 51. 正文去边框与按行模型（2026-12-12，v0.2.31）

- 边框根因：`base.css` 的 `textarea:focus` 加了 `border-color` + 3px `box-shadow`，正文与子任务标题只设了 `border: none`，聚焦光圈还在。现在两处都写 `:focus { border:none; outline:none; box-shadow:none; background:transparent }`。
- 行模型：`bodyDoc.parseBody` 改为**按换行符切行**，每行一个文字块；`serializeBody` 每块一行、裁掉末尾空行。
- 交互：`.notes-input` 的 `keydown.enter` → 新建空行并聚焦；空行 `backspace` → 删行并把焦点移到上一行末尾。
- 教训：全局表单样式里的 `:focus` 很容易在"无边框输入区"上翻车，做只读样式时必须连 `:focus` 一起重置。
## 52. 空列被挤窄（.empty 类冲突，2026-12-12，v0.2.32）

- 现象：看板横向溢出时，没有任务的列被压到 ~110px。
- 根因：`BoardColumn` 的空列带 `empty` 类，而 `board-view.css` 有一条通用 `.empty { flex: 1 }`（给整块看板空态占位用）。类选择器不区分元素，空列因此从 `flex: 0 0 auto` 变成可伸缩，溢出时被平分剩余空间。
- 修复：空态占位改名 `.board-empty`，并加 `.column.empty { flex: 0 0 auto }` 兜底。
- 教训：全局/页面级 CSS 里不要用 `.empty`、`.active`、`.dragging` 这种泛类名，容易跨组件误命中；要么加作用域前缀，要么起具体名字。
## 53. 列拖拽改为浮起跟手（2026-12-12，v0.2.33）

- 放弃 HTML5 原生拖拽（拖影是系统截图，无法做出"挤开"效果），改 pointerdown/move/up。
- `BoardView`：`columnDragKey` + `previewOrder` + `floating{left,top,width,height}`；`visibleColumns` 按 previewOrder 排序；被拖列位置渲染 `.column-slot` 占位。
- `BoardColumn`：`.column.floating` 用 `position: fixed` + transform（scale 1.02 / rotate .6deg）+ 深阴影；标题 `pointerdown` 排除 button/input/.col-menu。
- 落点：只与"其它列"的中点比较，`previewOrder` 实时更新，`pointerup` 时按分组方式落库。
## 54. 列菜单单例化 + 设置悬浮窗（2026-12-12，v0.2.34）

- 列菜单：从 `BoardColumn` 内部移到 `BoardColumnMenu.vue`（`Teleport to body` + `position: fixed` + 视口夹取），状态由 `BoardView` 的 `colMenu` 单例持有；`pointerdown` 捕获阶段判断外部点击即关闭，另支持 Esc。
- 重命名：菜单在父级，故改为 `renamingColumn` 布尔 prop + `renameDone` 事件驱动列内输入框。
- 列宽默认 282 → 320（`app/settings/schema.go` 与 `stores/settings.ts` 同步）。
- 设置：删除 `/settings` 路由与 `views/settings/SettingsView.vue`；新增 `components/settings/SettingsPanel.vue`（复用原分区组件，section 存 ui store）与 `SettingsOverlay.vue`（遮罩 + 可拖动窗口 + ✕/Esc/点外部关闭）；`ui.openSettings()/closeSettings()`。
- 教训：菜单/浮层类 UI 一律 Teleport + fixed，别留在会被 `overflow` 裁切的容器里。
## 55. 两个回归修复（2026-12-12，v0.2.35）

- 设置浮层遮挡页面：`<SettingsOverlay v-if>` 被插到 `v-if="!ready"` 与 `<div v-else class="app">` 之间，切断了 v-if/v-else 链 —— 设置打开时 `.app` 不再渲染。修复：浮层移到 `.app` 内部末尾。
- 列菜单全部失效：`BoardColumnMenu.run()` 先 `emit("close")` 后 `emit(action)`，父级 `@close` 立即清空 `colMenu`，`menuAction` 读到空 key 直接 return。修复：先动作后关闭。
- 教训：① Vue 里往 `v-if/v-else` 之间插节点会静默改变整棵树的渲染条件；② 事件顺序本身也是契约，"先关后做"必须显式设计。
## 56. 看板空白拖动平移与滚动条按需显示（2026-12-12，v0.2.36）

- 平移：`.scroller` 上 `pointerdown` → `isBlankBoardArea()`（不在 `.column` 内，或在 `.col-body` 空白处但不在卡片/按钮/输入框上）→ `beginBoardPan()`；`moveBoardPan()` 用 `scrollLeft = startLeft - (clientX - startX)`，实现"抓画布"式拖动。
- 滚动条：`.scroller` 默认 thumb 透明，`.bar-visible` 才上色；触发条件为指针进入底部 56px（`onBoardPointerMove`）、正在平移（`panning`）、Shift+滚轮（`onBoardWheel`，1 秒后淡出）。
- 注意：不要在 `.scroller` 上设置 `scrollbar-width`，否则 `::-webkit-scrollbar` 自定义失效（见 §50 的教训）。
- 新 FLOW_ID：BOARD_PAN_001（已登记 flow-tree/board.md 与 FLOW_ROOT_MAP_desktop.md）。
## 57. 拖列边缘自动滚动（2026-12-13，v0.2.37）

- 需求：把靠后的列拖到最前时，看板要跟着指针滚，否则够不到。
- 实现：`moveColumnDrag()` 里 `updateAutoScroll(clientX)` 计算方向与速度（边缘 80px，速度 2~14px/帧，线性）；`startAutoScroll()` 用 `requestAnimationFrame` 每帧改 `scrollLeft`，随后调用 `updateDropPreview(lastPointerX)` 重算落点，保证虚位跟着最新布局走。
- 停止：`stopAutoScroll()` 在 `endColumnDrag()` 里调用；方向为 0 时自然停。
- 注意：落点必须用"最后已知指针 X"重算，不能依赖 `pointermove` 事件（指针停住时不会再有事件）。
- 新 FLOW_ID：BOARD_EDGE_SCROLL_001。
## 58. 字号设置全局生效（2026-12-13，v0.2.38）

- 现象：设置里改「字体大小」，主页面几乎没变化。
- 根因：只设了 `body { font-size: var(--font-size-base) }`，而组件样式里 258 处字号是写死的 px，不继承 body。
- 修复：全量替换为 `font-size: calc(Npx * var(--fs-scale, 1))`（78 个文件 / 258 处）；`--fs-scale = fontSize / 14`，基准 14px 时与原值完全一致。
- 另：`setMany()` 保存后立即调用 `applyPlatformEffects()`，不再依赖后端 `settings:changed` 广播。
- 教训：新增样式时字号一律写 `calc(Xpx * var(--fs-scale, 1))`，别再直接写 px，否则下次字号设置又会漏掉。
## 59. 六项交互修复 + 高频排序（2026-12-13，v0.2.39）

- 滚轮：原先有两个监听（`onScrollerWheel` + 模板 `@wheel`），叠加成 1+倍率；已合并为单个 `passive:false` 监听，倍率取 `appearance.wheelSpeed`（默认 2）。
- 隐藏列：从 localStorage 迁到后端设置 `board.hiddenColumns`（json, synced），首次读取时迁移旧值；升级换数据目录不再丢。
- 托盘/快捷键：新增 `core.EventOpenSettings = "app:open-settings"` 与 `Hub.OpenSettings(section)`，前端 bootstrap 监听后 `ui.openSettings(section)`；另保留 `/settings/:section` 路由兜底（`SettingsOpenView`）。
- 平移选区：`beginBoardPan` 里 `preventDefault` + `body.user-select:none` + 清选区，`endBoardPan` 复原。
- 列头点击：加 5px 阈值（`pendingColumn`），未移动松手 → `renamingKey`；移动 → `startColumnDrag`。教训：把 click 改造成拖拽时必须显式保留"单击"语义。
- 列标题数字是任务数，不是序号：改成胶囊样式（`.count`），并保留 `appearance.showTaskCounts` 开关。
- 高频排序：`appearance.autoSortByUsage`；使用次数存 `localStorage["tf.listUsage"]`，在新建/勾选/打开详情时 `bumpUsage(columnKey)`。
## 60. 更新安装前必须先退出应用（2026-12-13，v0.2.40）

- 现象：应用内「检查更新 → 安装」，确认框说会关闭应用，实际没关，NSIS 覆盖 todoflow.exe 失败。
- 根因：`UpdateService.Install` 只 `exec.Command(path).Start()`，从未调用退出；也没有任何"安装前关闭残留进程"的兜底。
- 修复：① Install 启动安装包（`update.LaunchInstaller`，`DETACHED_PROCESS` + `HideWindow` + `Process.Release`）后立刻 `desktop.RequestQuit()`；② NSIS `Section` 开头 `taskkill /F /IM todoflow.exe` + `Sleep 600` 再写文件。
- 坑：`project.nsi` / `lang_strings.nsh` 必须保存为 **UTF-8 with BOM**，否则 makensis 报 `Bad text encoding`；NSIS 里不要用 `${StrFunc} StrStr`（当前 NSIS 版本报 Invalid command）。
- 验证：启动 bin/todoflow.exe 后跑 `installer.exe /S /D=C:\Temp\...`，进程数 1 → 0 且目录写入成功。
## 61. 静默启动、重命名退出、空收集箱隐藏（2026-12-14，v0.2.41）

- 静默启动：新增 `general.startupSilent`；Windows 下自己写 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\Todo Flow`（`platform/autostart_windows.go`），带 `--silent`；`Desktop.LaunchMode()` 见 `--silent` 直接返回 `tray`，`CreateWindow` 的 `Hidden` 生效。
- 重命名退出：点看板空白会 `preventDefault`（为拖动平移），所以 `blur` 不触发；改为 `BoardView` 在 `renamingKey` 非空时挂 document 捕获 `pointerdown`，落点不在 `.rename-input` 就 `blur()` + 清空状态；`BoardColumn` 的 watch 也要处理 `active === false`（否则只清父级状态不会收起输入框）。
- 空收集箱：`visibleColumns` 过滤掉"任务数为 0 的 inbox"；`addTo('inbox')` 时若 inbox 在隐藏列表则自动取消隐藏，保证任务不会不可见。
- 坑：Vue `watch(getter)` 会在 setup 期间立即求值，把 watch 写在 ref 声明之前会触发 TDZ 报错——所以重命名监听要放在 `renamingKey` 之后。
## 62. 安装时不要再自己 Quit（2026-12-14，v0.2.42）

- 现象：应用内点「安装」，确认后窗口发白、标题变「未响应」，安装界面也不出。
- 根因：v0.2.40 在 `UpdateService.Install` 里启动安装包后调用 `desktop.RequestQuit()`，而这次调用正好在响前端 binding 的栈上，退出与 JS 调用互相等待 → WebView 卡死。
- 修复：`Install` 只 `LaunchInstaller` 后立刻返回；关闭交给安装程序（NSIS Section 开头 `taskkill /F /IM todoflow.exe` + `Sleep 600` 再复制）。
- 教训：Wails 的 binding 里不要触发 `App.Quit()`；需要退出就交给外部进程或延迟到事件循环空闲。
## 63. Shift+滚轮会点亮多列滚动条（2026-12-14，v0.2.43）

- 现象：按住 Shift 横向滚动看板时，鼠标扫过的每一列都出现竖排滚动条，且都停留一会儿；不按 Shift 时很快消失。
- 根因：列滚动条由「hover」和「刚滚过（scrolling 类 + 900ms 定时器）」两条规则点亮。Shift+滚轮事件仍会以指针下的列为 target 冒泡，于是每列各挂一个定时器。
- 修复：`markScrolling(event)` 忽略 `event.shiftKey`；提示时长 900ms → 500ms。
- 教训：全局手势（如 Shift+滚轮横滚）与局部组件的手势反馈要显式区分，否则会互相误触发。
## 64. 卡片标题 6 行截断（2026-12-14，v0.2.44）

- 需求：超长标题不要把卡片撑高，超出 6 行必须点进详情看全文。
- 实现：`TaskCard.vue` 的 `.title` 加 `display:-webkit-box; -webkit-box-orient:vertical; -webkit-line-clamp:6; line-clamp:6; overflow:hidden`，保留 `white-space:pre-wrap` 以支持手动换行。
- 用行数而非固定高度，保证字号设置放大后仍是 6 行；列表/详情/搜索不截断。
- 注意：`-webkit-line-clamp` 只对 `display:-webkit-box` 生效，普通 block 上无效。
## 65. 移除「隐藏列」功能（2026-12-14，v0.2.45）

- 需求：产品不需要隐藏列，直接去掉。
- 删除清单：`hiddenLists` 状态与 localStorage 迁移、`board.hiddenColumns` 设置键与 getter、恢复按钮 `.restore-columns`、菜单项「隐藏本列」、`hideList/unhideLists`、对应 i18n（hideList/restoreColumns）。
- 保留：空收集箱不占列（避免启动出现 `Inbox 0`），有任务时自动显示。
- 副作用：以前被隐藏的列会重新出现；数据库里遗留的 `board.hiddenColumns` 值保留但不再读取。
## 66. 看板顶部搜索（2026-12-14，v0.2.46）

- 结构：`BoardView` 外层加 `.board-wrap`（纵向 flex），上面放 `BoardSearch.vue`，下面仍是 `.board > .scroller`。
- 匹配：遍历 `visibleColumns` 的 `tasks`，标题与 `stripMarks(notes)` 都要查；正文命中额外 `tasks.select()` 打开详情。
- 定位：对 `[data-task-id]` 调 `scrollIntoView({block:'center',inline:'center'})` 同时横纵滚动；加 `.search-hit` 类高亮 1.6s（该类写在全局面板 CSS 里，因为卡片样式是 scoped）。
- 坑：改模板嵌套层级时容易漏闭合 `</div>`，`vite` 报 `Element is missing end tag` 要顺手数一下层级。
## 67. 多行添加任务 + 卡片无日期不占空白（2026-12-14，v0.2.47）

- 快速添加：`BoardColumn.vue` 的输入从 `<input>` 换成 `<textarea rows="1">`，`@input="autosize"` 按 `scrollHeight` 撑高（上限 160px 后框内滚动）；`@keydown.enter.exact.prevent="submit"`，Shift+Enter 走浏览器默认换行；提交后 `draft=""` 并 `nextTick` 再 autosize 回到单行。
- 提交时 `draft.replace(/\n{3,}/g,"\n\n").trim()`：压掉多余空行但保留用户的分行。
- 卡片：`DueDateChip` 没日期时是 `opacity:0` 的占位按钮（这就是"标题下空白"的根源）。改为 `v-if="... && task.dueDate"`，整行 `<footer v-if="hasMeta">`，`hasMeta` 覆盖日期/优先级/子任务/标签/重复/置顶。
- 教训：用 `opacity:0` 隐藏但有布局的元素会留下"看不见的空洞"，要隐藏就 `v-if` 掉。
## 68. 列表模式铺满窗口（2026-12-14，v0.2.48）

- 现象：列表模式下任务列表只占左边约 900px，右侧半屏空白，滚动条卡在中间。
- 根因：`components/list/TaskRows.vue` 的 `.rows` 写死 `max-width: 900px`。
- 修复：改为 `width: 100%`（配合 `.view-body` 的 flex:1）。看板模式不受影响。
- 教训：限制阅读宽度的 `max-width` 只能加在需要居中的正文类容器上，列表这种"数据表格"型区域不要限制。
## 69. 搜索框挪到标题栏（2026-12-14，v0.2.49）

- 需求：搜索框别把看板往下挤，放到标题栏空白区，并且做大一点。
- 做法：`BoardView` 用 `<Teleport defer to="#board-search-slot">` 把 `BoardSearch` 渲染进 `ListHeader` 的 slot；slot 在 `.title-row` 里 `position:absolute; left:50%; top:50%`，**不参与头部高度**，所以列的位置回到没有搜索框时的 92px。
- `defer` 很关键：目标节点在父组件里，普通 Teleport 在挂载早期可能找不到目标。
- 踩坑：CSS 规则被追加到 `</style>` 之后（等于没生效），表现是"改了样式但页面没变"——改完要确认规则在 style 块内。
## 70. 添加分组无法聚焦 + 搜索改回车（2026-12-14，v0.2.50）

- 添加分组点不进：`isBlankBoardArea()` 对"不在 .column 里"的元素直接返回 true，`.add-column` 及其 input 被当成空白画布 → `beginBoardPan()` 里 `preventDefault()`，焦点进不去。
  - 修复：函数开头先排除 `input, textarea, select, button, a, .add-column, .board-search, .col-menu`，其余逻辑不变。
  - 教训：凡是"空白区手势"，必须先把所有交互元素列白名单排除。
- 搜索改回车：新增 `committedQuery`（回车才赋值）+ `submitSearch()`；`searchMatches` 只依赖 `committedQuery`，打字不再触发跳转。
- 上一条列复位：记录 `lastColumnEl`，切下一条时对上一列的 `.col-body` 调 `scrollTo({top:0})`。
- 高亮改为"保持式"：`hitEl` 保存当前命中卡片，切下一条/清空时才移除类；CSS 用 3px 描边 + 6px 光晕 + 背景色 + 0.7s 脉冲动画。
## 71. 设置搜索定位高亮 + 搜索框左置 + 光标修复（2026-12-15，v0.2.51）

- 静默启动入口：`SettingsGeneral.vue` 在「开机自动启动」下方也放 `general.startupSilent`（同一设置键，两页同时可开关）。
- 设置搜索：`SettingRow` 增加 `:data-setting-key`；`SettingsSearch` 的 `choose(section, key)` 把 key 一起 emit；`SettingsPanel.navigate(target, key)` 先 `ui.openSettings(target)`，`nextTick + setTimeout(60)` 后 `scrollIntoView({block:'center'})` 并加 `.setting-flash`，同时挂一次 `pointerdown` 捕获监听取消高亮 + 5s 兜底定时器。
- `.setting-flash` 必须放全局 CSS（`styles/base.css`），因为 `SettingRow` 的样式是 scoped。
- 看板搜索框：`.board-search-slot` 由 `left:50% + translate(-50%,-50%)` 改为 `left:0; right:320px; translateY(-50%)`，靠左并给右侧控件留位。
- 搜索光标：输入字号 14px、`line-height:22px`、`caret-color: var(--accent)`、`padding:0 2px`，`input:focus::placeholder { color: transparent }` 解决光标压在灰色占位文字上。
## 72. 回车提示、点按取消高亮、看板单列滚动规则（2026-12-15，v0.2.52）

- 回车提示：`BoardView` 计算 `searchPending = 输入值非空 && 输入值 !== committedQuery`，`BoardSearch` 用 `<kbd class="hint">` 显示「按回车搜索」，回车后自动消失。
- 点按取消高亮：`markHighlight()` 加类时挂 `document.addEventListener("pointerdown", onDocPointerDown, true)`；处理里 `target.closest(".board-search")` 直接 return（点搜索框内部不取消），其余情况 `clearHighlight()` 并移除监听。
- 切下一条复位：`applySearchMatch()` 里对 `lastColumnEl` 的 `.col-body` 一律 `scrollTop = 0`（不再判断是否同列），随后 `markHighlight()`（内部先 clear 上一条）。
- 单列滚动规则：
  - `scroller` 上用**捕获阶段**监听 `scroll`（scroll 不冒泡）→ `onAnyColumnScroll()`；
  - `scroller` 上捕获 `pointerdown` → `onColumnPointerDownCapture()`（编辑/加任务/勾选/加分组/点空白都会触发）；
  - 两者都调用 `resetOtherColumnScroll(keep)`，把 keep 之外所有 `.col-body.scrollTop` 归零。
- 坑：给 `.col-body` 插测试占位 div 时默认 `flex-shrink:1` 会被压缩到不产生滚动，必须 `flex: 0 0 auto` 才能造出可滚动高度。
## 73. 安装程序必须用 ShellExecute 提权启动（2026-12-15，v0.2.53）

- 现象：应用内点「安装」，确认后安装界面根本不出现（用户以为软件自己关了）。
- 根因：NSIS 安装包清单要求提升权限（写 Program Files）。Go 的 `exec.Command` 走 `CreateProcess`，直接失败并返回 `ERROR_ELEVATION_REQUIRED (740)`；此前又叠加了 `HideWindow: true`（就算能启动也会隐藏窗口）。
- 修复：`app/update/launch_windows.go` 改为 `shell32!ShellExecuteW(verb="runas", ..., SW_SHOWNORMAL)`，返回值 `<=32` 视为失败。UAC 确认后向导正常出现。
- 验证技巧：临时 `go test ./app/update -run TestManualLaunchInstaller` 配 `TF_INSTALLER` 启动安装包，再用 PowerShell 查子进程 `MainWindowTitle`/`MainWindowHandle` 判断窗口是否真的可见。
- 副作用：以管理员身份启动的安装进程，非提权的 shell 无法 `taskkill`，会占住 `bin/*-installer.exe`，导致 `makensis` 报 "Can't open output file"。给 `project.nsi` 加了 `ARG_OUT_FILE` 覆盖输出路径来绕开。
- 安装包位置：`<dataDir>/updates/*.exe`；`CleanInstallers(dataDir)` 在启动时删除遗留安装包，UI 显示完整路径并提供「打开所在文件夹」。
## 74. 默认安装目录优先 D 盘（2026-12-15，v0.2.54）

- 需求：默认装 D 盘；用户想装 C 盘自己在向导里「浏览」选；只有 C 盘的机器自动回退 C。
- 实现（`build/windows/nsis/project.nsi` 的 `.onInit`）：
  1. 先读 `HKLM ...\Uninstall\<key> InstallLocation`，已安装过就沿用旧目录（升级不迁移）；
  2. 否则 `$INSTDIR` 兜底为 `$PROGRAMFILES32\${INFO_PRODUCTNAME}`；
  3. 再用 `System::Call 'kernel32::GetDriveTypeW(w "D:\\") i .R2'`，仅当 `$R2 == 3`（固定磁盘）时把 `$INSTDIR` 改成 `D:\Program Files (x86)\...`。
- 为什么不用 `IfFileExists "D:\*.*"`：空的 D 盘/未格式化会误判；`GetDriveType` 返回 1=无根目录、2=可移动、3=固定、5=光驱，语义明确。
- 验证：本机 D 是空光驱（type=5）→ 静默安装落在 `C:\Program Files (x86)\Todo Flow`；把判定盘符临时改成 C、目标改成 `C:\Temp\tfD\Todo Flow` 重新打包后静默安装 → 注册表记录该路径，证明分支可执行。
- 坑：`subst D:` 在 D 已是光驱盘符时会报 "Invalid parameter - D:"，不能用它伪造 D 盘做测试。
## 75. 下载进度不再逐段弹 toast（2026-12-15，v0.2.55）

- 现象：更新下载时右下角堆 5~6 条「下载中 25%/50%…」，遮挡看板。
- 根因：`useAppBootstrap.ts` 的全局监听对 `update:progress` 每 `percent % 25 === 0` 弹一条 toast，与更新面板的进度条重复。
- 修复：删掉该监听；只在下载开始/完成各提示一次（面板仍实时显示进度条）。
- 教训：进度类事件不要同时用「toast 流 + 面板进度条」两种反馈，保留一种即可。
## 76. 搜索框与首列左缘对齐（2026-12-15，v0.2.56）

- 现象：看板左上搜索框紧贴侧边栏，比下面第一列凸出约 10px。
- 原因：`.board-search-slot` 绝对定位 `left: 0`（相对 `.title-row` 的 padding box），而列区 `.scroller` 有 `padding: 4px 10px 14px`，所以列左缘比标题行多 10px。
- 修复：`left: 10px`，保留 `right: 320px` 给右侧控件。实测搜索框与首列 left 均为 60px。
- 教训：绝对定位元素对齐"内容区"时，要把目标容器的内边距算进来，而不是简单写 `left: 0`。
## 77. 列滚动条改自绘，缝隙可拖动（2026-12-15，v0.2.57）

- 现象：点列与列之间的缝隙会让整列滚动，导致无法用空白处左右拖看板。
- 根因：`.col-body` 用原生滚动条，`::-webkit-scrollbar-thumb` 透明但**轨道仍响应点击**（浏览器按轨道翻页），且该点击不会进 JS，拦不住。
- 修复：
  - `.col-body { scrollbar-width: none }` + `::-webkit-scrollbar { display: none }` 彻底禁用原生滚动条；
  - `.col-body` 外套 `.col-body-wrap`（position: relative），内放 `.col-scrollbar`（`pointer-events:none`）与 `.thumb`（`pointer-events:auto`）；
  - 滑块高度/位置由 `scrollTop/scrollHeight/clientHeight` 计算，拖动时按比例反算 `scrollTop`。
- 关键点：容器 `pointer-events:none` + 子元素 `pointer-events:auto` 才能实现"只有滑块吃事件、其余穿透"，这是让缝隙恢复拖动的核心。
## 78. 搜索框对齐到列内容（2026-12-15，v0.2.58）

- v0.2.56 把 `left` 设成 10px 只对齐了 `.column` 外框；但列内部还有 8px 内边距（`col-head` 4px + `col-body` 左右 8px），卡片与"添加任务"条实际从 68px 开始。
- 修正：`.board-search-slot { left: 18px }`（标题行 padding 16px 之外再加 18px = 视觉 68px，与卡片左缘一致）。
- 教训：量对齐要量**内容元素的 rect**（`.card`/`.add-row`），不是容器外框。
## 79. 搜索命中改为文字级高亮 + 回到第一条（2026-12-15，v0.2.59）

- 需求：不要整卡描边，要标出命中的具体文字（浅黄底）；并加「回到第一条」按钮。
- 实现：`TaskCard` 新增 `searchTerm` prop，把标题按关键词切成 `{text,hit,link}` 片段（`pieces`），命中片段输出 `<mark class="search-mark">`；`BoardColumn` 透传 `searchTerm`。
- `BoardView`：删除 `.search-hit` 类的增删，改为 `markActive` 布尔 + `searchTerm = markActive ? committedQuery : ""`；点搜索框外仍把 `markActive` 置 false（黄底消失，关键字保留）。
- 新按钮：`BoardSearch` emit `first`，`BoardView.goFirstSearch()` 把 `searchIndex` 归零后重新定位；按钮用 `‹‹` 文本，`count===0` 时禁用。
- 提醒：正文命中的高亮还没做（正文命中目前只打开详情面板）。
## 80. 只高亮当前结果 + 首条按钮右移（2026-12-15，v0.2.60）

- 问题：v0.2.59 把 searchTerm 传给所有卡片 → 所有含关键词的卡片都黄，看不出当前定位到哪一条。
- 修复：BoardView 增加 `searchTaskId`（= 当前 searchIndex 的 taskId），BoardColumn 只对 `task.id === searchTaskId` 的卡片传 searchTerm。
- 按钮：`BoardSearch` 里顺序改为 `输入框 → 计数 → ‹ → › → « 第一条`，并新增 `board.searchFirstLabel` 五语言短文案；样式改为描边胶囊按钮。
- 教训：搜索高亮要区分"全部命中"与"当前定位"，否则用户无法判断当前项。
## 81. 查看任务不计入高频排序（2026-12-15，v0.2.61）

- 问题：`selectTask()` 里也调了 `bumpUsage()`，点开详情就算一次使用，浏览一遍就把某列顶到最前。
- 修复：`selectTask` 不再计数；计数只在「新增（BoardView.addTo）、勾选（toggleTask）、修改/删除（stores/tasks update/remove）」发生。
- 计数实现抽到 `composables/useListUsage.ts`（`listUsage` + `bumpUsage`），BoardView 与 tasks store 共用，避免两处各写一份 localStorage 逻辑。
- 已知边界：修改/删除按任务的 `listId` 计数，在「按分组/按标签」分组下不一定等于所在列的 key（清单分组下完全准确）。
## 82. 详情页恢复标签编辑（2026-12-15，v0.2.62）

- 现象：卡片底部有标签（如 download-ebook），但点开详情后看不到也无法编辑——极简详情重构时删掉了 `TagPicker.vue`，标签只剩卡片展示。
- 修复：新增 `components/task/TagEditor.vue`，挂在 `TaskDetail.vue` 的 `.due-row`（日期胶囊右侧）。
  - 已挂标签渲染成 chip，`×` 立即移除；
  - 「新建标签」下拉支持选已有标签或输入新名称新建（`tags.create({ id: "", name, color: null })` 后立即 `tasks.update(tagIds)`）；
  - 点外部 / Esc 关闭（capture 阶段 `pointerdown` 监听 + `rootRef.contains` 判断）。
- 索引纠正：`components_task.md` 里 `DetailSchedule`/`NotesEditor`/`ReminderList`/`AttachmentList`/`TagPicker` 这些已删除的文件条目一并清理，避免索引指向不存在的代码。
- 测试注意：新建标签会写 `tags` 表，验证后必须删除该行（本次用一次性 Go 脚本 `DELETE FROM tags WHERE name=?`，脚本未提交）。
## 83. 彻底移除标签功能（2026-12-15，v0.2.63）

- 需求：用户不要标签，导入进来带的标签也一起清掉，任务本身不变。
- 前端：卡片/列表行删掉 `.tag` 渲染与样式；`TaskDetail` 去掉 `TagEditor`；`QuickAddModal` 去掉标签解析写入；`BoardView` 去掉 `groupBy === "tag"` 分支；`ListHeader` 去掉「按标签分组」选项；`CardFieldsEditor` 只留 date/priority/subtasks；`ImportPreviewModal` 去掉标签计数；`useAppBootstrap` 不再加载 tags store。
- 删除文件：`components/task/TagEditor.vue`、`stores/tags.ts`（v0.2.62 刚加的编辑器，随后按需求移除，避免留死代码）。
- 后端：新增 `app/db/migrations_v5.go`（`DELETE FROM task_tags; DELETE FROM tags;` + `group_by='tag'` 回落 `section`），在 `migrate.go` 注册 v5；`app/backup/import_csv.go` 删掉 `ensureTags` 与 tagIDs 缓存；`app/settings/schema.go` 的 `appearance.cardFields` 默认去掉 `tags`。
- 兼容：`tags` / `task_tags` 表与 `TagService`/`TagStore`、同步协议保留，避免旧客户端与服务器数据报错；UI 不再产生与展示。
- 教训：删功能要连"一次性数据清理"一起做，并用迁移版本号保证只跑一次（单测 `TestMigrationV5PurgesTags` 覆盖）。

## 84. 静默启动保持隐藏（2026-12-24，v0.2.64）

- 现象：设置里开了「开机时静默启动」，但每次开机仍弹出主窗口，任务栏也有按钮。
- 根因：`CreateWindow` 虽然把 `Hidden` 设成 `LaunchMode()=="tray"`，但按 `window-state.json` 又设置了 `StartState=WindowStateMaximised`（上次关闭时窗口最大化）。Wails 在创建窗口时执行 `ShowWindow(SW_MAXIMIZE)`，而 `ShowWindow` 即使没带 SW_SHOW 语义也会显示隐藏窗口，于是窗口露出并占住任务栏。`--silent` 参数与注册表项本身没有问题。
- 修复：
  - `app/platform/desktop.go`：`hidden := LaunchMode()=="tray"` 时不再套用最大化/最小化 StartState，改为记录 `pendingMaximise`；`registerWindowEvents` 监听 WindowShow 标记 `windowShown`。
  - `app/platform/window_control.go`：`ShowWindow` 首次显示时补做 `Maximise()`；`SaveWindowState` 在窗口从未显示过时直接返回，避免隐藏窗口的临时几何覆盖 `window-state.json`。
- 验证：`window-state.json` 为 `maximised:true` 时 `--silent` 启动后 `MainWindowHandle=0`、`IsWindowVisible=false`；二次启动单实例唤出后 `IsWindowVisible=true`、`IsZoomed=true`，状态文件保持 `maximised:true`。
- 教训：排查"隐藏窗口为何可见"时，先看 Wails 创建阶段对 StartState 的处理（最大化/最小化都会调用 ShowWindow），不要只盯 `Hidden` 选项。

## 85. 静默启动对任意冷启动生效 + 打开主窗口样式（2026-12-24，v0.2.65）

- 需求：勾选静默启动后，只要软件没在运行，手动双击/开始菜单/开机自启都只显示托盘图标；按快捷键或点击托盘图标才显示主窗口；`launch.mode`（打开主窗口时的窗口状态）控制呼出时的样式（普通/最大化/恢复上次关闭时的样式），未开静默时也控制启动样式。
- 实现：
  - `window_start.go` 新增 `hiddenStart(silentArg, startupSilent, launchMode)`：`--silent`、`general.startupSilent`、`launch.mode=tray` 任一成立就冷启动隐藏；`LaunchMode()` 改用该函数（隐藏时返回 tray）。
  - `resolveWindowStart` 按 `launch.mode` 决定 StartState：normal 强制普通（不再被上次最大化覆盖）、maximized 最大化、minimized 最小化、last 读取 `window.restoreLastState`+`window-state.json`；hidden 时一律普通 StartState（避免 Wails `ShowWindow(SW_MAXIMIZE)` 露出隐藏窗口）。
  - `ShowWindow` 记录 `wasHidden := !IsVisible()`；从隐藏状态打开（托盘点击 `ToggleWindow`、快捷键、单实例 `ShowWindow` 共用路径）时调用 `applyOpenStyle`，用 `openStyleMaximised(mode, restoreLast, st)` 决定 Maximise/UnMaximise。`HideWindow` 先 `SaveWindowState`，保证 last 模式的“上次关闭样式”准确。
  - `launch.mode` 去掉 restart 标记（下一次打开立即生效）；五语言文案更新为“启动时静默启动 / 打开主窗口时的窗口状态 / 恢复上次关闭时的样式”，`window.restoreLastState` 描述改为尺寸/位置/最大化状态的记忆开关。
- 验证：`general.startupSilent=true` 直接启动（无 `--silent`）→ `MainWindowHandle=0`、`IsWindowVisible=false`、`runtime-status.json` `launchMode=tray`/`silentArg=false`；第二实例唤出（同一 ShowWindow 路径）按模式 normal 非最大化 / maximized 最大化 / last 依 `window-state.json` 恢复；`WM_CLOSE` 隐藏到托盘后再唤出保留最大化。测试后已还原 `general.startupSilent=false`、`launch.mode=normal` 与原始 `window-state.json`。
- 教训：入口（托盘/快捷键/单实例/启动）共享 `ShowWindow` 时，把窗口打开样式的决定集中在一个纯函数里，避免只改启动路径而遗漏托盘/快捷键；窗口状态必须在隐藏前保存。

## 86. 逾期/每日摘要通知列出具体任务（2026-12-25，v0.2.66）

- 现象：右下角通知带「滴」声，但只显示「Todo Flow / 任务提醒 · 3」，看不出是哪几条任务。
- 根因：这是每日逾期提醒 `fireOverdueReminders`：只统计数量，标题用 `notifyTitle`，正文拼成 `reminderTitle · N`；每日摘要 `fireDailyDigest` 同理。Windows 通知数据库 `wpndatabase.db` 中查到对应 Toast（标题 `Todo Flow`、正文 `任务提醒 · 3`）。
- 修复：
  - 新增 `app/reminder/notification_text.go`：`taskListNotification()` 生成标题与正文（最多 3 条任务标题，逐行；超出追加「另有 N 条」；`hideContent` 时只留分类标题与通用正文）；`dueTaskTitles(op, today, wantTitles)` 查总数与前 3 条（`ORDER BY due_date ASC, created_at ASC`）。
  - `fireOverdueReminders` 标题 `overdueTitle`（逾期任务）、`fireDailyDigest` 标题 `dailyTitle`（今日待办）；`i18n.go` 五语言补 `overdueTitle`/`moreTasks`。
  - 到期任务提醒与习惯提醒本来就带任务名/习惯名，未改。
- 验证：单测 3 个新增通过；真实 Toast 通过临时开启每日摘要（00:00）触发，`wpndatabase.db` 新增「逾期任务」与「今日待办」两条，正文逐行为 3 条任务标题（多行 CDATA）。测试后恢复设置/窗口状态并删除 `sync_state` 的 `overdue:2026-12-25`/`digest:2026-12-25`。
- 教训：通知文案必须包含“是哪一条”的具体标识；只报数量的每日提醒要列标题，同时保留 `hideContent` 脱敏路径。

## 87. 列头标题占满宽度并去掉标题加号（2026-12-26，v0.2.67）

- 现象：顶部分组标题只显示到约一半就出现省略号，右侧其实还空着；列头右侧多余的「+」与列体第一行「添加任务」重复。
- 根因：`frontend/src/styles/board-column.css` 的 `.name { max-width: 160px }` 硬限制标题宽度；`BoardColumn.vue` 列头还有 `.add` 按钮；标题行子项未做弹性分配，计数/菜单/加号都靠左。
- 修复：`.name` 去掉 max-width，改为 `flex: 1 1 auto; min-width: 0`；`.count` 与 `.col-menu-wrap` 设为 `flex: none`，标题占满剩余宽度、计数与菜单靠右；删除列头 `.add` 按钮（列体「添加任务」入口不变，`beginAdd` 继续使用）。
- 实测（CDP，320px 宽列）：修复前 `.name` 宽 93px（短标题）/最多 160px；修复后 `.name` 宽 246px（列左 60、标题盒 67–313、计数 325–341、菜单 347–370），`.col-head .add` 数量为 0；长标题 `clientWidth=246`、`scrollWidth=622` 时正确出现省略号，正常标题不省略。截图确认长标题只在自己内容需要时截断、计数与菜单靠右、加号消失。
- 教训：标题栏「左侧标题 + 右侧辅助控件」要用 `flex:1 1 auto; min-width:0` 的标题盒，不要给标题固定 max-width；控件包裹层也要 `flex:none` 防止被挤压。

## 88. 修复开机双启动破坏静默启动（2026-12-27，v0.2.68）

- 现象：勾选「启动时静默启动」后，手动打开只进托盘，但开机自启后仍看到主窗口。
- 根因：旧版本用 Wails Autostart 写入 `HKCU\...\Run\todo-flow`（无 `--silent`）；v0.2.41 起自写 `Todo Flow`（带 `--silent`），但从未清理旧 `todo-flow`。残留时开机拉起两个实例，单实例回调 `OnSecondInstanceLaunch` 无条件 `ShowWindow()` → 主窗口被第二个实例呼出。复现：0.2.67 构建，`startupSilent=true`，先 `--silent` 启动再 400ms 后无参启动 → `IsWindowVisible=true`。
- 修复：
  - `app/platform/autostart_windows.go` 在应用自启设置时调用 `cleanupStaleRunValues`，删除 Run 下除 `Todo Flow` 外指向当前 exe 的值，以及旧 Wails 值 `todo-flow`（指向 `todoflow.exe`）；`autostart_match.go` 提供 `commandExecutable`/`windowsBase`/`sameWindowsExe`/`isStaleRunValue` 纯函数。
  - `window_control.go` 新增 `HandleSecondInstance()`：主实例为静默/仅托盘启动且窗口当前隐藏时忽略重复启动（保持托盘）；`window_start.go` 新增 `secondInstanceShowsWindow(visible, LaunchMode())` 判定并在 `window_start_test.go` 覆盖；`main.go` 单实例回调改用它。
  - 五语言「启动时静默启动」说明明确「手动打开软件或开机自启时都只显示托盘图标」。
- 验证：修复后同一重复启动场景 `MainWindowHandle=0`、`IsWindowVisible=false`；临时写入 `todo-flow` 与 `Todo Flow Stale` 指向当前 exe，启动后两者被删除；`startAtLogin=true`+`startupSilent=true` 写出的 Run 为 `"…\todoflow.exe" --silent`，用该命令启动 `launchMode="tray"`、`silentArg=true`、窗口隐藏。测试后已还原设置/注册表。
- 教训：改开机自启实现时要迁移/清理旧版本的启动项；单实例回调在静默隐藏场景不应无条件 ShowWindow。

## 89. 发布说明历史迁移警告与防回归校验（2026-12-27）

- 问题：v0.2.66 线上正文已修复旧标签清理迁移警告，但本地五语说明未同步，v0.2.67 与 v0.2.68 再次写出“从 v0.2.X 及更早版本升级：沿用原安装目录，数据不受影响”，遗漏 v5 迁移对未迁移旧库的清理影响。`docs/RULES.md` 不存在，实际按 `AGENTS.md` + `docs/AI_SYSTEM_RULES.md` + `docs/AI项目开发补充指南.md` + `docs/release-guide.md` 执行。
- 事实来源：
  - `app/db/migrate.go` 按 `schema_migrations` 跳过已执行版本，迁移列表只到 v5；`app/db/migrations_v5.go` 的 `schemaV5PurgeTags` 会删 `task_tags`、`tags` 并把 `group_by='tag'` 的清单重置为 `section`，仅对尚未执行 v5 的旧库运行。
  - `app/backup/backup.go` 的 `Restore` 用 `restoreTables` 复制数据表（含 tags/task_tags/lists），但保留当前 `schema_migrations`（不重跑 v5）。旧备份恢复到新版不能承诺找回可见、可用的标签，也不承诺降级或恢复路径。
- 修复：
  - 新增共享模板 `docs/releases/_shared/upgrade-migration-warning.md`（含 v0.2.63 已完成迁移不重复、v0.2.62/未迁移库首次清理、旧版设置→数据→立即备份→校验→另存 `.db`、旧备份不恢复标签、不承诺降级/恢复路径；五语）。
  - v0.2.67、v0.2.68 本地五语 `docs/releases/...` 更新说明按模板补齐；简体中文 README 同时补「其他语言升级提醒」四条。线上用 `gh release edit --notes-file` 仅替换正文（v0.2.67/v0.2.68）；未改 Tag、未重打 Tag、未上传/重建附件、未发新版本。
  - 新增 `tools/releasecheck/release_notes_test.go`：检查最新（或 `RELEASE_TAG` 指定）目录五语文件必需警告要点；简体中文正文须含另外四语要点；拦截未带任务/标签限定或“all earlier versions”式的数据不受影响声明。`ci.yml` Go job、`release.yml` validate job（带 RELEASE_TAG）、`Taskfile.yml check:release-notes` 都接入。
  - `docs/AI项目开发补充指南.md` 增加 §14.2.5 强制规则并在 §14.2.4 提校验；`docs/release-guide.md`、`docs/releases/README.md`、`docs/tree/docs_releases.md`、`docs/root/ROOT_MAP_docs_build.md`、`docs/tree/_root.md` 同步。
- 验证：
  - `go test ./tools/releasecheck -count=1 -v` 通过（v0.2.68 正向；v0.2.66 旧正文被拦截：缺少警告要点 + 含未限定“数据不受影响”）；单测的旧五语错误句/“所有更早版本升级均不影响数据”被拒绝，带任务/标签限定语句放行。
  - 线上更新前后：v0.2.67/v0.2.68 仅 `body` 变化；`id/tagName/name/isDraft/isPrerelease/publishedAt/url` 不变；各 5 个附件 name/size/digest 完全一致。更新后的线上 body 与本地 `README.md` 一致。
  - 未改历史迁移逻辑、未恢复标签功能、未 bump 版本、未发新 Release。
- 教训：发布说明要按“数据是否已完成历史迁移”分段表述，不能因本版本无新迁移就写所有旧版本数据不受影响；共享模板 + 五语本地文件 + CI/release 强制检查 + 简体正文内嵌其他语言提醒四层兜底。

## 90. 看板搜索三筛选实时定位与窗口重显复位（2026-12-30，v0.2.69）

- 搜索需求：顶部单搜索框右侧三个可多选筛选按钮（看板/任务/正文）；至少勾一个后输入即实时搜索并自动定位，无需 Enter；同时多选仍按 看板列标题 → 任务标题 → 任务正文 排序；点击搜索区域外任何位置清空关键词、取消全部勾选、清除高亮。
- 复位需求：主窗口从隐藏状态重新显示（快捷键/托盘/任意入口，`app:visibility true` 使 `ui.windowHidden` true→false）时，横向看板回最左、每列纵向回顶部，并清空搜索 query/筛选勾/高亮；做成 `window.resetBoardOnShow`（boolean，ScopeLocal，默认 true），关闭时保留上次滚动与搜索状态。
- 实现：新增 `frontend/src/utils/boardSearch.ts`（分层匹配、多选、去 `[[tf:id]]` 标记、高亮切片）与 `boardColumnLabel.ts`（列显示标题翻译共用）；`BoardSearch.vue` 加 `看板/任务/正文` 勾选（右侧）、`searchScopeHint`；`BoardView.vue` 去 `committedQuery`，改 `searchScopes` + `watch` 实时 `applySearchMatch`，`clearSearch` 清空全部搜索状态、`onDocPointerDown` 外部清空并 blur，列标题命中给 `.name` 加 `.search-mark`，新增 `resetBoardViewOnShow` 与 `watch(ui.windowHidden)`（受 `settings.resetBoardOnShow` 控制）；`BoardColumn.vue` 用 `boardColumnLabel` 并支持列标题高亮；`app/settings/schema.go`/`SettingsWindow.vue`/`stores/settings.ts` 加设置与 getter；5 个 locale ts + 5 个 settings locale 文案；`go run ./tools/gen-web-schema` 更新 `settings-schema.json`。
- 验证：`boardSearch.test.ts` 8 例；vitest 76 通过；`go vet ./...`、`go test ./...`、`gofmt -l`、`vue-tsc --noEmit`、`npm run build`、`go test ./tools/releasecheck` 通过。CDP 实测未勾筛选提示「先勾选搜索范围」，仅看板「导入」1/2 并高亮「导入清单」，加任务 1/4，下一条顺序为列→任务标题；全选后 1/4 首条；任务卡 pointerdown 后 query 空、0 勾选、0 高亮。复位：scrollLeft 150.4、某列 scrollTop 200、搜索看板+任务；派发 app:visibility(false→true) 后 scrollLeft=0、所有列 scrollTop=0、query 空、无勾选、无高亮；`window.resetBoardOnShow=false` 时同场景状态保留。设置页「窗口行为」可见新开关。
- 未验证：真实鼠标/触控板/Shift+滚轮手势（用 CDP 设实际 scrollLeft/scrollTop 验证复位逻辑）；真实重启端到端；代码签名、Docker、macOS/Linux/ARM64。
- 教训：搜索范围优先级与点击外部清空是两套状态，清空必须同时覆盖 query、scopes、markActive、index、lastColumnEl；窗口重显复位要复用既有 `app:visibility`/`ui.windowHidden` 事件而不改后端窗口逻辑；新设置默认值必须同步 schema、前端 getter、五语文案与 web schema。

## 91. 搜索防抖/输入法保护与隐藏时复位（2026-12-30，v0.2.70）

- 问题：v0.2.69 正文命中调用 `tasks.select()` 自动弹详情（应为只定位高亮任务卡，用户手动点击）；每输入一个字符立刻 `applySearchMatch`/`scrollIntoView`，输入法选字期间画面来回跳；`window.resetBoardOnShow` 在显示时复位，打开可见旧位置一瞬再复位。
- 修复：
  - `BoardSearch.vue` 本地 `composing`：`compositionstart/end` 才 emit `update:query`，组合中输入不触发搜索；`event.isComposing` 的 Enter 不提交；向 BoardView 发 `composition-start/end`。
  - `BoardView.vue`：`SEARCH_DEBOUNCE_MS=600`、`searchComposing`、`searchTimer`、`cancelPendingSearch()`、`scheduleSearch()`、`runSearchNow()`；输入/范围变化先清旧高亮并排 600ms 计时；Enter/上一条/下一条/回到第一条取消计时并立即定位；点击外部 `clearSearch()` 取消计时；移除 `if (match.field === "body") tasks.select(...)`。
  - `TaskCard.vue` 新增 `searchActive` prop → `.card.search-hit` 黄色边框/光晕；`BoardColumn.vue` 给当前 searchTaskId 的卡片传 `search-active`；正文命中只读定位/高亮不打开详情。
  - `BoardView.vue` 复位改为 `watch(ui.windowHidden, {flush:"sync"})` 的 false→true（隐藏时）调用 `resetBoardViewOnHide()`：`.scroller.scrollLeft/scrollTop=0`、所有 `.col-body.scrollTop=0`、`clearSearch()`；显示时不再执行，因此无闪动。
- 验证：CDP 可见窗口——仅任务输入「导入」100ms 无 marks/hitCards，800ms 后 1/2 有命中卡；合成 compositionstart→input(CSV)→compositionend：组合中 100/800ms 无查询/高亮，compositionend 后 100ms 无高亮、800ms 后 1/1 且 `.card.search-hit` 为「导入验收 001」、详情不自动打开；手动 pointerdown+click 后详情打开并清空；Enter 80ms 立即定位；点外部后 700ms 不反弹。仅派发 app:visibility(false) 时已 scrollLeft=0、所有 scrollTop=0、input 空、无勾选/高亮；再派发 true 保持。`window.resetBoardOnShow=false` 时隐藏/显示后状态保留。
- 测试：`go vet ./...`、`go test ./...`、`gofmt -l`、`vue-tsc --noEmit`、vitest 76 通过、`npm run build`、`go test ./tools/releasecheck` 通过。
- 未验证：真实输入法候选窗（合成 composition 事件）；真实鼠标/触控板手势；真实重启；代码签名、Docker、macOS/Linux/ARM64。
- 教训：输入法保护要同时对组合态和防抖计时做取消/重排，并给 Enter 加 isComposing 守卫；正文命中不能复用“打开详情”行为，只用 card-level 高亮；隐藏时复位要监听 hidden 变 true 并用同步 watcher，避免重显时一帧旧位置。

## 92. 隐藏前预复位握手消除重显闪动（2026-12-30，v0.2.71）

- 现象：v0.2.70 把复位放在窗口隐藏事件，但用户仍看到重显时闪一下/像加载一下；该功能之前（保留旧滚动位置）不会闪。
- 根因：WebView2 在窗口隐藏时不重绘；DOM 虽在隐藏时已清空，最后呈现的一帧仍是旧滚动/搜索画面。重新显示时 WebView 先呈现旧帧再刷新，产生闪动。
- 修复：隐藏前先复位并完成一帧：
  - 后端 `Desktop.HideWindow()` → `hideWindow(true)`；`window_hide_flow.go` 的 `hideFlow` 在开启 `window.resetBoardOnShow` 时设置 pending、启动 200ms fallback、发 `app:before-hide`，收到前端 `app:hide-ready`（`main.go` 的 `app.Event.On(core.EventHideReady)` → `ConfirmHide()`）后才 `hideNow`（SaveWindowState/Hide/Emit false）；设置关闭直接 `hideNow`；minimize-to-tray 走 `hideWindow(false)`。
  - 前端 `useAppBootstrap` 监听 `app:before-hide` → `ui.requestBoardReset()` → `nextTick` → 双 `requestAnimationFrame`（120ms 竞速）→ `platform.events.emit("app:hide-ready")`；`ui` 新增 `boardResetNonce`/`requestBoardReset`；BoardView `watch(() => ui.boardResetNonce, resetBoardViewBeforeHide, {flush:"sync"})` 取代原 `ui.windowHidden` watch。
  - 新增 Hub 事件 `app:before-hide` / `app:hide-ready`；`window_hide_flow.go` 新文件；desktop.go 加隐藏协调字段并调整 minimize 路径（仍 ≤300 行）。
- 验证：用真实 `HideWindow()`/`ShowWindow()` 绑定（不是模拟 visibility 事件）记录 rAF：隐藏前旧帧（scrollLeft≈5.6、首列 scrollTop=200、query 导入、1 个高亮）→ 仍 `document.hidden=false` 时出现复位帧（left=0、全列 top=0、无 query/勾选/高亮）→ 然后才隐藏 → 显示后第一帧直接复位。`resetBoardOnShow=false` 时真实隐藏/显示均保留状态。另经 CDP 真实隐藏，不靠手动派发 visibility。
- 测试：`go vet ./...`、`go test ./...`、`gofmt -l`、`vue-tsc --noEmit`、vitest 76、`npm run build`、`go test ./tools/releasecheck` 通过。
- 未验证：无 CDP 附着的肉眼观感；真实输入法候选窗；真实重启；代码签名、Docker、macOS/Linux/ARM64。
- 教训：仅改 DOM 状态不等于下一帧已呈现；对有“窗口恢复旧帧”问题的 WebView2，需要在窗口仍可见时完成重绘并握手后再隐藏。
