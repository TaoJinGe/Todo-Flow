//go:build windows

// Package update 提供更新包的下载、校验与安装启动能力。
package update

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	shell32            = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW  = shell32.NewProc("ShellExecuteW")
	swShowNormal       = 1
	errorSuccessCutoff = 32 // ShellExecute 返回值 <= 32 表示失败
)

// LaunchInstaller 用 ShellExecute 以管理员权限启动安装包。
//
// 安装包是 NSIS 生成的、清单要求提升权限（要写入 Program Files），
// 普通 CreateProcess 会直接失败（ERROR_ELEVATION_REQUIRED 740），
// 所以这里走 "runas"——系统会弹 UAC，用户确认后安装界面才会出现。
func LaunchInstaller(path string) error {
	if path == "" {
		return fmt.Errorf("安装包路径为空")
	}
	verb, err := syscall.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	file, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	ret, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		0,
		0,
		uintptr(swShowNormal),
	)
	if ret <= uintptr(errorSuccessCutoff) {
		return fmt.Errorf("无法启动安装程序: %v (code %d)", callErr, ret)
	}
	return nil
}
