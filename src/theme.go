package main

import (
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	appFont     = "Segoe UI Variable Text, Microsoft YaHei UI"
	displayFont = "Segoe UI Variable Display, Bahnschrift, Microsoft YaHei UI"
)

func emphasizedTitle(size float32) s.Attr {
	weight := s.Weight(650)
	if size >= 24 {
		weight = s.Bold
	}
	return s.Of(s.Font(displayFont), s.FontSize(size), s.FontWeight(weight), s.LineHeight(1.24))
}

// 品牌蓝在各目标间保持一致。淡紫表示选择，薄荷绿表示成功，琥珀色提示需关注的状态。
var (
	cPrimary              = s.LightDark(s.Hex("#1842de"), s.Hex("#b5c4ff"))
	cOnPrimary            = s.LightDark(s.Hex("#ffffff"), s.Hex("#001858"))
	cPrimaryContainer     = s.LightDark(s.Hex("#dbe3ff"), s.Hex("#223973"))
	cOnPrimaryContainer   = s.LightDark(s.Hex("#081c61"), s.Hex("#ecf0ff"))
	cSecondaryContainer   = s.LightDark(s.Hex("#e7dcff"), s.Hex("#49336e"))
	cOnSecondaryContainer = s.LightDark(s.Hex("#32145f"), s.Hex("#f3eaff"))
	cTertiary             = s.LightDark(s.Hex("#00614d"), s.Hex("#61ebc0"))
	cTertiaryContainer    = s.LightDark(s.Hex("#88f4cc"), s.Hex("#075544"))
	cOnTertiaryContainer  = s.LightDark(s.Hex("#00352a"), s.Hex("#afffe0"))
	cError                = s.LightDark(s.Hex("#af1436"), s.Hex("#ffb2bf"))
	cErrorContainer       = s.LightDark(s.Hex("#ffdae0"), s.Hex("#761632"))
	cOnErrorContainer     = s.LightDark(s.Hex("#650020"), s.Hex("#ffe5e9"))
	cWarning              = s.LightDark(s.Hex("#804900"), s.Hex("#ffc164"))
	cWarningContainer     = s.LightDark(s.Hex("#ffdf99"), s.Hex("#654000"))
	cOnWarningContainer   = s.LightDark(s.Hex("#522e00"), s.Hex("#ffe6b6"))

	cSurface                 = s.LightDark(s.Hex("#f5f6ff"), s.Hex("#10111c"))
	cSurfaceContainerLowest  = s.LightDark(s.Hex("#ffffff"), s.Hex("#0b0d16"))
	cSurfaceContainerLow     = s.LightDark(s.Hex("#edf0ff"), s.Hex("#191c2b"))
	cSurfaceContainer        = s.LightDark(s.Hex("#e7ebfd"), s.Hex("#202435"))
	cSurfaceContainerHigh    = s.LightDark(s.Hex("#dfe4fa"), s.Hex("#2b3044"))
	cSurfaceContainerHighest = s.LightDark(s.Hex("#d5daf1"), s.Hex("#353b52"))
	cOnSurface               = s.LightDark(s.Hex("#14172a"), s.Hex("#f1f1ff"))
	cOnSurfaceVariant        = s.LightDark(s.Hex("#464961"), s.Hex("#c3c7e1"))
	cOutline                 = s.LightDark(s.Hex("#6e728e"), s.Hex("#9b9fb9"))
	cOutlineVariant          = s.LightDark(s.Hex("#c7cbe1"), s.Hex("#40445b"))
	cInverseSurface          = cOnSurface
	cInverseOnSurface        = cSurface
	cScrim                   = s.LightDark(s.RGBA(10, 13, 40, 0.42), s.RGBA(0, 0, 8, 0.62))
	cShadowKey               = s.LightDark(s.RGBA(9, 20, 76, 0.13), s.RGBA(0, 0, 0, 0.48))
	cShadowAmbient           = s.LightDark(s.RGBA(9, 20, 76, 0.08), s.RGBA(0, 0, 0, 0.28))
	cPanel                   = s.LightDark(s.Hex("#ffffff"), s.Hex("#1c2030"))
	cTerminalBg              = s.LightDark(s.Hex("#ffffff"), s.Hex("#161928"))

	// 状态层在初始化时生成，避免在渲染循环中创建新的自适应色对。
	cReadyPanel           = cPanel.MixOklab(cTertiaryContainer, 0.54)
	cRunningPanel         = cPanel.MixOklab(cWarningContainer, 0.62)
	cOnSurfaceTint        = cOnSurface.Alpha(0.08)
	cOnSurfaceTintPressed = cOnSurface.Alpha(0.12)
	cPrimaryTint          = cPrimary.Alpha(0.08)
	cPrimaryTintPressed   = cPrimary.Alpha(0.12)
	cDisabledContainer    = cOnSurface.Alpha(0.10)
	cDisabledContent      = cOnSurface.Alpha(0.48)

	// 按钮悬停/按压色。
	cFilledHover   = cPrimary.MixOklab(cOnPrimary, 0.08)
	cFilledPressed = cPrimary.MixOklab(cOnPrimary, 0.12)
	cTonalHover    = cSecondaryContainer.MixOklab(cOnSecondaryContainer, 0.08)
	cTonalPressed  = cSecondaryContainer.MixOklab(cOnSecondaryContainer, 0.12)
)

