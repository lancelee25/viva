//go:build !android

package linux

import (
	"testing"
)

// imeEnv returns a getenv stub with the given variables set.
func imeEnv(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestIMECursorScaleOnX11(t *testing.T) {
	// X11 panels live in the same X root coordinate space as the app, so the
	// device-pixel rectangle is already what they want, whatever the scale.
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		got := imeCursorScale(scale, imeEnv(map[string]string{"DISPLAY": ":0"}))
		if got != 1 {
			t.Errorf("scale=%g on X11: factor=%g, want 1", scale, got)
		}
	}
}

func TestIMECursorScaleOnWayland(t *testing.T) {
	cases := []struct {
		name  string
		vars  map[string]string
		scale float32
		want  float64
	}{
		{"no scaling", map[string]string{"XDG_SESSION_TYPE": "wayland"}, 1, 1},
		{"125 percent", map[string]string{"XDG_SESSION_TYPE": "wayland"}, 1.25, 1 / 1.25},
		{"150 percent", map[string]string{"XDG_SESSION_TYPE": "wayland"}, 1.5, 1 / 1.5},
		{"200 percent", map[string]string{"XDG_SESSION_TYPE": "wayland"}, 2, 0.5},
		{"wayland display only", map[string]string{"WAYLAND_DISPLAY": "wayland-0"}, 2, 0.5},
		{"mixed case session", map[string]string{"XDG_SESSION_TYPE": "Wayland"}, 2, 0.5},
		{"x11 session wins", map[string]string{"XDG_SESSION_TYPE": "x11", "WAYLAND_DISPLAY": ""}, 2, 1},
		// A nested X11 session can inherit WAYLAND_DISPLAY from its parent.
		// The explicit session type must win over that leftover value.
		{"x11 wins over inherited wayland display", map[string]string{"XDG_SESSION_TYPE": "x11", "WAYLAND_DISPLAY": "wayland-0"}, 2, 1},
		{"tty session wins over inherited wayland display", map[string]string{"XDG_SESSION_TYPE": "tty", "WAYLAND_DISPLAY": "wayland-0"}, 2, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := imeCursorScale(tc.scale, imeEnv(tc.vars)); got != tc.want {
				t.Errorf("scale=%g vars=%v: factor=%g, want %g", tc.scale, tc.vars, got, tc.want)
			}
		})
	}
}
