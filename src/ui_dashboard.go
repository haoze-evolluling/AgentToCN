package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 工作台将下一步操作与当前目标放在一起，次要操作跟随对应的状态。
func (a *app) dashboardPage(narrow *ui.Memo[bool], minH *ui.Memo[float32]) {
	ui.Column().Style(pageStyle(1180, minH)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			a.dashboardHeader(narrow)
			a.dashboardActions()
		})
		a.pathCard()
		a.executionLog()
	})
}

type dashboardState struct {
	label, hint, badge string
	panel, ink         s.Color
	icon               *ui.SVG
}

func (a *app) dashboardState() dashboardState {
	st := a.status.Get()
	switch {
	case a.isLoading.Get():
		return dashboardState{"任务进行中", "可在运行日志中查看进度。", "default", cPrimaryContainer, cOnPrimaryContainer, icRefresh}
	case !st.AsarExists:
		return dashboardState{"待检测", "请选择 " + a.targetDisplay() + " 安装目录中的 " + a.coreFileName() + " 文件。", "warn", cSecondaryContainer, cOnSecondaryContainer, icFolderOpen}
	case st.IsRunning:
		label := "英文原版"
		if st.IsLocalized {
			label = "已汉化"
		}
		return dashboardState{label, a.targetDisplay() + " 正在运行，安装或还原前会请求关闭客户端。", "warn", cRunningPanel, cOnWarningContainer, icWarningFill}
	case st.IsLocalized:
		return dashboardState{"已汉化", "已安装简体中文补丁，可更新汉化或启动应用。", "ok", cReadyPanel, cOnTertiaryContainer, icCheck}
	default:
		return dashboardState{"英文原版", "核心文件已就绪，安装汉化后即可使用简体中文。", "default", cPrimaryContainer, cOnPrimaryContainer, icTranslate}
	}
}

func (a *app) dashboardHeader(narrow *ui.Memo[bool]) {
	state := ui.NewMemo(a.dashboardState)
	ui.Row().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Padding(20, 24), s.Gap(18),
		s.Radius(34, 34, 8, 8), ui.Animate(cardTransition),
		s.Dynamic(func() s.Attr {
			st := state.Get()
			return s.Of(s.Background(st.panel), s.TextColor(st.ink))
		}),
	).Children(func() {
		// 花形底与状态图标分开运动，状态切换时图标始终保持正向。
		ui.Box().Style(s.Width(80), s.Height(80), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(icBloom).Style(
				s.Position(s.Absolute), s.Insets(0), s.Width(80), s.Height(80),
				ui.Animate(cardTransition),
				s.Dynamic(func() s.Attr {
					switch state.Get().badge {
					case "ok":
						return s.Of(s.TextColor(cTertiary), s.Rotate(22))
					case "warn":
						return s.Of(s.TextColor(cWarning), s.Rotate(-14))
					default:
						return s.TextColor(cPrimary)
					}
				}),
			)
			ui.Icon(func() *ui.SVG { return state.Get().icon }).
				ContentTransition(ui.ContentTransition{Animation: panelSpring}).
				Style(s.Width(38), s.Height(38), s.TextColor(cOnPrimary))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text("汉化工作台").Style(s.FontSize(13), s.LetterSpacing(0.6), s.FontWeight(s.Semibold))
				mdBadge(func() string { return state.Get().label }, func() string { return state.Get().badge }, true)
			})
			ui.Text(a.targetDisplay).Style(
				emphasizedTitle(36), s.LetterSpacing(-0.6), s.SingleLine(true),
				s.When(narrow.Get, s.FontSize(32)),
			)
			ui.Text(func() string { return state.Get().hint }).Style(s.FontSize(13), s.LineHeight(1.45))
		})
		a.primaryAction()
	})
}

func (a *app) primaryAction() {
	large := s.Of(s.Height(58), s.MinWidth(168), s.Radius(29), s.FontSize(17), s.FontWeight(s.Bold), s.Gap(10))
	ui.Show(func() bool { return !a.status.Get().AsarExists && !a.isLoading.Get() }, func() {
		mdButton("filled", "选择核心文件", icFolderOpen, 22, a.browsePath, nil, nil,
			func() string { return "浏览并选择 " + a.coreFileName() }, large)
	}, func() {
		mdButton("filled", func() string {
			if a.isLoading.Get() {
				return "处理中"
			}
			if a.status.Get().IsLocalized {
				return "更新汉化"
			}
			return "安装汉化"
		}, icTranslate, 22, a.handleApply,
			func() bool { return !a.status.Get().AsarExists },
			a.isLoading, "安装或更新简体中文汉化补丁", large)
	})
}

