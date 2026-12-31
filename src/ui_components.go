package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// strFn 将字符串、函数或信号统一为 func() string。
func strFn(v any) func() string {
	switch x := v.(type) {
	case string:
		return func() string { return x }
	case func() string:
		return x
	case *ui.Signal[string]:
		return x.Get
	case *ui.Memo[string]:
		return x.Get
	}
	return func() string { return "" }
}

// boolFn 将布尔值、函数或信号统一为 func() bool；nil 返回 nil。
func boolFn(v any) func() bool {
	switch x := v.(type) {
	case bool:
		return func() bool { return x }
	case func() bool:
		return x
	case *ui.Signal[bool]:
		return x.Get
	case *ui.Memo[bool]:
		return x.Get
	}
	return nil
}

// textEl 创建可绑定字符串、函数或信号的文本元素。
func textEl(v any) ui.Element {
	switch x := v.(type) {
	case string:
		return ui.Text(x)
	case func() string:
		return ui.Text(x)
	case *ui.Signal[string]:
		return ui.Text(x)
	case *ui.Memo[string]:
		return ui.Text(x)
	}
	return ui.Text("")
}

// withTooltip 为元素附加可选提示。
func withTooltip(el ui.Element, tip any) ui.Element {
	switch x := tip.(type) {
	case string:
		if x != "" {
			return el.Tooltip(x)
		}
	case func() string:
		if x != nil {
			return el.Tooltip(x)
		}
	}
	return el
}

// badgeColors 返回状态徽章（背景色、前景色）。
func badgeColors(status string) (bg, fg s.Color) {
	switch status {
	case "ok":
		return cTertiaryContainer, cOnTertiaryContainer
	case "warn":
		return cWarningContainer, cOnWarningContainer
	case "err":
		return cErrorContainer, cOnErrorContainer
	default:
		return cSecondaryContainer, cOnSecondaryContainer
	}
}

// statusBoxColors 返回状态图标盒（背景色、前景色）。
func statusBoxColors(status string) (bg, fg s.Color) {
	switch status {
	case "ok":
		return cTertiaryContainer, cOnTertiaryContainer
	case "warn":
		return cWarningContainer, cOnWarningContainer
	case "err":
		return cErrorContainer, cOnErrorContainer
	default:
		return cPrimaryContainer, cOnPrimaryContainer
	}
}

// mdBadge 创建 M3 状态徽章。
func mdBadge(label any, status any, showDot bool, extra ...s.Attr) ui.Element {
	statusFn := strFn(status)
	attrs := []s.Attr{
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6),
		s.Padding(3, 10), s.Radius(999),
		s.FontSize(12), s.FontWeight(s.Semibold), s.LetterSpacing(0.3), s.LineHeight(1.3),
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			bg, fg := badgeColors(statusFn())
			return s.Of(s.Background(bg), s.TextColor(fg))
		}),
	}
	attrs = append(attrs, extra...)
	return ui.Row().Style(attrs...).Children(func() {
		if showDot {
			ui.Box().Style(
				s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					_, fg := badgeColors(statusFn())
					return s.Background(fg)
				}),
			)
		}
		textEl(label)
	})
}

// statusIconBox 创建状态卡片的图标盒。
func statusIconBox(icon *ui.SVG, status any) ui.Element {
	statusFn := strFn(status)
	return ui.Box().Style(
		s.Width(36), s.Height(36), s.Radius(18, 18, 8, 18),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			bg, fg := statusBoxColors(statusFn())
			return s.Of(s.Background(bg), s.TextColor(fg))
		}),
	).Children(func() {
		ui.Icon(icon).Style(s.Width(20), s.Height(20))
	})
}

