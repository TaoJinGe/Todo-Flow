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

	exe := execPath()
	// 清理旧版本（Wails Autostart 写入的 todo-flow 等）或重复指向本程序的启动项，
	// 避免开机时同一次登录拉起两个实例，第二个实例把静默启动的主窗口呼出。
	cleanupStaleRunValues(key, exe)

	if !want {
		if err := key.DeleteValue(runValueName); err != nil && err != registry.ErrNotExist {
			return fmt.Errorf("移除开机自启失败: %w", err)
		}
		return nil
	}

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

// cleanupStaleRunValues 删除 Run 下除 runValueName 外的旧/重复本程序启动项（尽力而为）。
func cleanupStaleRunValues(key registry.Key, currentExe string) {
	names, err := key.ReadValueNames(-1)
	if err != nil {
		return
	}
	for _, name := range names {
		if name == runValueName {
			continue
		}
		value, _, err := key.GetStringValue(name)
		if err != nil {
			continue
		}
		if isStaleRunValue(name, value, currentExe) {
			_ = key.DeleteValue(name)
		}
	}
}
