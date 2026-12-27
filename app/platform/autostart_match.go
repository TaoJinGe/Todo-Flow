package platform

import "strings"

// legacyRunValueName 是旧版使用 Wails 自带 Autostart 时注册的 Run 值名
// （由应用名 Todo Flow 生成的 slug）。升级后若残留，会在开机时与新启动项
// 同时拉起两个实例，第二个实例唤醒隐藏窗口。
const legacyRunValueName = "todo-flow"

// commandExecutable 取 Windows 命令行第一个 token（支持首 token 带引号）。
func commandExecutable(command string) string {
	s := strings.TrimSpace(command)
	if s == "" {
		return ""
	}
	if s[0] == '"' {
		if end := strings.IndexByte(s[1:], '"'); end >= 0 {
			return s[1 : 1+end]
		}
		return s[1:]
	}
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i]
	}
	return s
}

// windowsBase 返回 Windows 路径的最后一段（不依赖宿主 OS 的分隔符规则）。
func windowsBase(path string) string {
	path = strings.ReplaceAll(strings.TrimSpace(path), "/", `\`)
	path = strings.TrimRight(path, `\`)
	if i := strings.LastIndexByte(path, '\\'); i >= 0 {
		return path[i+1:]
	}
	return path
}

// sameWindowsExe 比较两个 Windows 可执行文件路径（大小写不敏感，忽略末尾分隔符）。
func sameWindowsExe(a, b string) bool {
	norm := func(s string) string {
		s = strings.ReplaceAll(strings.TrimSpace(s), "/", `\`)
		return strings.ToLower(strings.TrimRight(s, `\`))
	}
	return norm(a) != "" && norm(a) == norm(b)
}

// isStaleRunValue 判断 Run 值是否为指向本程序的旧/重复启动项（当前 runValueName 不算）。
func isStaleRunValue(name, command, currentExe string) bool {
	if name == runValueName {
		return false
	}
	exe := commandExecutable(command)
	if exe == "" {
		return false
	}
	if sameWindowsExe(exe, currentExe) {
		return true
	}
	// 旧版 Wails Autostart 写入的值名为 todo-flow，可能指向旧安装路径下的 todoflow.exe。
	return strings.EqualFold(name, legacyRunValueName) &&
		strings.EqualFold(windowsBase(exe), "todoflow.exe")
}
