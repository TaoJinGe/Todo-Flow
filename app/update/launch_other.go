//go:build !windows

// Package update 提供更新包的下载、校验与安装启动能力。
package update

import (
	"fmt"
	"os/exec"
)

// LaunchInstaller 在非 Windows 平台直接启动安装包（dmg/appimage/deb 等）。
func LaunchInstaller(path string) error {
	if path == "" {
		return fmt.Errorf("安装包路径为空")
	}
	if err := exec.Command(path).Start(); err != nil {
		return fmt.Errorf("无法启动安装程序: %w", err)
	}
	return nil
}
