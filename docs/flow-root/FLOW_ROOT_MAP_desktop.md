# FLOW_ROOT_MAP_desktop —— 桌面端任务 / 清单 / 看板 / 设置 / 窗口快捷键 / 提醒

> 范围：桌面客户端主工作区（Wails + Vue 3）中由用户直接触发的任务、清单、看板、设置、窗口与提醒链路。
> 事实来源：`frontend/src/**`、`app/service/**`、`app/store/**`、`app/platform/**`、`app/reminder/**`。
> 使用方式：先按“功能域”定位本文件条目，再进入对应 `FLOW_TREE` 按 `FLOW_ID` 查触发点、前端函数、后端入口、数据与状态变化。
> 约束：本文件只做功能域导航，不写完整链路；`FLOW_ID` 的唯一定义在 `/docs/flow-tree/*.md`。本文件 ≤300 行。

## 任务生命周期
- 功能域：任务创建、编辑、完成、删除、恢复、批量、复制、排序、移动、重复规则。
- 功能范围说明：从全局快速添加、列表/看板新建，到详情编辑、完成勾选、回收站恢复/清空、批量操作、拖拽排序、跨清单移动和重复任务生成。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/tasks.md`
- 主要入口页面：`/today`、`/inbox`、`/tomorrow`、`/next7`、`/all`、`/completed`、`/list/:id`、`/trash`；全局快速添加弹层。
- 高影响提示：写 `tasks`、`task_tags`、`reminders`、`changes`，会刷新 `tasks.tasks`/`tasks.groups`/`tasks.counts` 并进入同步 outbox；删除为软删除，清空回收站为硬删除。
- 关联 FLOW_ID：TASK_CREATE_001、TASK_UPDATE_001、TASK_COMPLETE_001、TASK_DELETE_001、TASK_RESTORE_001、TASK_EMPTY_TRASH_001、TASK_BULK_001、TASK_DUPLICATE_001、TASK_REORDER_001、TASK_MOVE_001、TASK_REPEAT_001。

## 任务详情与关联数据
- 功能域：任务详情面板、子任务、标签、提醒、附件、备注与 Markdown 预览。
- 功能范围说明：详情面板内修改标题/日期/优先级/清单/重复/象限/标签，维护子任务，挂接附件与提醒，编辑备注。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/tasks.md`
- 主要入口页面：任意列表/看板/日历/四象限/搜索点击任务后，右侧详情面板。
- 高影响提示：详情内每个字段变化都会触发 `tasks.update`/`tasks.patch` 并写 `tasks`；附件复制到 `<数据目录>/attachments/<taskId>/`，删除附件同时删本地文件。
- 关联 FLOW_ID：TASK_UPDATE_001、TASK_REPEAT_001、TASK_SUBTASK_001、TASK_ATTACHMENT_001、TAG_ASSIGN_001、REMINDER_CREATE_001、REMINDER_DELETE_001。

## 全局搜索
- 功能域：任务标题/备注关键词搜索与全部/未完成/已完成过滤。
- 功能范围说明：顶栏搜索框、`/search` 页面、内部快捷键 `Ctrl+K`/`Ctrl+F` 进入搜索；搜索读 `tasks`，不写库。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/tasks.md`
- 主要入口页面：`/search`；顶栏搜索框；任意页面内部快捷键。
- 高影响提示：只读；结果复用 `tasks.tasks`，会改变当前列表查询上下文 `tasks.lastQuery`，不产生 `changes`。
- 关联 FLOW_ID：TASK_SEARCH_001。

## 清单、文件夹与标签
- 功能域：清单/文件夹新建与编辑、归档、删除、侧栏拖拽排序、视图偏好、标签创建与挂接。
- 功能范围说明：侧栏“清单”区的增删改、文件夹分组、双击编辑、拖拽排序；详情面板标签选择器创建标签并挂到任务。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/lists.md`
- 主要入口页面：左侧边栏“清单”区；清单编辑弹层；任务详情“标签”行。
- 高影响提示：写 `lists`/`tasks`/`task_tags`/`changes`；删除清单会把未删除任务移动到 `inbox`，删除文件夹会把子清单提升到根级；收集箱不可删除。
- 关联 FLOW_ID：LIST_CREATE_001、LIST_UPDATE_001、LIST_DELETE_001、LIST_REORDER_001、LIST_VIEWMODE_001、TAG_CREATE_001、TAG_ASSIGN_001。