func (a *app) dashboardActions() {
	ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(4)).Children(func() {
		connected := s.Of(s.Width(s.Fill), s.Padding(13, 16), s.Align(s.Center), s.Gap(10), s.Background(cPanel))
		ui.Row().Style(connected, s.Radius(8, 8, 8, 28)).Children(func() {
			actionStatus(icBackupRestore, "原版备份", func() string {
				if a.status.Get().BackupExists {
					return "可用"
				}
				return "尚未生成"
			}, func() string {
				if a.status.Get().BackupExists {
					return "ok"
				}
				return "default"
			})
			mdButton("outlined", "还原英文原版", nil, 0, a.handleRestore, func() bool {
				st := a.status.Get()
				return a.isLoading.Get() || !st.AsarExists || !st.BackupExists || !st.IsLocalized
			}, nil, a.restoreTitle, s.Padding(0, 16))
		})
		ui.Row().Style(connected, s.Radius(8, 8, 28, 8)).Children(func() {
			actionStatus(icWebAssetFill, "运行状态", func() string {
				if a.status.Get().IsRunning {
					return "运行中"
				}
				return "未运行"
			}, func() string {
				if a.status.Get().IsRunning {
					return "warn"
				}
				return "default"
			})
			mdButton("tonal", func() string {
				if a.status.Get().IsRunning {
					return a.targetDisplay() + " 已运行"
				}
				return "启动 " + a.targetDisplay()
			}, icRocketLaunch, 18, a.handleLaunch, func() bool {
				st := a.status.Get()
				return a.isLoading.Get() || st.IsRunning || !st.AsarExists
			}, nil, func() string {
				if a.status.Get().IsRunning {
					return a.targetDisplay() + " 已在运行"
				}
				return "启动 " + a.targetDisplay() + " 主程序"
			}, s.Padding(0, 14))
		})
	})
}

func actionStatus(icon *ui.SVG, name string, value, status func() string) {
	statusIconBox(icon, status)
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
		ui.Text(name).Style(s.FontSize(12), s.TextColor(cOnSurfaceVariant))
		ui.Text(value).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(cOnSurface))
	})
}

// 让路径单独占一行，长目录可通过悬停和复制查看全文。
func (a *app) pathCard() {
	ui.Column().Style(s.Width(s.Fill), s.Padding(8, 16, 14, 16), s.Radius(24), s.Gap(4), s.Background(cPanel)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text("目标路径").Style(emphasizedTitle(17), s.TextColor(cOnSurface))
			mdBadge(func() string {
				if a.status.Get().AsarExists {
					return "核心文件已就绪"
				}
				return "未找到核心文件"
			}, func() string {
				if a.status.Get().AsarExists {
					return "ok"
				}
				return "err"
			}, false)
			ui.Box().Style(s.Grow(1))
			mdButton("text", "刷新检测", icRefresh, 18, func() { a.refreshStatus(true) }, a.isLoading, nil, "重新检测路径、备份和运行状态")
			mdButton("text", "清理缓存", icDeleteSweep, 18, a.executeCleanCache, a.isLoading, nil, "清理运行时临时缓存")
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Row().Style(
				s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8),
				s.Background(cSurfaceContainerLow), s.Radius(16), s.Padding(7, 8, 7, 14), s.Overflow(s.Clip),
				s.TextColor(cOnSurfaceVariant),
			).Children(func() {
				ui.Icon(icDescription).Style(s.Width(20), s.Height(20), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1), s.LineHeight(1.32)).Children(func() {
					ui.Text(a.pathFileName).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(cOnSurface), s.SingleLine(true))
					ui.Text(a.pathDirectory).Style(s.Font("monospace"), s.FontSize(12), s.SingleLine(true)).Tooltip(a.asarPath.Get)
				})
				noPath := func() bool { return a.asarPath.Get() == "" }
				iconButton(icContentCopy, 18, 36, "复制完整路径", a.copyPath, noPath, "复制完整路径")
				iconButton(icFolderOpen, 19, 36, "在文件资源管理器中打开", a.openContainingFolder, noPath, "在文件资源管理器中打开")
			})
			mdButton("outlined", "浏览", icFolderOpen, 18, a.browsePath, a.isLoading, nil, func() string { return "选择 " + a.coreFileName() + " 文件" }, s.Height(46), s.Radius(23))
		})
	})
}

