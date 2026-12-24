package platform

import "github.com/wailsapp/wails/v3/pkg/application"

// resolveWindowStart 计算主窗口的初始尺寸、启动状态以及是否需要延迟最大化。
//
// hidden 为 true（--silent 或 launch.mode=tray）时绝不能返回最大化/最小化的 StartState：
// Wails 创建窗口时会对 StartState 调用 ShowWindow(SW_MAXIMIZE/SW_MINIMIZE)，
// 这会把本应 Hidden 的窗口直接显示出来并占住任务栏。上次最大化的状态改为在首次显示时恢复。
func resolveWindowStart(hidden, restoreLast bool, st windowState, rememberSize bool, launchMode string) (
	width int,
	height int,
	startState application.WindowState,
	pendingMaximise bool,
) {
	width, height = 1280, 820
	if restoreLast && st.Valid && rememberSize && st.Width >= 960 && st.Height >= 620 {
		width, height = st.Width, st.Height
	}
	if hidden {
		if restoreLast && st.Valid && st.Maximised {
			pendingMaximise = true
		}
		return width, height, application.WindowStateNormal, pendingMaximise
	}
	if restoreLast && st.Valid && st.Maximised {
		startState = application.WindowStateMaximised
	}
	if launchMode == "maximized" {
		startState = application.WindowStateMaximised
	}
	if launchMode == "minimized" {
		startState = application.WindowStateMinimised
	}
	return width, height, startState, false
}
