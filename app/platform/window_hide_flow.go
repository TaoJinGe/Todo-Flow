package platform

import (
	"sync"
	"time"

	"github.com/TaoJinGe/todo-flow/app/core"
)

// hideResetFallback 是前端未回传 hide-ready（例如最小化、页面失焦/异常）时的兜底，
// 避免窗口一直不隐藏。正常路径由前端复位并完成两帧绘制后立即确认，通常几十毫秒内。
const hideResetFallback = 200 * time.Millisecond

type hideFlow struct {
	mu       sync.Mutex
	pending  bool
	save     bool
	fallback *time.Timer
}

// hideWindow 是隐藏主窗口的统一入口；saveState=false 用于最小化到托盘（沿用旧行为）。
func (d *Desktop) hideWindow(saveState bool) {
	if d.Window == nil {
		return
	}
	if d.beginHideWithReset(saveState) {
		return
	}
	d.hideNow(saveState)
}

// beginHideWithReset 开启 window.resetBoardOnShow 时，先请求前端复位看板；
// 等前端 app:hide-ready 确认（或兜底超时）后再真正 Hide。
func (d *Desktop) beginHideWithReset(saveState bool) bool {
	if !d.settings.Bool("window.resetBoardOnShow") {
		return false
	}
	d.hideFlow.mu.Lock()
	if d.hideFlow.pending {
		d.hideFlow.mu.Unlock()
		return true
	}
	d.hideFlow.pending = true
	d.hideFlow.save = saveState
	if d.hideFlow.fallback != nil {
		d.hideFlow.fallback.Stop()
	}
	d.hideFlow.fallback = time.AfterFunc(hideResetFallback, d.hideFallback)
	d.hideFlow.mu.Unlock()
	d.hub.Emit(core.EventBeforeHide, nil)
	return true
}

func (d *Desktop) hideFallback() {
	d.finishHide()
}

// ConfirmHide 由前端 app:hide-ready 事件触发：复位已应用到画面后再隐藏窗口。
func (d *Desktop) ConfirmHide() {
	d.finishHide()
}

func (d *Desktop) finishHide() {
	d.hideFlow.mu.Lock()
	if !d.hideFlow.pending {
		d.hideFlow.mu.Unlock()
		return
	}
	d.hideFlow.pending = false
	save := d.hideFlow.save
	if d.hideFlow.fallback != nil {
		d.hideFlow.fallback.Stop()
		d.hideFlow.fallback = nil
	}
	d.hideFlow.mu.Unlock()
	d.hideNow(save)
}

func (d *Desktop) hideNow(saveState bool) {
	if d.Window == nil {
		return
	}
	if saveState {
		// 关闭到托盘/隐藏前记下当前窗口状态，下次打开"恢复上次状态"才拿得到最后关闭时的样式。
		d.SaveWindowState()
	}
	d.Window.Hide()
	d.hub.Emit(core.EventVisibility, false)
}
