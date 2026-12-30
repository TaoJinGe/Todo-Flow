# 发布说明目录

每个正式版本对应一个目录：`docs/releases/vX.Y.Z/`，包含五份语言一致的发布说明：

| 文件 | 语言 |
| --- | --- |
| `README.md` | 简体中文（默认及内容基准） |
| `README.en.md` | English |
| `README.es.md` | Español |
| `README.zh-TW.md` | 繁體中文 |
| `README.ja.md` | 日本語 |

发布说明顶部必须有五语言导航，并链接到同一标签下的对应文件；每份说明末尾提供返回 Release 的链接。

## 更新说明（强制）

自 v0.2.63 起，每个版本的五语「更新说明 / Upgrade notes」都必须保留**旧标签清理迁移**警告，即使本版本没有新增数据库迁移。统一文案见 [`_shared/upgrade-migration-warning.md`](_shared/upgrade-migration-warning.md)（把 `{{VERSION}}` / `{{PREVIOUS_VERSION}}` 替换为实际版本）。

必须说明：v0.2.63 及以后、已完成该迁移的数据库不会重复执行；v0.2.62 或更早版本/尚未迁移的旧库首次打开仍会清理旧标签与任务标签关联，并把按标签分组的清单重置为按分组；保留旧标签需在旧版「设置 → 数据 → 立即备份」并对备份「校验」后另存 `.db`；把旧备份恢复到新版不承诺找回可见、可用的标签，不承诺降级或恢复路径。

禁止“从 vX 及更早版本升级，数据不受影响”等整体数据安全声明。简体中文 `README.md` 兼作 GitHub Release 正文，必须同时包含「其他语言升级提醒」四条；另外四个语言文件各写本地化段落。

发布前运行 `go test ./tools/releasecheck -count=1 -v`（或 `task check:release-notes`）；CI 与 release workflow 已强制执行该检查。

## 已发布版本

