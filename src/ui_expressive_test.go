package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 按相对亮度检查实际解析后的 sRGB 颜色，包括交互态与深色模式。
func contrastRatio(a, b s.Color) float64 {
	linear := func(v uint8) float64 {
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	luminance := func(c s.Color) float64 {
		return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func TestExpressiveContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		theme := appTheme(dark)
		check := func(name string, fg, bg s.Color, minimum float64) {
			t.Helper()
			fg, bg = theme.Resolve(fg), theme.Resolve(bg)
			if ratio := contrastRatio(fg, bg); fg.A != 255 || bg.A != 255 || ratio < minimum {
				t.Errorf("dark=%v %s: contrast %.2f, want at least %.1f for opaque colors", dark, name, ratio, minimum)
			}
		}
		for _, bg := range []s.Color{cPanel, cSurface, cSurfaceContainerLow, cTerminalBg} {
			check("body", cOnSurface, bg, 4.5)
			check("caption", cOnSurfaceVariant, bg, 4.5)
			check("link", cPrimary, bg, 4.5)
			check("focus ring", theme.Focus, bg, 3)
		}
		for _, bg := range []s.Color{cPrimary, cFilledHover, cFilledPressed} {
			check("primary button", cOnPrimary, bg, 4.5)
		}
		for _, bg := range []s.Color{cSecondaryContainer, cTonalHover, cTonalPressed} {
			check("tonal button", cOnSecondaryContainer, bg, 4.5)
		}
		for _, status := range []string{"ok", "warn", "err", "default"} {
			bg, fg := badgeColors(status)
			check("badge "+status, fg, bg, 4.5)
		}
		for _, typ := range []string{"info", "success", "warn", "error"} {
			check("log "+typ, logColor(typ), cTerminalBg, 4.5)
		}
		check("ready", cOnPrimaryContainer, cPrimaryContainer, 4.5)
		check("localized", cOnTertiaryContainer, cReadyPanel, 4.5)
		check("running", cOnWarningContainer, cRunningPanel, 4.5)
		check("toast", cInverseOnSurface, cInverseSurface, 4.5)
	}
}

func TestDashboardPrimaryAction(t *testing.T) {
	a := newApp(nil, "")
	tt := ui.NewTester(a.view, 980, 600)
	defer tt.Close()
	for _, test := range []struct {
		status        AppStatus
		busy          bool
		action, label string
		panel         s.Color
	}{
		{AppStatus{}, false, "选择核心文件", "待检测", cSecondaryContainer},
		{AppStatus{AsarExists: true}, false, "安装汉化", "英文原版", cPrimaryContainer},
		{AppStatus{AsarExists: true}, true, "处理中", "任务进行中", cPrimaryContainer},
		{AppStatus{AsarExists: true, IsLocalized: true}, false, "更新汉化", "已汉化", cReadyPanel},
		{AppStatus{AsarExists: true, IsLocalized: true, IsRunning: true}, false, "更新汉化", "已汉化", cRunningPanel},
	} {
		a.status.Set(test.status)
		a.isLoading.Set(test.busy)
		tt.Frame()
		tt.Advance(600 * time.Millisecond)
		if !tt.HasExactText(test.label) {
			t.Errorf("%s missing status %q", test.action, test.label)
		}
		for _, action := range []string{"选择核心文件", "安装汉化", "更新汉化", "处理中"} {
			if tt.HasExactText(action) != (action == test.action) {
				t.Errorf("state %+v busy=%v, unexpected visibility of %q", test.status, test.busy, action)
			}
		}
		// 在图标和标题之间取色，避开文字与抗锯齿边缘。
		title, ok := tt.Find("汉化工作台")
		if !ok {
			t.Fatal("dashboard header missing")
		}
		want := a.ctx.Theme().Resolve(test.panel)
		got := tt.Image().RGBAAt(int(title.X)-8, int(title.Y))
		if got.R != want.R || got.G != want.G || got.B != want.B {
			t.Errorf("%s panel color = %v, want %v", test.action, got, want)
		}
	}
}

func TestThemePreviewSelection(t *testing.T) {
	a := newTestApp()
	a.page.Set("settings")
	tt := ui.NewTester(a.view, 900, 600)
	defer tt.Close()
	for _, step := range []struct {
		choose               string
		systemDark, wantDark bool
	}{
		{"深色模式", false, true},
		{"浅色模式", true, false},
		{"跟随系统", true, true},
		{"跟随系统", false, false},
	} {
		if !tt.Checked(step.choose) {
			if err := tt.Click(step.choose); err != nil {
				t.Fatal(err)
			}
		}
		tt.SetDark(step.systemDark)
		tt.Advance(600 * time.Millisecond)
		for _, mode := range []string{"跟随系统", "深色模式", "浅色模式"} {
			if tt.Checked(mode) != (mode == step.choose) {
				t.Errorf("unexpected selection %s in %s", mode, step.choose)
			}
		}
		theme := a.ctx.Theme()
		if theme.Dark != step.wantDark || theme.Accent != appTheme(step.wantDark).Accent {
			t.Errorf("selection %s, system dark=%v, got dark=%v accent=%v", step.choose, step.systemDark, theme.Dark, theme.Accent)
		}
	}
}

func TestDashboardResponsiveActions(t *testing.T) {
	a := newTestApp()
	a.asarPath.Set("D:/" + strings.Repeat("很长的安装目录/", 30) + "app.asar")
	a.target.Set("claude-desktop")
	tt := ui.NewTester(a.view, 1000, 680)
	defer tt.Close()
	for _, width := range []float32{1000, 900, 979, 980, 1440} {
		tt.Resize(width, 600)
		tt.Advance(600 * time.Millisecond)
		for _, row := range [][]string{
			{"汉化工作台", "更新汉化"},
			{"原版备份", "还原英文原版", "运行状态", "启动 Claude Desktop"},
			{"目标路径", "刷新检测", "清理缓存"},
			{"app.asar", "复制完整路径", "在文件资源管理器中打开", "浏览"},
			{"运行日志", "复制全部运行日志", "清空运行日志"},
		} {
			var right float32
			for _, name := range row {
				r, ok := tt.Find(name)
				if !ok || r.X < right || r.W <= 0 || r.X+r.W > width || r.Y < titlebarHeight || r.Y+r.H > 600 {
					t.Errorf("width %.0f: %s bounds %+v after x=%.0f", width, name, r, right)
				}
				right = r.X + r.W
			}
		}
	}
}

func TestButtonSpring(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		clicked := false
		tt := ui.NewTester(func() {
			mdButton("filled", "按压", nil, 0, func() { clicked = true }, nil, nil, nil, s.Width(200))
		}, 360, 100)
		tt.SetReduceMotion(reduced)
		before, ok := tt.Find("按压")
		if !ok {
			t.Fatal("button missing")
		}
		tt.PressButton(before.Center(), 0, 1)
		start, _ := tt.Find("按压")
		tt.Advance(25 * time.Millisecond)
		mid, _ := tt.Find("按压")
		tt.Advance(80 * time.Millisecond)
		peak, _ := tt.Find("按压")
		tt.Advance(500 * time.Millisecond)
		held, _ := tt.Find("按压")
		if held.W >= before.W || clicked {
			t.Errorf("invalid held state: %v, clicked=%v", held, clicked)
		}
		if reduced {
			if start.W != held.W || mid.W != held.W || peak.W != held.W {
				t.Errorf("reduced motion animated scale: %v %v %v", start.W, mid.W, held.W)
			}
		} else if !(start.W > mid.W && mid.W > held.W && peak.W < held.W && held.W-peak.W < 1) {
			t.Errorf("expected compression and subpixel overshoot: %v %v %v %v", start.W, mid.W, peak.W, held.W)
		}
		tt.ReleaseButton(before.Center(), 0)
		tt.Advance(600 * time.Millisecond)
		end, _ := tt.Find("按压")
		if !clicked || end != before || tt.Animating() {
			t.Errorf("button did not settle: %v, clicked=%v", end, clicked)
		}
		tt.Close()
	}
}

