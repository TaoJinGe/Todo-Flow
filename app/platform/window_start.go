package platform

import "github.com/wailsapp/wails/v3/pkg/application"

// hiddenStart 判断本次冷启动是否只驻留托盘：
// 开机自启写入的 --silent、设置里的 general.startupSilent，以及旧的 launch.mode=tray 都算静默启动。
func hiddenStart(silentArg, startupSilent bool, launchMode string) bool {
	return silentArg || startupSilent || launchMode == "tray"
}

// resolveWindowStart 计算主窗口创建时的初始尺寸与启动状态。
//
// hidden 为 true 时绝不能返回最大化/最小化的 StartState：Wails 创建窗口时会对 StartState
// 调用 ShowWindow(SW_MAXIMIZE/SW_MINIMIZE)，这会把本应 Hidden 的窗口直接显示出来并占住任务栏。
// 窗口打开样式改为在 ShowWindow 首次显示时由 openStyleMaximised 决定。
func resolveWindowStart(hidden, restoreLast bool, st windowState, rememberSize bool, launchMode string) (
	width int,
	height int,
	startState application.WindowState,
) {
	width, height = 1280, 820
	if restoreLast && st.Valid && rememberSize && st.Width >= 960 && st.Height >= 620 {
		width, height = st.Width, st.Height
	}
	if hidden {
		return width, height, application.WindowStateNormal
	}
	// launch.mode 同时决定冷启动与从托盘/快捷键打开时的窗口样式：
	// normal 强制普通窗口（即使上次是最大化），maximized 强制最大化，last 才恢复上次的最大化状态。
	switch launchMode {
	case "maximized":
		startState = application.WindowStateMaximised
	case "minimized":
		startState = application.WindowStateMinimised
	case "last":
		if restoreLast && st.Valid && st.Maximised {
			startState = application.WindowStateMaximised
		}
	}
	return width, height, startState
}

// openStyleMaximised 决定从隐藏状态打开主窗口（快捷键 / 托盘 / 单实例唤出）时是否最大化。
//
// launch.mode 的语义是"打开主窗口时的窗口状态"：
//   - normal：普通窗口（即使上次关闭时是最大化也恢复为普通窗口）
//   - maximized：最大化窗口
//   - last：恢复上次关闭时的样式（由 window.restoreLastState 与 window-state.json 决定）
//   - minimized / tray：属于启动形态，打开时按 last 处理
func openStyleMaximised(launchMode string, restoreLast bool, st windowState) bool {
	switch launchMode {
	case "normal":
		return false
	case "maximized":
		return true
	default:
		return restoreLast && st.Valid && st.Maximised
	}
}

// secondInstanceShowsWindow 决定重复启动是否唤出主窗口：静默/仅托盘启动且窗口当前隐藏时
// 保持托盘（例如开机残留多个启动项同时拉起，或用户再次双击图标）；其余情况正常唤出。
func secondInstanceShowsWindow(windowVisible bool, launchMode string) bool {
	return windowVisible || launchMode != "tray"
}
