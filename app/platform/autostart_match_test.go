package platform

import "testing"

func TestCommandExecutable(t *testing.T) {
	cases := []struct {
		command string
		want    string
	}{
		{`"C:\Program Files\Todo Flow\todoflow.exe" --silent`, `C:\Program Files\Todo Flow\todoflow.exe`},
		{`C:\Apps\todoflow.exe --silent`, `C:\Apps\todoflow.exe`},
		{`  "D:\Todo\todoflow.exe"   `, `D:\Todo\todoflow.exe`},
		{``, ``},
	}
	for _, tc := range cases {
		if got := commandExecutable(tc.command); got != tc.want {
			t.Fatalf("commandExecutable(%q) = %q, want %q", tc.command, got, tc.want)
		}
	}
}

func TestIsStaleRunValue(t *testing.T) {
	current := `C:\Apps\todoflow.exe`
	cases := []struct {
		name    string
		command string
		want    bool
	}{
		{"todo-flow", `"C:\Program Files\Todo Flow\todoflow.exe"`, true},
		{"Other Name", `"C:\Apps\todoflow.exe"`, true},
		{"Other Name", `"C:\Apps\todoflow.exe" --silent`, true},
		{"Todo Flow", `"C:\Apps\todoflow.exe" --silent`, false},
		{"todo-flow", `"C:\Program Files\Other\other.exe"`, false},
		{"Unrelated", `"C:\Apps\notepad.exe"`, false},
		{"Empty", ``, false},
	}
	for _, tc := range cases {
		if got := isStaleRunValue(tc.name, tc.command, current); got != tc.want {
			t.Fatalf("isStaleRunValue(%q, %q) = %v, want %v", tc.name, tc.command, got, tc.want)
		}
	}
}