func TestNarrowNavigationSpring(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		a := newTestApp()
		tt := ui.NewTesterWith(a.view, 900, 600, ui.TesterOptions{ReduceMotion: reduced})
		tt.SetScale(1.5)
		tt.Advance(time.Second)
		nav, ok := tt.Find("设置")
		if !ok {
			t.Fatal("settings button missing")
		}
		tt.PressButton(nav.Center(), 0, 1)
		pressed, _ := tt.Find("设置")
		tt.Advance(350 * time.Millisecond)
		held, _ := tt.Find("设置")
		if held.W >= nav.W || (pressed.W == held.W) != reduced {
			t.Errorf("reduced=%v: navigation widths %.2f -> %.2f -> %.2f", reduced, nav.W, pressed.W, held.W)
		}
		tt.ReleaseButton(nav.Center(), 0)
		enter, ok := tt.Find("外观主题")
		if !ok {
			t.Fatal("settings page missing")
		}
		tt.MoveTo(ui.Point{X: 80, Y: 60})
		tt.Advance(160 * time.Millisecond)
		peak, _ := tt.Find("外观主题")
		tt.Advance(600 * time.Millisecond)
		end, _ := tt.Find("外观主题")
		if reduced {
			if enter.Y != end.Y || peak.Y != end.Y {
				t.Errorf("reduced motion moved page: %v -> %v -> %v", enter.Y, peak.Y, end.Y)
			}
		} else if !(enter.Y > end.Y && peak.Y < end.Y && end.Y-peak.Y < 1) {
			t.Errorf("expected page spring: %v -> %v -> %v", enter.Y, peak.Y, end.Y)
		}
		if settled, _ := tt.Find("设置"); settled != nav || tt.Animating() {
			t.Errorf("navigation did not settle: %v", settled)
		}
		tt.Close()
	}
}

