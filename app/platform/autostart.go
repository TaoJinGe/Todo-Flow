package platform

import (
	"os"
	"runtime"
	"time"
)

// settingsKeyStartupSilent 开机自启时是否静默启动（只留托盘，不弹主窗口）。
const settingsKeyStartupSilent = "general.startupSilent"

// silentArg 是写入开机启动项的命令行参数，主程序据此判断本次启动要隐藏窗口。
const silentArg = "--silent"

// runValueName 开机自启的 Windows Run 值名（与产品名保持一致，跨平台共享以便识别旧/重复项）。
const runValueName = "Todo Flow"

// SilentLaunch 报告本次启动是否来自"静默启动"（开机自启且勾选了静默）。
func SilentLaunch(args []string) bool {
	for _, arg := range args {
		if arg == silentArg {
			return true
		}
	}
	return false
}

// applyAutostart 让系统启动项与设置保持一致。
func (d *Desktop) applyAutostart() {
	want := d.settings.Bool("general.startAtLogin")
	silent := d.settings.Bool(settingsKeyStartupSilent)
	if runtime.GOOS == "windows" {
		// Windows 上自己写注册表，才能带上 --silent 参数
		if err := applyAutostartWindows(want, silent); err != nil && want {
			d.hub.Emit("app:notify", "开机自启设置失败: "+err.Error())
		}
		return
	}
	enabled, err := d.App.Autostart.IsEnabled()
	if err != nil {
		return
	}
	if want == enabled {
		return
	}
	if want {
		_ = d.App.Autostart.Enable()
		return
	}
	_ = d.App.Autostart.Disable()
}

// AutostartStatus 返回系统启动项的真实状态与注册位置。
func (d *Desktop) AutostartStatus() (bool, string) {
	status, err := d.App.Autostart.Status()
	if err != nil {
		return false, ""
	}
	return status.Enabled, status.Path
}

// SettingsBool 读取布尔设置（平台层内部使用）。
func (d *Desktop) SettingsBool(key string) bool {
	return d.settings.Bool(key)
}

// execPath 返回当前可执行文件路径（供启动项注册使用）。
func execPath() string {
	path, err := os.Executable()
	if err != nil {
		return ""
	}
	return path
}

// InDNDWindow 判断当前时间是否处于免打扰时段，支持跨午夜。
func InDNDWindow(now time.Time, start, end string) bool {
	if !validClock(start) || !validClock(end) {
		return false
	}
	current := now.Format("15:04")
	if start == end {
		return false
	}
	if start < end {
		return current >= start && current < end
	}
	return current >= start || current < end
}

func validClock(s string) bool {
	if len(s) != 5 || s[2] != ':' {
		return false
	}
	return s[0] >= '0' && s[0] <= '2' && s[3] >= '0' && s[3] <= '5'
}
