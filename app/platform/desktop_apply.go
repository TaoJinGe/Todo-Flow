package platform

import "runtime"

// Apply 让设置变更立即生效。返回错误时由设置服务负责回滚。
func (d *Desktop) Apply(keys []string) error {
	for _, key := range keys {
		switch {
		case key == "window.alwaysOnTop":
			d.applyAlwaysOnTop()
		case key == "appearance.zoom" && d.Window != nil:
			d.Window.SetZoom(float64(d.settings.Int("appearance.zoom")))
		case len(key) > 10 && key[:10] == "shortcuts.":
			if err := d.registerShortcuts(); err != nil {
				return err
			}
		case key == "general.language":
			d.CreateTray()
		case key == "general.startAtLogin", key == "general.startupSilent":
			d.applyAutostart()
		}
	}
	return nil
}

// ApplyAll 在启动时应用全部设置。
func (d *Desktop) ApplyAll() {
	d.applyAlwaysOnTop()
	d.applyStartupState()
}

// Platform 返回运行时平台标识。
func (d *Desktop) Platform() string {
	return runtime.GOOS
}
