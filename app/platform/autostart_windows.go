//go:build windows

package platform

import (
	"fmt"

	"golang.org/x/sys/windows/registry"
)

// runKeyPath 开机自启的注册表位置（当前用户，无需管理员）。
const runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`

// runValueName 启动项名称，与产品名保持一致。
const runValueName = "Todo Flow"

// applyAutostartWindows 按开关写/删注册表启动项，静默启动时附带 --silent。
func applyAutostartWindows(want, silent bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("打开注册表启动项失败: %w", err)
	}
	defer key.Close()

	if !want {
		if err := key.DeleteValue(runValueName); err != nil && err != registry.ErrNotExist {
			return fmt.Errorf("移除开机自启失败: %w", err)
		}
		return nil
	}

	exe := execPath()
	if exe == "" {
		return fmt.Errorf("无法确定程序路径")
	}
	command := `"` + exe + `"`
	if silent {
		command += " " + silentArg
	}
	if err := key.SetStringValue(runValueName, command); err != nil {
		return fmt.Errorf("写入开机自启失败: %w", err)
	}
	return nil
}