## 看板视图
- 功能域：看板列加载、列内快速新建、跨列拖拽改变分组。
- 功能范围说明：按清单/优先级/截止日期/标签分组生成列；拖拽写回 `list_id`、`priority`、`due_date` 或 `task_tags`；列内“+”快速建任务；顶部搜索可按看板/任务/正文多选筛选，按 看板列标题→任务标题→任务正文 排序，输入法组合结束且停止输入 600ms 后定位（Enter 立即），正文命中只高亮任务卡不自动打开详情，点击外部清空搜索与勾选。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/board.md`
- 主要入口页面：`/today`、`/inbox`、`/all`、`/list/:id` 切换到看板模式。
- 高影响提示：写 `tasks`/`task_tags`/`changes`；拖拽只在手动排序或对应分组维度下生效，会刷新 `tasks.groups` 与 `tasks.counts`。
- 关联 FLOW_ID：BOARD_LOAD_001、BOARD_DRAG_001、BOARD_QUICK_ADD_001、BOARD_SECTION_001、BOARD_MENU_001、BOARD_PAN_001、BOARD_EDGE_SCROLL_001。

## 设置中心
- 功能域：13 个设置分类的读取、修改、恢复默认、搜索跳转与语言切换。
- 功能范围说明：常规、启动、窗口、快捷键、外观、任务、日期时间、通知、专注、同步、数据、更新、关于；设置 schema 由 Go 端 `app/settings/schema.go` 提供，前端不重复维护默认值。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/settings.md`
- 主要入口页面：`/settings/:section`（默认 `/settings/general`）。
- 高影响提示：写 `settings` 表并可能写 `changes`（synced 作用域）；`SettingsService.SetMany` 成功后调用平台层 `Desktop.Apply(keys)`，快捷键注册失败会回滚本次设置。
- 关联 FLOW_ID：SETTINGS_SAVE_001、SETTINGS_RESET_001、SETTINGS_SEARCH_001、SETTINGS_LANGUAGE_001。

## 窗口、托盘与全局快捷键
- 功能域：关闭/隐藏/显示窗口、启动方式与打开主窗口样式、托盘菜单、全局快捷键录制与动作、开机自启、静默启动、单实例。
- 功能范围说明：无边框窗口由前端顶栏自绘最小化/最大化/关闭与拖拽区；关闭按钮按 `window.closeAction` 隐藏/退出/询问；托盘菜单可打开、隐藏、快速添加、跳转、同步、检查更新、退出；全局快捷键可切换窗口、打开快速添加、跳转收件箱/今天/搜索/设置；`general.startupSilent=true` 时任何冷启动只进托盘，从托盘/快捷键呼出时按 `launch.mode` 应用窗口样式（普通/最大化/恢复上次关闭样式），托盘点击与快捷键共用 `ToggleWindow → ShowWindow`；若 `window.resetBoardOnShow`（默认 true），隐藏主窗口前先发 `app:before-hide`，前端通过 `ui.boardResetNonce` 把看板回最左、各列回顶部并清空搜索/筛选/高亮，等两帧绘制完成后回 `app:hide-ready`，后端 `ConfirmHide()` 才真正 Hide（200ms 兜底）；重显首帧即复位后画面、无旧帧闪动；关闭则直接隐藏并保留状态；静默/仅托盘启动且窗口隐藏时重复启动不再唤出主窗口（`HandleSecondInstance`）；开机自启写系统启动项（带 `--silent`）并清理旧/重复启动项（旧 Wails `todo-flow` 等）。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/window-shortcuts.md`
- 主要入口页面：前端顶栏窗口按钮、托盘图标、`/settings/window`、`/settings/shortcuts`、`/settings/general`。
- 高影响提示：改变窗口可见性、打开样式、托盘 tooltip、`window-state.json`、系统启动项和全局快捷键注册；不写任务数据，但快捷键冲突会导致设置回滚或恢复默认组合键。
- 关联 FLOW_ID：WINDOW_CONTROL_001、WINDOW_CLOSE_001、WINDOW_HIDE_001、WINDOW_TOGGLE_001、SHORTCUT_REGISTER_001、SHORTCUT_ACTION_001、AUTOSTART_001、TRAY_MENU_001。

## 提醒与通知
- 功能域：任务提醒创建/删除、到期触发、稍后提醒、逾期提醒、每日摘要、习惯提醒、测试通知。
- 功能范围说明：详情面板添加相对/绝对提醒；后台调度器每 30 秒扫描 `reminders`，发系统通知并写 `sent`；按设置生成逾期/摘要/习惯提醒；逾期提醒与每日摘要的系统通知列出最多 3 条具体任务标题（超出「另有 N 条」），到期任务提醒/习惯提醒显示任务标题/习惯名，`hideContent` 可隐藏具体内容。
- 对应 FLOW_TREE 文件：`/docs/flow-tree/reminders.md`
- 主要入口页面：任务详情“提醒”区；`/settings/notifications`；应用内 toast 的“稍后提醒”动作。
- 高影响提示：写 `reminders.sent`、`reminders.remind_at`、`sync_state` 去重键；触发依赖 `notifications.*` 设置与免打扰时段，不改变任务状态。
- 关联 FLOW_ID：REMINDER_CREATE_001、REMINDER_DELETE_001、REMINDER_FIRE_001、REMINDER_SNOOZE_001、REMINDER_OVERDUE_001、REMINDER_DIGEST_001、REMINDER_HABIT_001、NOTIFY_TEST_001。
- Web 客户端链路 —— 浏览器登录/注册、IndexedDB 本地优先任务、离线 outbox、增量 push/pull、Web 设置与桌面专属项隐藏。详见 `/docs/flow-tree/web.md`（影响浏览器端认证、数据一致性、离线与同步）
