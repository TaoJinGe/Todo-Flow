//go:build !windows

package platform

import "fmt"

// applyAutostartWindows 仅 Windows 使用；其它平台沿用 Wails 的自启实现。
func applyAutostartWindows(want, silent bool) error {
	return fmt.Errorf("当前平台不支持自定义开机启动项")
}
