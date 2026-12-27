package platform

import (
	"time"

	"github.com/TaoJinGe/todo-flow/app/core"
)

func (d *Desktop) scheduleStateSave() {
	if !d.settings.Bool("window.rememberSize") && !d.settings.Bool("window.rememberPosition") {
		return
	}
	if d.saveTimer != nil {
		d.saveTimer.Stop()
	}
	d.saveTimer = time.AfterFunc(600*time.Millisecond, d.SaveWindowState)
}

// SaveWindowState 立即保存窗口几何状态。
func (d *Desktop) SaveWindowState() {
	if d.Window == nil {
		return
	}
	// 静默启动后窗口从未显示过：隐藏窗口的临时几何不是用户选择的状态，
	// 不要拿它覆盖 window-state.json（否则会丢掉上次最大化/位置）。
	if !d.windowShown.Load() {
		return
	}
	x, y := d.Window.Position()
	w, h := d.Window.Size()
	d.state.save(windowState{X: x, Y: y, Width: w, Height: h, Maximised: d.Window.IsMaximised(), Valid: true})
}

// ShowWindow 显示并激活窗口，保留原有前端状态。
func (d *Desktop) ShowWindow() {
	if d.Window == nil {
		return
	}
	wasHidden := !d.Window.IsVisible()
	if d.Window.IsMinimised() {
		d.Window.UnMinimise()
	}
	if d.settings.Bool("window.showOnCurrentMonitor") {
		d.moveToCurrentMonitor()
	}
	d.Window.Show()
	d.windowShown.Store(true)
	if wasHidden {
		// 快捷键、托盘点击与单实例唤出都走这里：从隐藏状态打开主窗口时按 launch.mode 套用打开样式。
		d.applyOpenStyle()
	}
	// 首次显示后再补一次窗口图标：此时窗口已可被 EnumWindows 找到，任务栏才能拿到。
	d.applyWindowIcon()
	if d.settings.Bool("window.activateOnShow") {
		d.Window.Focus()
	}
	d.hub.Emit(core.EventVisibility, true)
}

// applyOpenStyle 把 launch.mode 的窗口状态应用到刚从隐藏状态打开的主窗口。
func (d *Desktop) applyOpenStyle() {
	if d.Window == nil {
		return
	}
	st := d.state.load()
	maximise := openStyleMaximised(d.configuredLaunchMode(), d.settings.Bool("window.restoreLastState"), st)
	if maximise {
		if !d.Window.IsMaximised() {
			d.Window.Maximise()
		}
		return
	}
	if d.Window.IsMaximised() {
		d.Window.UnMaximise()
	}
}

// HideWindow 隐藏窗口到托盘，不退出进程。
func (d *Desktop) HideWindow() {
	if d.Window == nil {
		return
	}
	// 关闭到托盘/隐藏前记下当前窗口状态，下次打开时"恢复上次状态"才拿得到最后关闭时的样式。
	d.SaveWindowState()
	d.Window.Hide()
	d.hub.Emit(core.EventVisibility, false)
}

// ToggleWindow 按“前台则隐藏、后台则置前”的规则切换。
func (d *Desktop) ToggleWindow() {
	if d.Window == nil {
		return
	}
	if d.Window.IsVisible() && d.Window.IsFocused() {
		d.HideWindow()
		return
	}
	d.ShowWindow()
}

// HandleSecondInstance 处理重复启动通知。
// 主实例本次是静默/仅托盘启动且窗口当前隐藏时（例如开机时残留了重复启动项，
// 或用户再次双击图标），保持托盘状态，不弹出主窗口；快捷键与托盘点击仍走
// ShowWindow/ToggleWindow 正常呼出。非静默启动的重复启动照旧唤出主窗口。
func (d *Desktop) HandleSecondInstance() {
	if d.Window != nil && !secondInstanceShowsWindow(d.Window.IsVisible(), d.LaunchMode()) {
		return
	}
	d.ShowWindow()
}

// IsWindowVisible 判断主窗口是否可见。
func (d *Desktop) IsWindowVisible() bool {
	return d.Window != nil && d.Window.IsVisible()
}