// mdButton 创建 M3 按钮，支持 filled / tonal / outlined / text。
func mdButton(variant string, label any, icon *ui.SVG, iconSize float32, onClick func(), disabled, loading, tooltip any, extra ...s.Attr) ui.Element {
	disabledFn := boolFn(disabled)
	loadingFn := boolFn(loading)

	var bg, fg, hoverBg, pressedBg s.Color
	var variantAttrs s.Attr
	switch variant {
	case "tonal":
		bg, fg, hoverBg, pressedBg = cSecondaryContainer, cOnSecondaryContainer, cTonalHover, cTonalPressed
	case "outlined", "text":
		bg, fg, hoverBg, pressedBg = s.Transparent, cPrimary, cPrimaryTint, cPrimaryTintPressed
	default:
		bg, fg, hoverBg, pressedBg = cPrimary, cOnPrimary, cFilledHover, cFilledPressed
	}

	padX := float32(20)
	disabledBg := cDisabledContainer
	switch variant {
	case "text":
		padX = 12
		disabledBg = s.Transparent
	case "outlined":
		disabledBg = s.Transparent
		variantAttrs = s.Of(s.BorderWidth(1), s.BorderColor(cOutline), s.Disabled(s.BorderColor(cDisabledContainer)))
	default:
		variantAttrs = s.Hover(elevation1)
	}

	transition := buttonTransition
	if loadingFn != nil {
		transition = shapeTransition
	}
	attrs := []s.Attr{
		s.Height(40), s.Padding(0, padX), s.Radius(20),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(8),
		s.Background(bg), s.TextColor(fg),
		s.FontSize(14), s.FontWeight(s.Semibold), s.LetterSpacing(0.1), s.LineHeight(20.0 / 14.0),
		s.NoShrink(true), s.Cursor(s.CursorPointer),
		variantAttrs,
		s.Hover(s.Background(hoverBg)),
		s.Pressed(s.Background(pressedBg), s.Scale(0.965), s.Radius(10)),
		s.Disabled(s.Background(disabledBg), s.TextColor(cDisabledContent)),
		ui.Animate(transition),
	}
	if loadingFn != nil {
		attrs = append(attrs, s.When(loadingFn, s.Disabled(s.Background(cPanel), s.TextColor(cPrimary))))
	}
	attrs = append(attrs, extra...)

	el := ui.ButtonBase().Label(strFn(label)).Style(attrs...).OnClick(func() {
		if loadingFn != nil && loadingFn() {
			return
		}
		if disabledFn != nil && disabledFn() {
			return
		}
		if onClick != nil {
			onClick()
		}
	}).Children(func() {
		if loadingFn != nil {
			ui.Show(func() bool { return loadingFn() }, func() {
				ui.Spinner().Style(s.Width(18), s.Height(18), s.TextColor(cPrimary))
			}, func() {
				if icon != nil {
					ui.Icon(icon).Style(s.Width(iconSize), s.Height(iconSize))
				}
			})
		} else if icon != nil {
			ui.Icon(icon).Style(s.Width(iconSize), s.Height(iconSize))
		}
		textEl(label).Style(s.NoWrap(true))
	})

	if disabledFn != nil || loadingFn != nil {
		el.Disabled(func() bool {
			if disabledFn != nil && disabledFn() {
				return true
			}
			return loadingFn != nil && loadingFn()
		})
	}
	el = withTooltip(el, tooltip)
	return el
}

// iconButton 创建圆形图标按钮。
func iconButton(icon *ui.SVG, iconSize, size float32, label string, onClick func(), disabled any, tooltip string) ui.Element {
	disabledFn := boolFn(disabled)
	el := ui.ButtonBase().Label(label).Style(
		s.Width(size), s.Height(size), s.Radius(size/2),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(cOnSurfaceVariant),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.Hover(s.Background(cOnSurfaceTint), s.TextColor(cOnSurface)),
		s.Pressed(s.Background(cOnSurfaceTintPressed), s.Scale(0.91), s.Radius(9)),
		s.Disabled(s.Background(s.Transparent), s.TextColor(cDisabledContent)),
		ui.Animate(buttonTransition),
	).OnClick(func() {
		if disabledFn != nil && disabledFn() {
			return
		}
		if onClick != nil {
			onClick()
		}
	}).Children(func() {
		ui.Icon(icon).Style(s.Width(iconSize), s.Height(iconSize))
	})
	if disabledFn != nil {
		el.Disabled(disabledFn)
	}
	if tooltip != "" {
		el.Tooltip(tooltip)
	}
	return el
}

// pageStyle 返回页面容器的公共样式。
func pageStyle(maxWidth float32, minH *ui.Memo[float32]) s.Attr {
	return s.Of(
		s.Width(s.Fill), s.MaxWidth(maxWidth), s.AlignSelf(s.Center),
		s.MinHeight(func() s.Length { return s.Px(minH.Get()) }),
		s.Direction(s.Vertical), s.Gap(14),
		ui.Animate(pageTransition),
		s.Enter(s.Opacity(0), s.Translate(0, 8)),
	)
}
