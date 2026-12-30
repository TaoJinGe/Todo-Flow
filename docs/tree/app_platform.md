# TREE_MAP · app/platform

> 覆盖 `app/platform/`：窗口、托盘、快捷键、自启、通知、凭据等原生能力。修改影响全平台桌面行为。

app/platform/desktop.go —— 桌面能力聚合：窗口创建/事件/关闭行为、托盘与快捷键应用；关闭拦截改用 RegisterHook（OnWindowEvent 里 Cancel 拦不住 Wails 的销毁监听器，会导致托盘唤不回窗口）；静默启动（--silent 或 general.startupSilent）与 launch.mode=tray 均以隐藏窗口创建，不套用最大化/最小化 StartState（Wails 的 SW_MAXIMIZE 会露出窗口）（影响窗口与系统集成）（关联 FLOW_ID：AUTOSTART_001）
app/platform/desktop_apply.go —— 设置变更即时生效（置顶、缩放、快捷键、托盘语言、自启）与启动时应用全部设置（影响设置生效链路）
app/platform/window_control.go —— 窗口显示/隐藏/切换、可见性判断与窗口状态保存；从隐藏状态打开（快捷键 / 托盘点击）时按 launch.mode 应用打开样式；HideWindow 在 window.resetBoardOnShow 开启时经 window_hide_flow.go 等前端复位并确认后再隐藏；`HandleSecondInstance` 在静默/仅托盘启动且窗口隐藏时忽略重复启动，不弹出主窗口（影响窗口呼出与状态恢复）（关联 FLOW_ID：WINDOW_TOGGLE_001、AUTOSTART_001）
app/platform/window_hide_flow.go —— HideWindow 预复位握手：hideFlow 状态、app:before-hide 事件、200ms fallback、app:hide-ready→ConfirmHide、hideNow（SaveWindowState/Hide/Emit false）；minimize-to-tray 走 hideWindow(false)（影响隐藏与重显无闪动）（关联 FLOW_ID：WINDOW_TOGGLE_001）
app/platform/window_start.go —— 计算主窗口初始尺寸/启动状态与打开样式：hiddenStart 判定（--silent、startupSilent、launch.mode=tray）、隐藏启动不返回最大化/最小化 StartState、openStyleMaximised 决定呼出时是否最大化（影响静默启动与呼出样式）（关联 FLOW_ID：AUTOSTART_001、WINDOW_TOGGLE_001）
app/platform/window_start_test.go —— 窗口启动/打开样式与重复启动判定单测，覆盖隐藏启动不最大化、startupSilent、launch.mode 优先级、普通窗口忽略上次最大化、last 恢复与 secondInstanceShowsWindow（影响静默启动回归）
app/platform/floating.go —— 专注悬浮窗打开/复用/关闭与打开状态上报（影响专注悬浮窗）（关联 FLOW_ID：WINDOW_CLOSE_001、WINDOW_TOGGLE_001、TRAY_MENU_001）
app/platform/autostart.go —— 开机自启注册（Windows Run 项带 --silent）、静默启动设置读取与免打扰时间窗判断（影响系统启动与提醒静默）（关联 FLOW_ID：AUTOSTART_001）
app/platform/autostart_windows.go —— Windows Run 注册表写入/删除 + 启动时清理旧/重复本程序启动项（todo-flow、指向当前 exe 的其他值）（影响开机双启动与静默启动）（关联 FLOW_ID：AUTOSTART_001）
app/platform/autostart_match.go —— 解析启动命令行 exe 与判定旧/重复 Run 值（纯函数）（影响自启清理正确性）（关联 FLOW_ID：AUTOSTART_001）
app/platform/autostart_match_test.go —— 启动命令行解析与旧/重复启动项判定单测（影响自启清理回归）
app/platform/dialog.go —— 系统文件/文件夹/保存对话框（影响导入导出与附件选择）（关联 FLOW_ID：BACKUP_RESTORE_001、IMPORT_JSON_001）
app/platform/hostname.go —— 读取当前设备名，用于同步设备识别（影响设备列表展示）
app/platform/i18n.go —— 托盘、通知等系统级文本的多语言资源（影响系统菜单与通知文案）（关联 FLOW_ID：SETTINGS_LANGUAGE_001）
app/platform/notify.go —— 系统通知、提示音与告警播放（影响提醒触达）（关联 FLOW_ID：NOTIFY_TEST_001）
app/platform/open.go —— 打开本地路径/URL 与默认数据目录解析（影响文件定位与外部打开）（关联 FLOW_ID：BACKUP_DIR_001、ABOUT_LINK_001）
app/platform/runtime.go —— 运行平台与架构查询（影响平台分支逻辑）
app/platform/screen.go —— 把窗口移动到当前显示器（影响多屏体验）
app/platform/screen_windows.go —— Windows 光标坐标实现，用于窗口定位（影响多屏窗口位置）
app/platform/screen_other.go —— 非 Windows 光标定位降级实现（影响多屏窗口位置）
app/platform/secret.go —— 凭据文件读写与加解密入口（影响 token/密码落盘安全）（关联 FLOW_ID：SYNC_LOGIN_001）
app/platform/secret_windows.go —— Windows DPAPI 加解密实现（影响凭据安全）
app/platform/secret_other.go —— 非 Windows 明文受限权限回退实现（影响凭据安全边界）
app/platform/shortcuts.go —— 全局快捷键定义、注册、校验与失败回滚；已移除「收集箱 / 今日」两个动作（影响快捷键可用性）（关联 FLOW_ID：SHORTCUT_REGISTER_001）
app/platform/state.go —— 窗口位置/尺寸状态持久化与多屏可见性校正（影响窗口恢复）
app/platform/status.go —— 运行时状态文件 runtime-status.json 写入（影响运维与自检）
app/platform/tray.go —— 系统托盘：图标/提示/菜单；语言切换时复用实例只重建菜单（销毁重建会留下无点击处理函数的幽灵图标）；菜单已移除「今天」入口（影响托盘行为）
app/platform/dnd_test.go —— 免打扰时段判断单元测试，覆盖跨午夜与非法输入（影响通知静默逻辑回归）
app/platform/open_windows.go —— Windows ShellExecuteW 打开实现（影响命令注入防护）
app/platform/open_other.go —— macOS/Linux 直接 exec 打开实现（影响命令注入防护）
app/platform/open_test.go —— 打开 URL 安全校验单测（影响安全回归）
app/platform/tray_icon.go —— 托盘同步异常红色角标生成（影响托盘状态提示）
app/platform/tray_icon_test.go —— 托盘角标 PNG 生成单测（影响托盘状态回归）
