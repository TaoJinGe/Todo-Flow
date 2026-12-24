package platform

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// 静默启动（hidden）时不能把上次的最大化状态交给 Wails 的 StartState：
// Wails 会对 StartState 调 ShowWindow(SW_MAXIMIZE)，把本来隐藏的窗口显示出来。
func TestResolveWindowStartHiddenNeverMaximises(t *testing.T) {
	st := windowState{X: 10, Y: 20, Width: 1549, Height: 715, Maximised: true, Valid: true}

	w, h, startState, pending := resolveWindowStart(true, true, st, true, "tray")
	if startState != application.WindowStateNormal {
		t.Fatalf("hidden start state = %v, want normal", startState)
	}
	if !pending {
		t.Fatal("hidden launch should defer the saved maximised state")
	}
	if w != 1549 || h != 715 {
		t.Fatalf("size = %dx%d, want saved 1549x715", w, h)
	}
}

func TestResolveWindowStartVisibleRestoresMaximised(t *testing.T) {
	st := windowState{X: 10, Y: 20, Width: 1549, Height: 715, Maximised: true, Valid: true}

	_, _, startState, pending := resolveWindowStart(false, true, st, true, "normal")
	if startState != application.WindowStateMaximised {
		t.Fatalf("visible start state = %v, want maximised", startState)
	}
	if pending {
		t.Fatal("visible launch must not defer maximisation")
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
		_, _, startState, pending := resolveWindowStart(false, false, empty, true, tc.mode)
		if startState != tc.state || pending {
			t.Fatalf("mode %s: state=%v pending=%v, want %v/false", tc.mode, startState, pending, tc.state)
		}
	}
}

func TestResolveWindowStartIgnoresSizeWhenNotRemembered(t *testing.T) {
	st := windowState{Width: 1549, Height: 715, Valid: true}

	w, h, _, _ := resolveWindowStart(false, true, st, false, "normal")
	if w != 1280 || h != 820 {
		t.Fatalf("size = %dx%d, want defaults 1280x820", w, h)
	}
}