| 版本 | 发布日期 | 说明 |
| --- | --- | --- |
| [v0.2.71](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.71) | 2026-12-30 | 隐藏前先复位并完成一帧绘制，消除重显闪旧画面 |
| [v0.2.70](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.70) | 2026-12-30 | 搜索输入法保护/600ms 防抖、正文只高亮任务卡；隐藏时复位看板 |
| [v0.2.69](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.69) | 2026-12-30 | 看板搜索三筛选按钮实时定位；窗口重显复位看板开关 |
| [v0.2.68](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.68) | 2026-12-27 | 修复开机双启动导致静默启动失效 |
| [v0.2.67](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.67) | 2026-12-26 | 列头标题占满剩余宽度并去掉标题加号 |
| [v0.2.66](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.66) | 2026-12-25 | 逾期/每日摘要通知列出具体任务标题 |
| [v0.2.65](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.65) | 2026-12-24 | 静默启动对任意冷启动生效，窗口样式用于呼出主窗口 |
| [v0.2.64](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.64) | 2026-12-24 | 静默启动不再弹出主窗口与任务栏按钮 |
| [v0.2.63](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.63) | 2026-12-15 | 彻底移除标签功能 |
| [v0.2.62](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.62) | 2026-12-15 | 详情页恢复标签编辑 |
| [v0.2.61](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.61) | 2026-12-15 | 查看任务不再计入高频排序 |
| [v0.2.60](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.60) | 2026-12-15 | 只高亮当前结果、首条按钮右移带文字 |
| [v0.2.59](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.59) | 2026-12-15 | 搜索命中改为文字高亮 + 回到第一条 |
| [v0.2.58](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.58) | 2026-12-15 | 搜索框与列内容左缘对齐 |
| [v0.2.57](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.57) | 2026-12-15 | 自绘列滚动条，缝隙可拖动 |
| [v0.2.56](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.56) | 2026-12-15 | 搜索框与列左缘对齐 |
| [v0.2.55](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.55) | 2026-12-15 | 去掉下载进度的重复提示 |
| [v0.2.54](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.54) | 2026-12-15 | 默认安装目录改为 D 盘（无 D 回退 C） |
| [v0.2.53](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.53) | 2026-12-15 | 修复安装程序无法启动（UAC）与安装包清理 |
| [v0.2.52](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.52) | 2026-12-15 | 回车提示、点按取消高亮、单列滚动规则 |
| [v0.2.51](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.51) | 2026-12-15 | 设置搜索定位高亮、搜索框靠左、光标修复 |
| [v0.2.50](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.50) | 2026-12-14 | 回车搜索、命中高亮、添加分组修复 |
| [v0.2.49](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.49) | 2026-12-14 | 搜索框移到标题栏并放大 |
| [v0.2.48](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.48) | 2026-12-14 | 列表模式铺满窗口 |
| [v0.2.47](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.47) | 2026-12-14 | 添加任务支持多行、无日期卡片去掉空白 |
| [v0.2.46](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.46) | 2026-12-14 | 看板顶部搜索框（标题/正文定位） |
| [v0.2.45](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.45) | 2026-12-14 | 移除隐藏列功能 |
| [v0.2.44](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.44) | 2026-12-14 | 卡片标题最多 6 行，超出省略 |
| [v0.2.43](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.43) | 2026-12-14 | Shift+滚轮不再点亮多列滚动条 |
| [v0.2.42](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.42) | 2026-12-14 | 修复更新安装白屏：改由安装程序关闭应用 |
| [v0.2.41](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.41) | 2026-12-14 | 开机静默启动、重命名退出、隐藏空收集箱 |
| [v0.2.40](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.40) | 2026-12-13 | 应用内安装先退出应用，安装包自动关闭残留进程 |
| [v0.2.39](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.39) | 2026-12-13 | 滚轮调速、隐藏列持久化、高频排序等 6 项修复 |
| [v0.2.38](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.38) | 2026-12-13 | 字体大小设置全局生效 |
| [v0.2.37](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.37) | 2026-12-13 | 拖动列到边缘自动横向滚动 |
| [v0.2.36](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.36) | 2026-12-12 | 空白处拖动平移、底部滚动条按需显示 |
| [v0.2.35](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.35) | 2026-12-12 | 修复设置遮挡页面与列菜单失效 |
| [v0.2.34](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.34) | 2026-12-12 | 列菜单单例化、列宽 320、设置改悬浮窗 |
| [v0.2.33](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.33) | 2026-12-12 | 列拖拽改为浮起跟手 + 实时让位 |
| [v0.2.32](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.32) | 2026-12-12 | 修复空列被挤窄（.empty 类冲突） |
| [v0.2.31](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.31) | 2026-12-12 | 正文去边框、回车切行 |
| [v0.2.30](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.30) | 2026-12-12 | 收集箱可删（清空并隐藏）、列可隐藏与恢复 |
| [v0.2.29](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.29) | 2026-12-11 | 看板列拖拽排序（含吸附落点） |
| [v0.2.28](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.28) | 2026-12-11 | 浮窗标题自适应、正文混排子任务 |
| [v0.2.27](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.27) | 2026-12-11 | 列滚动条默认隐藏、悬停显示并现代化 |
| [v0.2.26](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.26) | 2026-12-11 | 清空本列、删除失败不再静默 |
| [v0.2.25](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.25) | 2026-12-11 | 右键删列、列宽固定、列内滚动 |
| [v0.2.24](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.24) | 2026-12-11 | 导入按看板列分列、去掉列头折叠箭头 |
| [v0.2.23](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.23) | 2026-12-11 | 滴答清单 CSV 双向兼容（导入/导出） |
| [v0.2.22](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.22) | 2026-12-11 | 添加条与正文拉开间距 |
| [v0.2.21](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.21) | 2026-12-11 | 编辑浮窗四项调整：去勾选、添加条上移、正文滚动、日期胶囊 |
| [v0.2.20](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.20) | 2026-12-11 | 子任务回到看板（缩进预览 + 无框勾选） |
| [v0.2.19](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.19) | 2026-12-11 | 详情去掉「更多」、正文化、删 5 个无入口组件 |
| [v0.2.18](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.18) | 2026-12-11 | 改名框与添加分组框统一 |
| [v0.2.17](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.17) | 2026-12-11 | 撤销列内分割线，改为浅灰条+纯白分隔 |
| [v0.2.16](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.16) | 2026-12-11 | 添加任务与任务区之间补分割线 |
| [v0.2.15](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.15) | 2026-12-11 | 详情极简化、子任务可拖进拖出 |
| [v0.2.14](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.14) | 2026-12-11 | 任务右键菜单、添加分组入列头、列标题可就地改名 |
| [v0.2.13](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.13) | 2026-12-11 | 添加任务/添加分组交互对齐滴答清单 |
| [v0.2.12](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.12) | 2026-12-10 | 左侧图标栏 9 个图标全部重绘并放大 |
| [v0.2.11](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.11) | 2026-12-10 | 添加任务条变浅加宽、习惯图标去重、悬停提示即时 |
| [v0.2.10](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.10) | 2026-12-10 | Shift+滚轮横滑、侧栏贴顶、logo 同源、任务栏图标 |
| [v0.2.9](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.9) | 2026-12-10 | 不再显示「已逾期」，过去日期直接显示并变红 |
| [v0.2.8](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.8) | 2026-12-10 | 去掉卡片左侧红条，逾期只变红日期；添加任务改为灰底整条 |
| [v0.2.7](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.7) | 2026-12-10 | 无边框窗口与自绘标题栏、添加任务置顶、分组名就地改名 |
| [v0.2.6](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.6) | 2026-12-10 | 极简任务详情与统一日期选择器 |
| [v0.2.5](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.5) | 2026-12-10 | 右上角图标精简、托盘唤回窗口修复 |
| [v0.2.4](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.4) | 2026-12-10 | 移除「今日」「收集箱」入口与页面 |
| [v0.2.3](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.3) | 2026-12-10 | 看板末尾「添加分组」按钮、空分组浅灰底色 |
| [v0.2.2](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.2) | 2026-12-10 | 安装完成页「立即运行」默认勾选 |
| [v0.2.1](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.1) | 2026-12-10 | 回档：恢复左侧图标栏入口与启动默认页（v0.2.0 误删了图标栏） |
| [v0.2.0](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.0) | 2026-12-09 | 单页待办看板（列 = 清单）、托盘重复图标与勾选框比例修复、安装完成页可勾选启动 |
| [v0.1.4](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.4) | 2026-12-09 | 勾选框改为圆角方形（蓝底白色对勾），修复对勾图标被压缩不显示 |
| [v0.1.3](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.3) | 2026-12-09 | 界面精简：侧栏单入口、分组已完成折叠、任务详情浮窗；修复已完成任务不显示 |
| [v0.1.2](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.2) | 2026-12-09 | 修复 v0.1.1 安装程序：选盘符后路径不更新、下拉文字可被划选；桌面端功能不变 |
| [v0.1.1](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.1) | 2026-12-09 | 安装程序改造：五语言可选、安装盘符下拉、默认 `C:\Program Files (x86)\Todo Flow`、修复卸载残留空目录；**该版安装程序存在上述两个缺陷，请使用 v0.1.2** |
| [v0.1.0](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.0) | 2026-12-08 | 首个正式版本：Windows x64 安装版/绿色版、服务端 Windows/Linux 二进制、SHA-256 校验清单；说明见 `docs/releases/v0.1.0/` |

## 约定

- 发布说明只写真实功能、真实修复与真实下载附件。
- 不虚构平台支持、安装包、校验和或测试结果。
- 版本目录在打标签前提交；标签推送后由 `.github/workflows/release.yml` 校验文件完整性并自动发布。
- 若 Actions 不可用，按补充指南 14.2.1 改用本地等价构建完成同等校验，再手工上传附件并把说明与校验值记录到 `docs/PROJECT_CONTEXT.md`。