// executionLog 构建运行日志面板。
func (a *app) executionLog() {
	ui.Column().Style(
		s.Width(s.Fill), s.Grow(1), s.MinHeight(160),
		s.Background(cTerminalBg),
		s.Radius(24), s.Overflow(s.Clip),
		s.Direction(s.Vertical),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(46), s.MinHeight(46), s.Padding(0, 16),
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Background(cPanel), s.BorderWidth(0, 0, 1, 0), s.BorderColor(cSurfaceContainer),
		).Children(func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text("运行日志").Style(emphasizedTitle(17), s.TextColor(cOnSurface))
				mdBadge(func() string { return fmt.Sprintf("%d 条", len(a.logs.Get())) }, "default", false,
					s.FontSize(11), s.Padding(2, 8))
			})
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
				iconButton(icContentCopy, 18, 36, "复制全部运行日志", a.copyLogs,
					func() bool { return len(a.logs.Get()) == 0 }, "复制全部运行日志")
				iconButton(icDelete, 18, 36, "清空运行日志", a.clearLogs,
					func() bool { return len(a.logs.Get()) == 0 }, "清空运行日志")
			})
		})

		ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Direction(s.Vertical)).Children(func() {
			ui.Show(func() bool { return len(a.logs.Get()) == 0 }, func() {
				ui.Column().Style(
					s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(10, 16),
				).Children(func() {
					ui.Column().Style(s.MaxWidth(420), s.Align(s.Center), s.Gap(10)).Children(func() {
						ui.Box().Style(
							s.Width(40), s.Height(34), s.Radius(17, 17, 7, 17),
							s.Background(cSurfaceContainer),
							s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
						).Children(func() {
							ui.Icon(icDescriptionF).Style(s.Width(20), s.Height(20), s.TextColor(cPrimary))
						})
						ui.Column().Style(s.Align(s.Center), s.Gap(3)).Children(func() {
							ui.Text("操作日志将在这里显示").Style(
								s.FontSize(13), s.FontWeight(s.Medium), s.LetterSpacing(0.1),
								s.LineHeight(18.0/13.0), s.TextColor(cOnSurface),
							)
							ui.Text("安装、还原或清理缓存后，可以查看完整执行步骤。").Style(
								s.FontSize(12), s.LineHeight(1.5), s.TextColor(cOnSurfaceVariant),
								s.TextAlign(s.Center),
							)
						})
					})
				})
			}, func() {
				ui.List(a.logs, func(item LogItem) int { return item.ID }, func(item LogItem, _ ui.ListRow) {
					logLine(item)
				}).FollowEnd().FollowAnimation(ui.Smooth).
					Style(s.Grow(1), s.Padding(10, 16)).
					RowStyle(s.Of(s.Padding(1, 0), s.Radius(0)))
			})
		})
	})
}

func logColor(typ string) s.Color {
	switch typ {
	case "divider":
		return cOnSurface
	case "success":
		return cTertiary
	case "info":
		return cPrimary
	case "warn":
		return cWarning
	case "error":
		return cError
	default:
		return cOnSurfaceVariant
	}
}

// logLine 构建单条日志文本行。
func logLine(item LogItem) {
	weight := s.Regular
	if item.Type == "success" || item.Type == "error" {
		weight = s.Semibold
	}
	ui.RichText(func() {
		ui.Text("["+item.Time+"]").Style(s.TextColor(cOnSurfaceVariant), s.FontWeight(s.Medium))
		ui.Text(" " + item.Text)
	}).Style(
		s.Font("monospace"), s.FontSize(12), s.LineHeight(1.65),
		s.TextColor(logColor(item.Type)), s.FontWeight(weight),
		s.BreakAll(true),
		ui.Animate(logTransition),
		s.Enter(s.Opacity(0), s.Translate(0, 4)),
	)
}
