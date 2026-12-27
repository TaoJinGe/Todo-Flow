package platform

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// 静默启动（hidden）时不能把最大化/最小化状态交给 Wails 的 StartState：
// Wails 会对 StartState 调 ShowWindow(SW_MAXIMIZE/SW_MINIMIZE)，把本来隐藏的窗口显示出来。
func TestResolveWindowStartHiddenNeverUsesWindowState(t *testing.T) {
	st := windowState{X: 10, Y: 20, Width: 1549, Height: 715, Maximised: true, Valid: true}

	// 即使 launch.mode=maximized，隐藏启动也必须保持普通初始状态。
	w, h, startState := resolveWindowStart(true, true, st, true, "maximized")
	if startState != application.WindowStateNormal {
		t.Fatalf("hidden start state = %v, want normal", startState)
	}
	if w != 1549 || h != 715 {
		t.Fatalf("size = %dx%d, want saved 1549x715", w, h)
	}
}

func TestResolveWindowStartNormalIgnoresSavedMaximised(t *testing.T) {
	st := windowState{X: 10, Y: 20, Width: 1549, Height: 715, Maximised: true, Valid: true}

	_, _, startState := resolveWindowStart(false, true, st, true, "normal")
	if startState != application.WindowStateNormal {
		t.Fatalf("normal launch start state = %v, want normal", startState)
	}
}

func TestResolveWindowStartLastRestoresSavedMaximised(t *testing.T) {
	st := windowState{X: 10, Y: 20, Width: 1549, Height: 715, Maximised: true, Valid: true}

	_, _, startState := resolveWindowStart(false, true, st, true, "last")
	if startState != application.WindowStateMaximised {
		t.Fatalf("last launch start state = %v, want maximised", startState)
	}

	normal := windowState{X: 10, Y: 20, Width: 1280, Height: 820, Maximised: false, Valid: true}
	_, _, startState = resolveWindowStart(false, true, normal, true, "last")
	if startState != application.WindowStateNormal {
		t.Fatalf("last launch with normal state = %v, want normal", startState)
	}
}

func TestResolveWindowStartLaunchModes(t *testing.T) {
	empty := windowState{}

	cases := []struct {
		mode  string
		state application.WindowState
	}{
		{"maximized", application.WindowStateMaximised},
		{"minimized", application.WindowStateMinimised},
		{"normal", application.WindowStateNormal},
	}
	for _, tc := range cases {
		_, _, startState := resolveWindowStart(false, false, empty, true, tc.mode)
		if startState != tc.state {
			t.Fatalf("mode %s: state=%v, want %v", tc.mode, startState, tc.state)
		}
	}
}

func TestResolveWindowStartIgnoresSizeWhenNotRemembered(t *testing.T) {
	st := windowState{Width: 1549, Height: 715, Valid: true}

	w, h, _ := resolveWindowStart(false, true, st, false, "normal")
	if w != 1280 || h != 820 {
		t.Fatalf("size = %dx%d, want defaults 1280x820", w, h)
	}
}

func TestHiddenStart(t *testing.T) {
	cases := []struct {
		name          string
		silentArg     bool
		startupSilent bool
		launchMode    string
		want          bool
	}{
		{"silent arg from Run key", true, false, "normal", true},
		{"startupSilent applies to any cold start", false, true, "normal", true},
		{"legacy launch.mode=tray", false, false, "tray", true},
		{"normal launch", false, false, "normal", false},
		{"maximized launch is visible", false, false, "maximized", false},
	}
	for _, tc := range cases {
		if got := hiddenStart(tc.silentArg, tc.startupSilent, tc.launchMode); got != tc.want {
			t.Fatalf("%s: hiddenStart = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestOpenStyleMaximised(t *testing.T) {
	maxState := windowState{Maximised: true, Valid: true}
	normalState := windowState{Maximised: false, Valid: true}
	empty := windowState{}

	cases := []struct {
		name        string
		mode        string
		restoreLast bool
		st          windowState
		want        bool
	}{
		{"normal window ignores last maximised", "normal", true, maxState, false},
		{"maximized always maximises", "maximized", true, normalState, true},
		{"maximized without saved state", "maximized", false, empty, true},
		{"last restores maximised", "last", true, maxState, true},
		{"last restores normal", "last", true, normalState, false},
		{"last respects restoreLastState off", "last", false, maxState, false},
		{"tray fallback restores last", "tray", true, maxState, true},
		{"minimized fallback restores last", "minimized", true, maxState, true},
	}
	for _, tc := range cases {
		if got := openStyleMaximised(tc.mode, tc.restoreLast, tc.st); got != tc.want {
			t.Fatalf("%s: openStyleMaximised = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSecondInstanceShowsWindow(t *testing.T) {
	cases := []struct {
		name    string
		visible bool
		mode    string
		want    bool
	}{
		{"silent/tray startup with hidden window stays in tray", false, "tray", false},
		{"manual launch with hidden window shows", false, "normal", true},
		{"visible window is still brought forward", true, "tray", true},
		{"maximized mode with hidden window shows", false, "maximized", true},
	}
	for _, tc := range cases {
		if got := secondInstanceShowsWindow(tc.visible, tc.mode); got != tc.want {
			t.Fatalf("%s: secondInstanceShowsWindow(%v, %q) = %v, want %v", tc.name, tc.visible, tc.mode, got, tc.want)
		}
	}
}
