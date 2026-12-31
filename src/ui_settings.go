package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) settingsPage(narrow *ui.Memo[bool], minH *ui.Memo[float32]) {
	ui.Column().Style(pageStyle(1040, minH)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(0, 4)).Children(func() {
			ui.Icon(icPalette).Style(s.Width(28), s.Height(28), s.TextColor(cPrimary))
			ui.Text("外观主题").Style(emphasizedTitle(30), s.TextColor(cOnSurface), s.When(narrow.Get, s.FontSize(26)))
			ui.Box().Style(s.Grow(1))
			mdBadge(func() string { return "当前：" + themeNames[a.themeMode.Get()] }, "default", false)
		})
		ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(8)).Children(func() {
			a.themeCard("system", "跟随系统", "随 Windows 自动切换", icDesktopWin)
			a.themeCard("light", "浅色模式", "始终使用浅色背景", icLightMode)
			a.themeCard("dark", "深色模式", "始终使用深色背景", icDarkMode)
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(6, 4, 0, 4)).Children(func() {
			ui.Icon(icInfo).Style(s.Width(23), s.Height(23), s.TextColor(cPrimary))
			ui.Text("帮助与关于").Style(emphasizedTitle(22), s.TextColor(cOnSurface))
			ui.Box().Style(s.Grow(1))
			mdBadge("MIT 协议", "default", false)
		})
		a.helpAbout()
	})
}

func (a *app) themeCard(id, name, detail string, icon *ui.SVG) {
	selected := func() bool { return a.themeMode.Get() == id }
	ui.ButtonBase().Role(ui.RoleRadio).Checked(selected).Label(name).
		OnClick(func() { a.setThemeMode(id, true) }).
		Style(
			s.Width(s.Fill), s.Padding(12, 12, 16, 12), s.Radius(26), s.Gap(10),
			s.Direction(s.Vertical), s.Cursor(s.CursorPointer), s.BorderWidth(2),
			ui.Animate(cardTransition),
			s.Dynamic(func() s.Attr {
				if selected() {
					return s.Of(s.Background(cPrimaryContainer), s.TextColor(cOnPrimaryContainer), s.BorderColor(cPrimary), s.Radius(26, 26, 12, 26))
				}
				return s.Of(s.Background(cPanel), s.TextColor(cOnSurface), s.BorderColor(s.Transparent), s.Hover(s.BorderColor(cOutline)))
			}),
			s.Pressed(s.Scale(0.97), s.Radius(16)),
		).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(78), s.Radius(15), s.Overflow(s.Clip)).Children(func() {
			if id != "dark" {
				themePreview(false)
			}
			if id != "light" {
				themePreview(true)
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 4), s.Gap(8)).Children(func() {
			ui.Icon(icon).Style(s.Width(22), s.Height(22))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(name).Style(emphasizedTitle(16))
				ui.Text(detail).Style(s.FontSize(12), s.LineHeight(1.4))
			})
			ui.Box().Style(
				s.Width(22), s.Height(22), s.Radius(11), s.BorderWidth(2), s.BorderColor(cOutline),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), ui.Animate(buttonTransition),
				s.When(selected, s.Background(cPrimary), s.BorderColor(cPrimary)),
			).Children(func() {
				ui.Show(selected, func() {
					ui.Icon(icCheck).Style(s.Width(16), s.Height(16), s.TextColor(cOnPrimary),
						ui.Animate(buttonTransition), s.Enter(s.Scale(0.5), s.Rotate(-20)))
				})
			})
		})
	})
}

// 预览独立解析明暗色，切换当前主题时仍能对照两种外观。
func themePreview(dark bool) {
	color := appTheme(dark).Resolve
	ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Gap(5), s.Padding(10), s.Background(color(cSurfaceContainerLow))).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(34), s.Radius(12, 12, 4, 4), s.Padding(0, 8),
			s.Background(color(cReadyPanel)), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Icon(icBloom).Style(s.Width(18), s.Height(18), s.TextColor(color(cTertiary)))
			ui.Box().Style(s.Width(s.Percent(37)), s.Height(12), s.Radius(6), s.Background(color(cPrimary)))
		})
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Gap(4)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.Radius(4, 4, 4, 10), s.Background(color(cPanel)))
			ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.Radius(4, 4, 10, 4), s.Background(color(cSecondaryContainer)))
		})
	})
}

