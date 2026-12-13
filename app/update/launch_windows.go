//go:build windows

// Package update 提供更新包的下载、校验与安装启动能力。
package update

import (
	"fmt"
	"os/exec"
	"syscall"
)

// detachedProcess 让子进程完全脱离当前进程，父进程退出后它照常运行。
const detachedProcess = 0x00000008

// LaunchInstaller 启动安装包，并让它脱离本进程。
//
// 覆盖安装时安装程序要替换 todoflow.exe，而本进程正占用它；因此调用方
// （UpdateService.Install）在启动后立刻退出，安装程序内部也会先 taskkill
// 掉残留实例再复制文件，两边一起保证不会卡在"文件被占用"。
func LaunchInstaller(path string) error {
	if path == "" {
		return fmt.Errorf("安装包路径为空")
	}
	cmd := exec.Command(path)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: detachedProcess}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法启动安装程序: %w", err)
	}
	// 不让 Go 在父进程退出时等待/回收这个子进程
	_ = cmd.Process.Release()
	return nil
}