// 颜色反转时逐帧检查文字。只看动画两端会漏掉字色与底色在中途趋同的情况。
func TestActionTransitionContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		tt := ui.NewTester(a.view, 1000, 680)
		tt.SetDark(dark)
		tt.Advance(time.Second)
		check := func(names ...string) {
			t.Helper()
			for frame := 0; frame < 6; frame++ {
				tt.Frame()
				img := tt.Image()
				for _, name := range names {
					r, ok := tt.Find(name)
					if !ok {
						t.Fatalf("missing %s", name)
					}
					// 从上方留白取底色，在文字内部找实心笔画，避开图标、圆角和抗锯齿边缘。
					bg := img.RGBAAt(int(r.Center().X), int(r.Y)+6)
					left := r.X + 0.85*r.H
					if name == "处理中" || name == "更新汉化" {
						left = r.Center().X
					}
					var ratio float64
					for y := int(r.Center().Y) - 8; y <= int(r.Center().Y)+8; y++ {
						for x := int(left); x < int(r.X+r.W-r.H/2); x++ {
							fg := img.RGBAAt(x, y)
							if fg != bg {
								ratio = max(ratio, contrastRatio(s.RGB(fg.R, fg.G, fg.B), s.RGB(bg.R, bg.G, bg.B)))
							}
						}
					}
					if ratio < 4.5 {
						t.Errorf("dark=%v %s frame %d: text contrast %.2f, want >= 4.5", dark, name, frame, ratio)
					}
				}
			}
			tt.Advance(500 * time.Millisecond)
		}
		a.isLoading.Set(true)
		check("处理中")
		a.isLoading.Set(false)
		check("更新汉化")
		for _, nav := range []string{"设置", "汉化"} {
			if err := tt.Click(nav); err != nil {
				t.Fatal(err)
			}
			check("汉化", "设置")
		}
		tt.Close()
	}
}

func TestDashboardDPI(t *testing.T) {
	for _, size := range [][2]float32{{900, 600}, {980, 600}, {1000, 680}} {
		w, h := size[0], size[1]
		t.Run(fmt.Sprintf("%gx%g", w, h), func(t *testing.T) {
			a := newTestApp()
			a.target.Set("claude-desktop")
			a.asarPath.Set("D:/" + strings.Repeat("中文安装目录/", 16) + "resources/app.asar")
			tt := ui.NewTester(a.view, w, h)
			defer tt.Close()
			font := ui.Font{Family: displayFont, Size: 36, Weight: 700}
			if w < 980 {
				font.Size = 32
			}
			var titleWidth float32
			for _, g := range ui.Shape(a.targetDisplay(), font) {
				titleWidth += g.Advance
			}
			for _, scale := range []float32{1, 1.25, 1.5} {
				tt.SetScale(scale)
				for _, dark := range []bool{false, true} {
					tt.SetDark(dark)
					tt.Advance(500 * time.Millisecond)
					img := tt.Image()
					if img.Bounds().Dx() != int(w*scale) || img.Bounds().Dy() != int(h*scale) {
						t.Fatalf("scale %g: unexpected output size %v", scale, img.Bounds())
					}
					title, ok := tt.AccessByRole(ui.RoleText, a.targetDisplay())
					button, found := tt.Find("更新汉化")
					if !ok || !found || title.Bounds.W < titleWidth || title.Bounds.X+title.Bounds.W > button.X {
						t.Errorf("scale %g: title %v needs %.1f DIP before %v", scale, title.Bounds, titleWidth, button)
					}
					path, ok := tt.Find(a.pathDirectory())
					copyBtn, found := tt.Find("复制完整路径")
					if !ok || !found || path.W <= 0 || path.H > 20 || path.X+path.W > copyBtn.X {
						t.Errorf("scale %g: path %v should fit one line before %v", scale, path, copyBtn)
					}
					target, ok := tt.AccessByRole(ui.RoleRadio, a.targetDisplay())
					if !ok || !target.Checked || target.Offscreen {
						t.Errorf("scale %g: selected target missing", scale)
					}
					for _, item := range []struct {
						box ui.Rect
						bg  s.Color
					}{{target.Bounds, cPrimaryContainer}, {button, cPrimary}} {
						p := img.RGBAAt(int(item.box.Center().X*scale), int((item.box.Y+6)*scale))
						want := appTheme(dark).Resolve(item.bg)
						if s.RGB(p.R, p.G, p.B) != want {
							t.Errorf("scale %g dark=%v: background %v, want %v", scale, dark, p, want)
						}
					}
				}
			}
			if err := tt.Click("复制完整路径"); err != nil || tt.Clipboard() != a.asarPath.Peek() {
				t.Errorf("copy truncated path: %v", err)
			}
		})
	}
}