func (a *app) helpAbout() {
	ui.Column().Style(s.Width(s.Fill), s.Padding(8, 20, 18, 20), s.Radius(28), s.Background(cPanel)).Children(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			infoRow(icLockFill, "安全自动备份", func() {
				ui.Text(func() string { return a.backupHint() }).Style(
					s.FontSize(13), s.LineHeight(1.5), s.TextColor(cOnSurfaceVariant),
				)
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cSurfaceContainer))
			infoRow(icBackupRestore, "无损原版还原", func() {
				ui.Text("随时从备份还原至未经修改的官方英文程序，不保留额外缓存或配置变更。").Style(
					s.FontSize(13), s.LineHeight(1.5), s.TextColor(cOnSurfaceVariant),
				)
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cSurfaceContainer))
			infoRow(icTranslate, "汉化词库致谢", func() {
				ui.RichText(func() {
					ui.Text("感谢 ")
					ui.Text("Antigravity-Chinese-Localization").Style(s.Font("monospace"), s.TextColor(cPrimary))
					ui.Text(" 提供词库，Capy 引擎与词库基于 ")
					ui.Text("NJjojoj/capy-zh").Style(s.Font("monospace"), s.TextColor(cPrimary))
					ui.Text("（MIT 协议）。")
				}).Style(
					s.FontSize(13), s.LineHeight(1.5), s.TextColor(cOnSurfaceVariant),
				)
				ui.Row().Style(s.MarginTop(6), s.Gap(4), s.Wrap(true)).Children(func() {
					mdButton("text", "访问上游词库", icArrowOutward, 16, func() { a.openExternalUrl(antigravityZhRepoURL) },
						nil, nil, "在默认浏览器中打开 Antigravity-Chinese-Localization 项目")
					mdButton("text", "访问 capy-zh", icArrowOutward, 16, func() { a.openExternalUrl(capyZhRepoURL) },
						nil, nil, "在默认浏览器中打开 capy-zh 项目")
				})
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cSurfaceContainer))
			infoRow(icTranslate, "Claude 汉化致谢", func() {
				ui.RichText(func() {
					ui.Text("感谢 ")
					ui.Text("javaht/claude-desktop-zh-cn").Style(s.Font("monospace"), s.TextColor(cPrimary))
					ui.Text(" 与 ")
					ui.Text("taekchef/claude-code-zh-cn").Style(s.Font("monospace"), s.TextColor(cPrimary))
					ui.Text(" 提供 Claude Desktop 与 Claude Code 汉化资源（MIT 协议）。")
				}).Style(
					s.FontSize(13), s.LineHeight(1.5), s.TextColor(cOnSurfaceVariant),
				)
				ui.Row().Style(s.MarginTop(6), s.Gap(4), s.Wrap(true)).Children(func() {
					mdButton("text", "访问 claude-desktop-zh-cn", icArrowOutward, 16, func() { a.openExternalUrl(claudeDesktopZhURL) },
						nil, nil, "在默认浏览器中打开 claude-desktop-zh-cn 项目")
					mdButton("text", "访问 claude-code-zh-cn", icArrowOutward, 16, func() { a.openExternalUrl(claudeCodeZhURL) },
						nil, nil, "在默认浏览器中打开 claude-code-zh-cn 项目")
				})
			})
		})

		ui.Row().Style(
			s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center),
			s.Justify(s.SpaceBetween), s.Gap(18),
			s.MarginTop(4), s.PaddingTop(13),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(cOutlineVariant),
		).Children(func() {
			ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(5)).Children(func() {
				ui.Text("haoze-evolluling / AgentToCN").Style(
					emphasizedTitle(17), s.TextColor(cOnSurface),
				)
				ui.Text("采用 Material 3 Expressive 设计的简体中文汉化工具。").Style(
					s.FontSize(12), s.LineHeight(1.5), s.TextColor(cOnSurfaceVariant),
				)
				ui.Text(githubRepoURL).Style(
					s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Medium), s.LetterSpacing(0.5),
					s.TextColor(cPrimary),
				).Selectable()
			})
			mdButton("tonal", "打开仓库", icArrowOutward, 17, func() { a.openExternalUrl("") },
				nil, nil, "在默认浏览器中打开 GitHub 仓库")
		})
	})
}

// infoRow 构建带图标的说明行。
func infoRow(icon *ui.SVG, title string, body func()) {
	ui.Row().Style(
		s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(14), s.Padding(10, 2),
	).Children(func() {
		ui.Box().Style(
			s.Width(40), s.Height(40), s.Radius(20, 20, 8, 20),
			s.Background(cPrimaryContainer), s.TextColor(cOnPrimaryContainer),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		).Children(func() {
			ui.Icon(icon).Style(s.Width(20), s.Height(20))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(15), s.FontWeight(s.Bold), s.LineHeight(1.35), s.TextColor(cOnSurface),
			)
			body()
		})
	})
}