var (
	elevation1 = s.Shadow(
		s.BoxShadow{Y: 1, Blur: 2, Color: cShadowKey},
		s.BoxShadow{Y: 1, Blur: 3, Spread: 1, Color: cShadowAmbient},
	)
	elevation3 = s.Shadow(
		s.BoxShadow{Y: 1, Blur: 3, Color: cShadowKey},
		s.BoxShadow{Y: 4, Blur: 8, Spread: 3, Color: cShadowAmbient},
	)
)

var (
	// 控件快速回弹，面板稍慢。改变布局宽度时采用临界阻尼，避免文字反复换行。
	pressSpring  = ui.Animation{Spring: ui.SpringOptions{Stiffness: 1250, Damping: 49}, Oklab: true}
	panelSpring  = ui.Animation{Spring: ui.SpringOptions{Stiffness: 650, Damping: 38}, Oklab: true}
	stableSpring = ui.Animation{Spring: ui.SpringOptions{Stiffness: 900, Damping: 60}}

	buttonTransition = &ui.Transition{Animation: pressSpring}
	// 选中或加载时前景与背景会对调，两者同时渐变会让文字短暂消失。
	shapeTransition   = &ui.Transition{Animation: pressSpring, Pose: true, Radius: true, Shadow: true}
	cardTransition    = &ui.Transition{Animation: panelSpring}
	sidebarTransition = &ui.Transition{Animation: stableSpring, Width: true}
	pageTransition    = &ui.Transition{Animation: panelSpring, Opacity: true, Pose: true}
	logTransition     = &ui.Transition{Animation: stableSpring, Opacity: true, Pose: true}
	dialogTransition  = &ui.Transition{Animation: panelSpring, Opacity: true, Pose: true, ExitDuration: 130 * time.Millisecond}
	toastTransition   = &ui.Transition{Animation: pressSpring, Opacity: true, Pose: true, ExitDuration: 110 * time.Millisecond}
)

// 原生控件、焦点环和自绘控件共用同一组色彩角色。
func appTheme(dark bool) *ui.Theme {
	t := ui.LightTheme()
	if dark {
		t = ui.DarkTheme()
	}
	t.Background = t.Resolve(cSurface)
	t.Surface = t.Resolve(cSurfaceContainer)
	t.SurfaceHover = t.Resolve(cSurfaceContainerHigh)
	t.SurfacePressed = t.Resolve(cSurfaceContainerHighest)
	t.Border = t.Resolve(cOutlineVariant)
	t.BorderStrong = t.Resolve(cOutline)
	t.Text = t.Resolve(cOnSurface)
	t.TextMuted = t.Resolve(cOnSurfaceVariant)
	t.Accent = t.Resolve(cPrimary)
	t.AccentHover = t.Resolve(cFilledHover)
	t.AccentPressed = t.Resolve(cFilledPressed)
	t.AccentText = t.Resolve(cOnPrimary)
	t.Danger = t.Resolve(cError)
	t.Warning = t.Resolve(cWarning)
	t.Success = t.Resolve(cTertiary)
	t.Selection = t.Accent.Alpha(0.26)
	t.Focus = t.Accent
	t.FocusRingWidth = 3
	t.FocusRingOffset = 2
	t.Scrollbar = t.BorderStrong.Alpha(0.55)
	t.ScrollbarWidth = 6
	t.Inverse = t.Resolve(cInverseSurface)
	t.InverseText = t.Resolve(cInverseOnSurface)
	t.Radius = 16
	t.FontSize = 13
	t.Font = appFont
	t.Spacing = 4
	t.DisableAutoDimming = true
	t.TooltipDelay = 450 * time.Millisecond
	return t
}

// applyUITheme 按主题模式更新原生界面主题；system 模式同时提供浅色与深色主题。
func (a *app) applyUITheme(c *ui.Context, mode string) {
	switch mode {
	case "light":
		c.SetTheme(appTheme(false))
	case "dark":
		c.SetTheme(appTheme(true))
	default:
		c.SetThemes(appTheme(false), appTheme(true))
	}
}

// nativeThemeSource 将界面主题模式映射为系统原生外观来源。
func nativeThemeSource(mode string) mygo.ThemeSource {
	switch mode {
	case "light":
		return mygo.ThemeLight
	case "dark":
		return mygo.ThemeDark
	default:
		return mygo.ThemeSystem
	}
}
