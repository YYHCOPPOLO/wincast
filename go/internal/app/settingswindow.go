package app

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/YYHCOPPOLO/wincast/go/internal/brand"
	"github.com/YYHCOPPOLO/wincast/go/internal/domain"
	"github.com/YYHCOPPOLO/wincast/go/internal/domain/emoji"
	"github.com/YYHCOPPOLO/wincast/go/internal/domain/systemaction"
	"github.com/YYHCOPPOLO/wincast/go/internal/domain/systemsettings"
	"github.com/YYHCOPPOLO/wincast/go/internal/features/settings"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/components"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/editors"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const projectURL = "https://github.com/YYHCOPPOLO/wincast"
const supportCheckoutURL = projectURL

// settingsView is the settings window workspace: a searchable icon sidebar with
// the original four sections and nineteen pages, and a centered reading column.
func (c *controller) settingsView(ctx *ui.Context) {
	tokens := theme.ForContext(ctx)
	ctx.SetTheme(tokens.Theme())
	defer ctx.Root().Background(tokens.PageBackground(ctx.Vibrancy()))
	zh := c.language == "zh"

	ui.Row(ctx).Fill().AlignItems(ui.Stretch).Children(func() {
		// Left sidebar with real-time search + 19 iconized tabs.
		ui.Column(ctx).
			Width(theme.SettingsSidebar).
			FillHeight().
			Background(tokens.Card2).
			BorderWidth(0, 1, 0, 0).
			BorderColor(tokens.Line2).
			Children(func() {
				// Top sidebar search input.
				ui.Row(ctx).FillWidth().Padding(theme.SpaceXL, theme.SpaceLG, theme.SpaceMD, theme.SpaceLG).Children(func() {
					ui.Row(ctx).
						FillWidth().
						Height(theme.SettingsControlHeight).
						Padding(0, theme.SpaceMD).
						Gap(theme.SpaceSM).
						AlignItems(ui.Center).
						Radius(theme.BarControlRadius).
						Background(tokens.ControlSurface).
						Border(1, tokens.CardStroke).
						Children(func() {
							ui.Icon(ctx, icons.Glyph("search")).Size(13, 13).TextColor(tokens.TextTertiary)
							ui.TextInputBase(ctx, &c.settingsSidebarQuery).
								Grow(1).
								FontSize(theme.TrailingFont).
								Placeholder(c.text("搜索设置…", "Search settings…")).
								Label(c.text("搜索设置", "Search settings"))
							if c.settingsSidebarQuery != "" {
								clr := ui.ButtonBase(ctx).Size(16, 16).Center().Radius(4).Cursor(ui.CursorPointer).
									Tooltip(c.text("清除搜索", "Clear search")).Label(c.text("清除", "Clear"))
								clr.Children(func() {
									ui.Icon(ctx, icons.Glyph("x")).Size(10, 10).TextColor(tokens.TextTertiary)
								})
								if clr.Clicked() {
									c.settingsSidebarQuery = ""
								}
							}
						})
				})

				if strings.TrimSpace(c.settingsSidebarQuery) != "" {
					c.renderSidebarSearchResults(ctx, tokens, zh)
				} else {
					selected := c.settingsTab.ID()
					sidebar := components.Sidebar(ctx, tokens, &selected, func() {
						for _, section := range settings.AllSections() {
							ui.SidebarSection(ctx, section.Title(zh), nil, func() {
								for _, tab := range section.Tabs() {
									ui.SidebarItem(ctx, tab.ID(), icons.ForSettingsTab(tab.ID()), tab.Title(zh))
								}
							})
						}
					}).Grow(1).FillWidth()
					if sidebar.Changed() {
						if tab, ok := settings.TabFromID(selected); ok {
							c.selectSettingsTab(tab)
						}
					}
				}
			})

		// Right detail pane: centered optimal reading column + floating status badge.
		ui.Scroll(ctx).Grow(1).TrackScroll(&c.settingsScroll).Children(func() {
			ui.Column(ctx).FillWidth().AlignItems(ui.Center).Padding(24, 28).Children(func() {
				ui.Column(ctx).FillWidth().MaxWidth(theme.SettingsMaxContentWidth).Gap(18).Children(func() {
					ui.Row(ctx).FillWidth().Gap(theme.SpaceXL).AlignItems(ui.Start).Children(func() {
						ui.Column(ctx).Grow(1).Children(func() {
							components.SettingsPageHeader(ctx, tokens, c.settingsTab.Title(zh), c.settingsTab.Subtitle(zh))
						})
						if c.settingsStatus != "" {
							ui.Row(ctx).
								Padding(theme.SpaceXS, theme.SpaceLG).
								Gap(theme.SpaceSM).
								AlignItems(ui.Center).
								Radius(theme.BarButtonHeight / 2).
								Background(tokens.ControlSurface).
								Border(1, tokens.CardStroke).
								Role(ui.RoleStatus).
								Children(func() {
									ui.Box(ctx).Size(6, 6).Radius(3).Background(tokens.Success)
									ui.Text(ctx, c.settingsStatus).FontSize(theme.CaptionFont).FontWeight(500).
										TextColor(tokens.TextSecondary).SingleLine()
								})
						}
					})
					c.settingsPage(ctx, tokens, zh)
				})
			})
		})
	})
}

func (c *controller) selectSettingsTab(tab settings.Tab) {
	c.cancelCommandShortcutRecording()
	c.settingsTab = tab
	c.settingsScroll = ui.ScrollState{}
	c.settingsStatus = ""
	c.updateSettingsTitle()
}

func (c *controller) renderSidebarSearchResults(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	hits := settings.Search(c.settingsSidebarQuery, zh)
	ui.Scroll(ctx).Grow(1).FillWidth().Children(func() {
		ui.Column(ctx).FillWidth().Padding(theme.SpaceXS, theme.SpaceMD, theme.SpaceXL, theme.SpaceMD).Gap(2).Children(func() {
			if len(hits) == 0 {
				ui.Row(ctx).FillWidth().Padding(theme.SpaceXXL, theme.SpaceMD).Center().Children(func() {
					ui.Text(ctx, c.text("没有匹配的设置", "No matching settings")).
						FontSize(theme.TrailingFont).TextColor(tokens.TextTertiary)
				})
				return
			}
			for _, hit := range hits {
				h := hit
				active := c.settingsTab == h.Tab
				row := ui.Row(ctx).FillWidth().Padding(theme.SpaceSM, theme.SpaceMD).Gap(theme.SpaceMD).
					AlignItems(ui.Center).Radius(theme.BarControlRadius).Cursor(ui.CursorPointer)
				bg := ui.Transparent
				if active {
					bg = tokens.Selection
				} else if row.Hovered() {
					bg = tokens.RowHover
				}
				row.Background(row.AnimateColor("sb-hit", bg, theme.HoverAnim())).Children(func() {
					ui.Icon(ctx, icons.ForSettingsTab(h.Tab.ID())).Size(14, 14).TextColor(tokens.TextSecondary)
					ui.Column(ctx).Grow(1).Gap(1).Children(func() {
						ui.Text(ctx, h.Title).FontSize(theme.TrailingFont).FontWeight(500).TextColor(tokens.Text).SingleLine()
						if h.Breadcrumb != "" {
							ui.Text(ctx, h.Breadcrumb).FontSize(theme.KeyCapFont).TextColor(tokens.TextTertiary).SingleLine()
						}
					})
				})
				if row.Clicked() {
					c.selectSettingsTab(h.Tab)
				}
			}
		})
	})
}

func (c *controller) settingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	switch c.settingsTab {
	case settings.General:
		c.generalSettingsPage(ctx, tokens, zh)
	case settings.Applications:
		c.applicationsPage(ctx, tokens, zh)
	case settings.SystemSettings:
		c.systemSettingsPage(ctx, tokens, zh)
	case settings.SystemActions:
		c.systemActionsPage(ctx, tokens, zh)
	case settings.Commands:
		c.commandsPage(ctx, tokens, zh)
	case settings.Quicklinks:
		c.quicklinksPage(ctx, tokens, zh)
	case settings.AI:
		c.aiSettingsPage(ctx, tokens, zh)
	case settings.QuickActions:
		c.quickActionsSettingsPage(ctx, tokens, zh)
	case settings.FileSearch:
		c.fileSearchSettingsPage(ctx, tokens, zh)
	case settings.Notes:
		c.notesSettingsPage(ctx, tokens, zh)
	case settings.Snippets:
		c.snippetsPage(ctx, tokens, zh)
	case settings.WindowManagement:
		c.windowSettingsPage(ctx, tokens, zh)
	case settings.Clipboard:
		c.clipboardSettingsPage(ctx, tokens, zh)
	case settings.Emoji:
		c.emojiSettingsPage(ctx, tokens, zh)
	case settings.Calendar:
		c.calendarSettingsPage(ctx, tokens, zh)
	case settings.Extensions:
		c.extensionsSettingsPage(ctx, tokens, zh)
	case settings.Permissions:
		c.permissionsSettingsPage(ctx, tokens, zh)
	case settings.Backup:
		c.renderBackup(ctx, tokens, zh)
	case settings.About:
		c.aboutSettingsPage(ctx, tokens, zh)
	}
}

func (c *controller) generalSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	const mainHotkeyRecordID = "main-launcher"
	components.SettingsCard(ctx, tokens, c.text("全局快捷键", "Global Shortcuts"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("呼出命令面板", "Wincast Hotkey"),
			Subtitle: c.text("在任意应用中按下此组合键以呼出或隐藏启动器", "Summon or hide the palette from any app"),
			Icon:     icons.Glyph("keyboard"),
			IconTint: tokens.Accent,
		}, func() {
			components.ShortcutRecorder(ctx, tokens, components.ShortcutRecorderOptions{
				Key:           mainHotkeyRecordID,
				Value:         c.hotkey,
				Recording:     c.commandShortcutRecording == mainHotkeyRecordID,
				Placeholder:   c.text("点击录制", "Record"),
				RecordingHint: c.text("按下组合键…", "Type chord…"),
				ClearTooltip:  c.text("恢复默认热键", "Reset shortcut"),
				OnStart: func() {
					c.beginCommandShortcutRecording(mainHotkeyRecordID)
				},
				OnCancel: func() {
					c.cancelCommandShortcutRecording()
				},
				OnCapture: func(accel string) {
					c.setHotkey(accel)
					c.hotkeyDraft = c.hotkey
					c.endCommandShortcutRecording()
				},
			})
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("双击修饰键呼出", "Double-tap modifier"),
			Subtitle: c.text("快速双击指定修饰键也可切换命令面板", "Quickly tap a modifier key twice to toggle the palette"),
		}, func() {
			selected := doubleTapIndex(c.doubleTap)
			ui.Segmented(ctx, &selected, c.text("无", "None"), "Ctrl", "Alt", "Shift").Width(240)
			if value := doubleTapValue(selected); value != c.doubleTap {
				c.setDoubleTap(value)
			}
		})
	})

	components.SettingsCard(ctx, tokens, c.text("外观与窗口", "Appearance & Window"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("外观主题", "Appearance"),
			Subtitle: c.text("跟随 Windows 系统深浅色，或固定为浅色/深色", "Follow Windows appearance or lock light / dark"),
		}, func() {
			selected := appearanceIndex(c.appearance)
			ui.Segmented(ctx, &selected,
				c.text("跟随系统", "System"), c.text("浅色", "Light"), c.text("深色", "Dark")).Width(220)
			if value := appearanceValue(selected); value != c.appearance {
				c.setAppearance(value)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("毛玻璃背景", "Glass background"),
			Subtitle: c.text("启用 Windows 半透明亚克力背景；关闭时采用高质感纯色表面", "Use Windows translucent Acrylic surfaces; solid fallback when off"),
		}, func() {
			enabled := c.glassBackground
			ui.Switch(ctx, &enabled).Label(c.text("毛玻璃背景", "Glass background"))
			if enabled != c.glassBackground {
				c.setGlassBackground(enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("界面语言", "Language"),
			Subtitle: c.text("切换菜单、提示与设置界面的显示语言", "Switch display language for UI labels and settings"),
		}, func() {
			selected := 0
			if c.language == "en" {
				selected = 1
			}
			ui.Segmented(ctx, &selected, "中文", "English").Width(160)
			language := "zh"
			if selected == 1 {
				language = "en"
			}
			if language != c.language {
				c.setLanguage(language)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("紧凑模式", "Compact mode"),
			Subtitle: c.text("默认仅展示搜索栏，按 ↓ 或 Ctrl+E 展开列表", "Show only the search bar initially; press ↓ or Ctrl+E to expand"),
		}, func() {
			enabled := c.compactMode
			ui.Switch(ctx, &enabled).Label(c.text("紧凑模式", "Compact mode"))
			if enabled != c.compactMode {
				c.setCompact(enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("紧凑模式显示收藏栏", "Show favorites in compact mode"),
			Subtitle: c.text("在紧凑搜索框下方展示前 5 个收藏应用芯片", "Pin up to 5 favorite app chips below the compact bar"),
			Disabled: !c.compactMode,
		}, func() {
			enabled := c.showFavoritesInCompact
			ui.Switch(ctx, &enabled).Label(c.text("紧凑模式显示收藏", "Show favorites in compact mode"))
			if enabled != c.showFavoritesInCompact {
				c.setShowFavoritesInCompact(enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("跟随鼠标所在屏幕", "Follow the pointer"),
			Subtitle: c.text("多显示器环境下始终在光标所在屏幕打开命令面板", "Open the palette on the display currently holding the cursor"),
		}, func() {
			enabled := c.openOnCursorScreen
			ui.Switch(ctx, &enabled).Label(c.text("跟随指针", "Follow pointer"))
			if enabled != c.openOnCursorScreen {
				c.setOpenOnCursorScreen(enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("允许拖动面板位置", "Drag to reposition"),
			Subtitle: c.text("拖动搜索栏上方细条以自由调整面板位置", "Drag the top strip above the search field to reposition the panel"),
		}, func() {
			enabled := c.paletteDraggable
			ui.Switch(ctx, &enabled).Label(c.text("拖动以重新放置", "Drag to reposition"))
			if enabled != c.paletteDraggable {
				c.setPaletteDraggable(enabled)
			}
		})
	})

	components.SettingsCard(ctx, tokens, c.text("搜索与行为", "Search & Behavior"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("自动返回根搜索", "Pop to Root Search"),
			Subtitle: c.text("面板隐藏后多久自动重置回主启动器界面", "How soon a hidden palette resets back to root search"),
		}, func() {
			ui.MenuButton(ctx, c.popToRootLabel(), func(m *ui.Menu) {
				for _, preset := range popToRootPresets {
					if m.Item(c.popToRootChoiceLabel(preset)).Checked(c.popToRootTimeout == preset).Chosen() {
						c.setPopToRoot(preset)
					}
				}
			})
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("自定义应用目录", "Additional app directories"),
			Subtitle: c.text("多个目录使用分号 (;) 分隔，应用后立即重新扫描", "Semicolon-separated paths scanned in addition to Start Menu"),
		}, func() {
			ui.TextInput(ctx, &c.customDirsDraft).Width(210).
				Label(c.text("自定义应用目录", "Additional app directories"))
			if ui.Button(ctx, c.text("应用", "Apply")).Clicked() {
				c.setCustomDirectories(c.customDirsDraft)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("学习排序记录", "Learned ranking"),
			Subtitle: c.text("清空启动器基于使用频率积累的个性化排序", "Clear frequency-based search ranking history"),
		}, func() {
			button := ui.Button(ctx, c.text("重置…", "Reset…"))
			if c.launcherPrefs != nil && c.launcherPrefs.RankingEmpty() {
				button.Disabled(true)
			}
			if button.Clicked() {
				c.confirmResetRanking()
			}
		})
	})

	components.SettingsCard(ctx, tokens, c.text("系统集成", "System"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("开机自动启动", "Launch at login"),
			Subtitle: c.text("登录 Windows 桌面后在后台静默启动 Wincast", "Start Wincast hidden in the background at Windows sign-in"),
		}, func() {
			enabled := c.launchAtLogin
			ui.Switch(ctx, &enabled).Label(c.text("登录时启动", "Launch at login"))
			if enabled != c.launchAtLogin {
				c.setLaunchAtLogin(enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("显示系统托盘图标", "Show in system tray"),
			Subtitle: c.text("隐藏托盘图标后，所有全局快捷键依然正常生效", "Shortcuts continue working even when the tray icon is hidden"),
		}, func() {
			enabled := c.showInTray
			ui.Switch(ctx, &enabled).Label(c.text("在托盘显示图标", "Show in tray"))
			if enabled != c.showInTray {
				c.setShowInTray(enabled)
			}
		})
	})
}

func (c *controller) confirmResetRanking() {
	if c.settingsConfirmRanking {
		return
	}
	c.settingsConfirmRanking = true
	options := mygo.MessageOptions{
		Parent: c.settings, Type: mygo.MessageQuestion,
		Title:        c.text("重置学习排序？", "Reset learned launcher ranking?"),
		Message:      c.text("Wincast 会重新学习你偏好的结果。", "Wincast will relearn your preferred results."),
		Buttons:      []string{c.text("取消", "Cancel"), c.text("重置排序", "Reset Ranking")},
		CancelButton: 0, DefaultButton: 0,
	}
	c.workers.Add(1)
	go func() {
		defer c.workers.Done()
		result, err := mygo.Dialog.Message(options)
		if c.ctx.Err() != nil {
			return
		}
		c.updateUI(func() {
			c.settingsConfirmRanking = false
			if c.closing {
				return
			}
			if err == nil && result.Button == 1 {
				c.resetLearnedRanking()
			}
		})
	}()
}

func (c *controller) settingsApplications() []domain.Application {
	apps := c.catalog
	if query := strings.TrimSpace(c.settingsFilter); query != "" {
		apps = domain.Filter(apps, query)
	}
	if len(apps) > 80 {
		apps = apps[:80]
	}
	return apps
}

func (c *controller) applicationsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("显示设置", "Visibility"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("在启动器中显示应用程序", "Show applications in launcher"),
			Subtitle: c.text("关闭后主启动器将不再列出已安装的桌面应用", "Include indexed desktop applications in root search"),
			Icon:     icons.Glyph("apps"),
		}, func() {
			enabled := c.applicationsShowInLauncher
			ui.Switch(ctx, &enabled).Label(c.text("启动器显示", "Show in launcher"))
			if enabled != c.applicationsShowInLauncher {
				c.setApplicationsVisible(enabled)
			}
		})
	})

	apps := c.settingsApplications()
	components.SettingsCard(ctx, tokens, fmt.Sprintf(c.text("已索引应用 (%d)", "Indexed Applications (%d)"), len(c.catalog)), func() {
		ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
			ui.Icon(ctx, icons.Glyph("search")).Size(14, 14).TextColor(tokens.TextTertiary)
			ui.TextInputBase(ctx, &c.settingsFilter).Grow(1).FontSize(theme.RowFont).
				Label(c.text("筛选应用", "Filter applications")).
				Placeholder(c.text("输入应用名称快速筛选…", "Filter applications by name…"))
		})
		if len(apps) == 0 {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceXXL, 16).Center().Children(func() {
				ui.Text(ctx, c.text("没有匹配的应用", "No matching applications")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextTertiary)
			})
			return
		}
		for _, application := range apps {
			c.settingsEntryRow(ctx, tokens, application, zh)
		}
	})
}

func (c *controller) systemSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("显示设置", "Visibility"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("在启动器中显示系统设置", "Show Windows Settings in launcher"),
			Subtitle: c.text("允许通过命令面板直接打开各 Windows 设置页面", "Make Windows Settings panes searchable from the palette"),
			Icon:     icons.Glyph("sliders"),
		}, func() {
			enabled := c.systemSettingsShowInLauncher
			ui.Switch(ctx, &enabled).Label(c.text("启动器显示", "Show in launcher"))
			if enabled != c.systemSettingsShowInLauncher {
				c.setSystemSettingsVisible(enabled)
			}
		})
	})

	components.SettingsCard(ctx, tokens, c.text("可用系统设置项", "Settings Entries"), func() {
		for _, pane := range systemsettings.All {
			application := domain.Application{ID: pane.ID, Name: pane.Name, Path: pane.URI, Kind: domain.KindSystemSettings}
			c.settingsEntryRow(ctx, tokens, application, zh)
		}
	})
}

func (c *controller) systemActionsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("显示设置", "Visibility"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("在启动器中显示系统操作", "Show System Actions in launcher"),
			Subtitle: c.text("允许搜索并执行锁屏、音量、清空回收站等系统操作", "Make power, volume, and desktop actions searchable"),
			Icon:     icons.Glyph("bolt"),
		}, func() {
			enabled := c.systemActionsShowInLauncher
			ui.Switch(ctx, &enabled).Label(c.text("启动器显示", "Show in launcher"))
			if enabled != c.systemActionsShowInLauncher {
				c.setSystemActionsVisible(enabled)
			}
		})
	})

	components.SettingsCard(ctx, tokens, c.text("可用系统操作", "Available Actions"), func() {
		for _, id := range systemaction.All {
			application := domain.Application{ID: id.EntryID(), Name: id.Name(zh), Kind: domain.KindSystemAction}
			c.settingsEntryRow(ctx, tokens, application, zh)
		}
	})
}

// settingsEntryRow renders one refined entry row shared by Applications,
// System Settings, and System Actions: real icon, hover highlight, star toggle,
// eye visibility toggle, and compact alias editor.
func (c *controller) settingsEntryRow(ctx *ui.Context, tokens theme.Tokens, application domain.Application, zh bool) {
	entry := application
	isFav := c.launcherPrefs.IsFavorite(entry.ID)
	hidden := c.launcherPrefs.IsHidden(entry.ID)
	alias := strings.TrimSpace(c.launcherPrefs.Alias(entry.ID))

	ui.Column(ctx).FillWidth().Children(func() {
		row := ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Gap(theme.SpaceLG).AlignItems(ui.Center)
		bg := ui.Transparent
		if row.Hovered() {
			bg = tokens.RowHover
		}
		row.Background(row.AnimateColor("se-row", bg, theme.HoverAnim())).Children(func() {
			// Real vector or shell icon in a fixed 24x24 slot.
			ui.Row(ctx).Size(theme.RowIcon, theme.RowIcon).Center().Role(ui.RoleNone).Children(func() {
				if vec := icons.ForEntry(entry); vec != nil {
					ui.Image(ctx, vec).Size(theme.RowIcon, theme.RowIcon).Fit(ui.Contain)
				} else if bmp := c.icon(entry); bmp != nil {
					ui.Image(ctx, bmp).Size(theme.RowIcon, theme.RowIcon).Fit(ui.Contain)
				} else {
					ui.Box(ctx).Size(theme.RowIcon, theme.RowIcon).Radius(theme.ThumbnailRadius).Background(tokens.IconPlaceholder)
				}
			})

			ui.Column(ctx).Grow(1).Gap(1).Children(func() {
				ui.Row(ctx).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
					nameColor := tokens.Text
					if hidden {
						nameColor = tokens.TextTertiary
					}
					ui.Text(ctx, entry.Name).FontSize(theme.RowFont).FontWeight(500).TextColor(nameColor).SingleLine()
					if alias != "" {
						ui.Row(ctx).Padding(1, theme.SpaceSM).Radius(theme.KeyCapRadius).Background(tokens.AccentSoft).Children(func() {
							ui.Text(ctx, alias).FontSize(theme.KeyCapFont).FontWeight(500).TextColor(tokens.PrimaryAction).SingleLine()
						})
					}
				})
				subtitle := entry.Path
				if entry.Kind == domain.KindSystemSettings || entry.Kind == domain.KindSystemAction {
					subtitle = c.text("内置系统条目", "Built-in system entry")
				}
				if subtitle == "" {
					subtitle = entry.ID
				}
				ui.Text(ctx, subtitle).FontSize(theme.CaptionFont).TextColor(tokens.TextTertiary).SingleLine()
			})

			// Compact action cluster: Favorite star, Visibility eye, Alias pencil.
			favTip := c.text("收藏", "Add to favorites")
			favGlyph := icons.Glyph("star")
			favTint := tokens.TextTertiary
			if isFav {
				favTip = c.text("取消收藏", "Remove favorite")
				favGlyph = icons.Glyph("star-filled")
				favTint = tokens.Amber
			}
			if components.BarButton(ctx, tokens, components.BarButtonOptions{
				Chrome:   components.BarButtonRounded,
				Compact:  true,
				Selected: isFav,
				Tooltip:  favTip,
				Label:    favTip,
			}, func() {
				ui.Icon(ctx, favGlyph).Size(14, 14).TextColor(favTint)
			}).Clicked() {
				c.toggleEntryFavorite(entry)
			}

			visTip := c.text("在启动器中隐藏", "Hide from launcher")
			visGlyph := icons.Glyph("eye")
			visTint := tokens.TextSecondary
			if hidden {
				visTip = c.text("恢复显示", "Show in launcher")
				visGlyph = icons.Glyph("eye-off")
				visTint = tokens.TextTertiary
			}
			if components.BarButton(ctx, tokens, components.BarButtonOptions{
				Chrome:  components.BarButtonRounded,
				Compact: true,
				Tooltip: visTip,
				Label:   visTip,
			}, func() {
				ui.Icon(ctx, visGlyph).Size(14, 14).TextColor(visTint)
			}).Clicked() {
				c.toggleEntryHidden(entry)
			}

			aliasTip := c.text("编辑别名", "Edit alias")
			if components.BarButton(ctx, tokens, components.BarButtonOptions{
				Chrome:   components.BarButtonRounded,
				Compact:  true,
				Selected: c.settingsAliasID == entry.ID,
				Tooltip:  aliasTip,
				Label:    aliasTip,
			}, func() {
				ui.Icon(ctx, icons.Glyph("edit")).Size(13, 13).TextColor(tokens.TextSecondary)
			}).Clicked() {
				if c.settingsAliasID == entry.ID {
					c.settingsAliasID = ""
					c.settingsAliasDraft = ""
				} else {
					c.settingsAliasID = entry.ID
					c.settingsAliasDraft = c.launcherPrefs.Alias(entry.ID)
				}
				c.refreshSettingsWindow()
			}
		})

		if c.settingsAliasID == entry.ID {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceSM, 16, theme.SpaceMD, 50).Gap(theme.SpaceMD).AlignItems(ui.Center).
				Background(tokens.Card2).Children(func() {
				ui.TextInput(ctx, &c.settingsAliasDraft).Grow(1).
					Placeholder(c.text("输入简短别名，留空清除…", "Type alias, or leave empty to clear…")).
					Label(c.text("别名", "Alias")).
					OnSubmit(func() { c.saveSettingsAlias(entry.ID, c.settingsAliasDraft) })
				if ui.PrimaryButton(ctx, c.text("保存", "Save")).Clicked() {
					c.saveSettingsAlias(entry.ID, c.settingsAliasDraft)
				}
				if ui.Button(ctx, c.text("取消", "Cancel")).Clicked() {
					c.settingsAliasID = ""
					c.settingsAliasDraft = ""
					c.refreshSettingsWindow()
				}
			})
		}
	})
}

func (c *controller) commandsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("功能开关", "Feature"), func() {
		c.workflowFeature(ctx, tokens, c.text("启用自定义命令", "Enable Custom Commands"),
			c.text("在启动器或通过全局热键直接运行命令行脚本", "Run custom shell commands from the palette or global shortcuts"),
			icons.Glyph("terminal"), c.featureCommands, func(enabled bool) {
				c.setFeature("commandsEnabled", enabled)
			})
		c.launcherVisibility(ctx, tokens, "commandsShowInLauncher", c.commandsShowInLauncher, !c.featureCommands)
	})

	if c.featureCommands {
		components.SettingsCard(ctx, tokens, c.text("自定义命令列表", "Saved Commands"), func() {
			if c.commands == nil || !c.commands.Available() {
				ui.Row(ctx).FillWidth().Padding(theme.SpaceXL, 16).Children(func() {
					ui.Text(ctx, c.text("命令库无法读取，原文件已保留", "The command library is unreadable; the file was kept")).
						FontSize(theme.TrailingFont).TextColor(tokens.Destructive)
				})
			} else {
				cmds := c.commands.Commands()
				if len(cmds) == 0 {
					ui.Row(ctx).FillWidth().Padding(theme.SpaceXXL, 16).Center().Children(func() {
						ui.Text(ctx, c.text("尚未添加自定义命令", "No custom commands yet")).
							FontSize(theme.TrailingFont).TextColor(tokens.TextTertiary)
					})
				}
				for _, command := range cmds {
					cmd := command
					c.workflowRow(ctx, tokens, icons.Glyph("terminal"), cmd.Name, cmd.Text, cmd.Hotkey, "", false, nil, func() {
						c.editCommand(cmd)
					}, func() {
						c.confirmWorkflowDelete(editors.Command, cmd.ID, cmd.Name)
					})
				}
			}
			ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Children(func() {
				if ui.PrimaryButton(ctx, c.text("新建命令", "New Command")).Clicked() {
					c.newCommand()
				}
			})
		})
	}

	c.builtinCommandsCard(ctx, tokens, "command:calculator-history", "command:settings")
	c.renderWorkflowEditor(ctx, tokens)
}

func (c *controller) quicklinksPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("功能开关", "Feature"), func() {
		c.workflowFeature(ctx, tokens, c.text("启用快捷链接", "Enable Quicklinks"),
			c.text("快速打开常用网页或路径，支持 {clipboard} 与参数占位符", "Open URLs or files quickly with dynamic placeholders"),
			icons.Glyph("link"), c.featureQuicklinks, func(enabled bool) {
				c.setFeature("quicklinksEnabled", enabled)
			})
		c.launcherVisibility(ctx, tokens, "quicklinksShowInLauncher", c.quicklinksShowInLauncher, !c.featureQuicklinks)
	})

	if c.featureQuicklinks {
		components.SettingsCard(ctx, tokens, c.text("快捷链接列表", "Saved Quicklinks"), func() {
			if c.quicklinks == nil || !c.quicklinks.Available() {
				ui.Row(ctx).FillWidth().Padding(theme.SpaceXL, 16).Children(func() {
					ui.Text(ctx, c.text("快捷链接库无法读取，原文件已保留", "The quicklink library is unreadable; the file was kept")).
						FontSize(theme.TrailingFont).TextColor(tokens.Destructive)
				})
			} else {
				links := c.quicklinks.Links()
				if len(links) == 0 {
					ui.Row(ctx).FillWidth().Padding(theme.SpaceXXL, 16).Center().Children(func() {
						ui.Text(ctx, c.text("尚未添加快捷链接", "No quicklinks yet")).
							FontSize(theme.TrailingFont).TextColor(tokens.TextTertiary)
					})
				}
				for _, link := range links {
					l := link
					pinTip := c.text("置顶", "Pin")
					if l.Pinned {
						pinTip = c.text("取消置顶", "Unpin")
					}
					c.workflowRow(ctx, tokens, icons.Glyph("link"), l.Name, l.Destination, l.Hotkey, pinTip, l.Pinned, func() {
						c.toggleQuicklinkPin(l)
					}, func() {
						c.editQuicklink(l)
					}, func() {
						c.confirmWorkflowDelete(editors.Quicklink, l.ID, l.Name)
					})
				}
			}
			ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Children(func() {
				if ui.PrimaryButton(ctx, c.text("新建快捷链接", "New Quicklink")).Clicked() {
					c.newQuicklink()
				}
			})
		})
	}
	c.renderWorkflowEditor(ctx, tokens)
}

func (c *controller) snippetsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("功能开关", "Feature"), func() {
		c.workflowFeature(ctx, tokens, c.text("启用文本片段", "Enable Snippets"),
			c.text("监听关键词并自动展开模板文本；仅本机生效，不保存按键记录", "Expand typed keywords locally in any app; no key log is kept"),
			icons.Glyph("snippet"), c.featureSnippets, func(enabled bool) {
				c.setSnippetFeature(enabled)
			})
		c.launcherVisibility(ctx, tokens, "snippetsShowInLauncher", c.snippetsShowInLauncher, !c.featureSnippets)
	})

	if c.featureSnippets {
		if c.snippetError != "" || len(c.snippetSnapshot.Issues) > 0 {
			components.SettingsCard(ctx, tokens, c.text("诊断提示", "Issues"), func() {
				if c.snippetError != "" {
					ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Children(func() {
						ui.Text(ctx, c.snippetError).FontSize(theme.TrailingFont).TextColor(tokens.Destructive)
					})
				}
				for _, issue := range c.snippetSnapshot.Issues {
					ui.Row(ctx).FillWidth().Padding(theme.SpaceSM, 16).Children(func() {
						ui.Text(ctx, c.text("片段格式错误：", "Malformed snippet: ")+issue.Path+" · "+issue.Message).
							FontSize(theme.CaptionFont).TextColor(tokens.Destructive)
					})
				}
			})
		}

		components.SettingsCard(ctx, tokens, c.text("片段列表", "Saved Snippets"), func() {
			if len(c.snippetSnapshot.Records) == 0 {
				ui.Row(ctx).FillWidth().Padding(theme.SpaceXXL, 16).Center().Children(func() {
					ui.Text(ctx, c.text("尚未创建文本片段", "No snippets yet")).
						FontSize(theme.TrailingFont).TextColor(tokens.TextTertiary)
				})
			}
			for _, record := range c.snippetSnapshot.Records {
				rec := record
				subtitle := strings.TrimSpace(rec.Keyword)
				if subtitle == "" {
					subtitle = c.text("无自动展开关键词", "No keyword")
				}
				if !rec.Enabled {
					subtitle += c.text(" · 已停用", " · Disabled")
				}
				c.workflowRow(ctx, tokens, icons.Glyph("snippet"), rec.Name, subtitle, c.snippetHotkey(rec.ID), "", false, nil, func() {
					c.editSnippet(rec)
				}, func() {
					c.confirmWorkflowDelete(editors.Snippet, rec.ID, rec.Name)
				})
			}
			ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
				if ui.PrimaryButton(ctx, c.text("新建片段", "New Snippet")).Clicked() {
					c.newSnippet()
				}
				if ui.Button(ctx, c.text("打开片段目录", "Open Snippets Folder")).Clicked() {
					if err := openExternalURL(c.snippets.Directory()); err != nil {
						c.settingsStatus = c.text("无法打开片段目录", "Could not open the snippets folder")
					}
				}
			})
		})
	}
	c.renderWorkflowEditor(ctx, tokens)
}

func (c *controller) renderWorkflowEditor(ctx *ui.Context, tokens theme.Tokens) {
	if c.formModel != nil && c.formModel.Open {
		c.renderWorkflowForm(ctx, tokens)
	}
}

func (c *controller) notesSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("功能设置", "Notes"), func() {
		c.workflowFeature(ctx, tokens, c.text("启用浮动笔记", "Enable Notes"),
			c.text("随手记录 Markdown 笔记并自动保存为本地文件", "Capture Markdown notes in a floating panel with autosave"),
			icons.Glyph("note"), c.featureNotes, func(enabled bool) {
				c.setFeature("notesEnabled", enabled)
			})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("管理笔记", "Manage notes"),
			Subtitle: c.text("打开浮动笔记窗口或直接浏览本地 Markdown 文件夹", "Open the floating window or reveal notes on disk"),
			Disabled: !c.featureNotes,
		}, func() {
			if ui.Button(ctx, c.text("打开笔记", "Open Notes")).Clicked() {
				c.openEditor()
			}
			if ui.Button(ctx, c.text("笔记目录", "Notes Folder")).Clicked() {
				c.openNotesFolder()
			}
		})
	})
	if c.featureNotes {
		c.builtinCommandsCard(ctx, tokens, "command:show-notes")
	}
}

func (c *controller) fileSearchSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("搜索范围", "Search Scope"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("启用文件搜索", "Enable File Search"),
			Subtitle: c.text("在命令面板中快速搜索本地文件与文件夹", "Search files and folders directly from the palette"),
			Icon:     icons.Glyph("file-search"),
		}, func() {
			enabled := c.featureFileSearch
			ui.Switch(ctx, &enabled).Label(c.text("启用", "Enable"))
			if enabled != c.featureFileSearch {
				c.setFeature("fileSearchEnabled", enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("搜索目录", "Search scopes"),
			Subtitle: c.text("填写目录路径或 ~，多项用分号 (;) 分隔", "Directories or ~, separated by semicolons"),
			Disabled: !c.featureFileSearch,
		}, func() {
			ui.TextInput(ctx, &c.fileSearchScopesDraft).Width(220).
				Label(c.text("搜索范围", "Search scopes"))
			if ui.Button(ctx, c.text("应用", "Apply")).Clicked() {
				c.applyFileSearchScopes()
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("忽略规则", "Ignore patterns"),
			Subtitle: c.text("忽略特定目录名或通配符，用分号 (;) 分隔", "Folder names or globs to skip, separated by semicolons"),
			Disabled: !c.featureFileSearch,
		}, func() {
			ui.TextInput(ctx, &c.fileSearchIgnoresDraft).Width(220).
				Label(c.text("忽略规则", "Ignore patterns"))
			if ui.Button(ctx, c.text("应用", "Apply")).Clicked() {
				c.applyFileSearchIgnores()
			}
		})
	})
	if c.featureFileSearch {
		c.builtinCommandsCard(ctx, tokens, "command:search-files")
	}
}

func (c *controller) windowSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("窗口分屏", "Window Management"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("启用窗口管理", "Enable Window Management"),
			Subtitle: c.text("移动、居中、分屏及跨显示器切换当前前台窗口", "Move, tile, and resize the frontmost window"),
			Icon:     icons.Glyph("window"),
		}, func() {
			enabled := c.featureWindowManagement
			ui.Switch(ctx, &enabled).Label(c.text("启用", "Enable"))
			if enabled != c.featureWindowManagement {
				c.setFeature("windowManagementEnabled", enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("在启动器中显示", "Show in launcher"),
			Subtitle: c.text("允许通过主搜索框直接搜索并执行窗口分屏命令", "Make window management commands searchable in root search"),
			Disabled: !c.featureWindowManagement,
		}, func() {
			enabled := c.windowShowInLauncher
			ui.Switch(ctx, &enabled).Label(c.text("启动器显示", "Show in launcher"))
			if enabled != c.windowShowInLauncher {
				c.setFeature("windowManagementShowInLauncher", enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("重复命令轮换比例", "Cycle fractions on repeat"),
			Subtitle: c.text("连续执行左半屏/右半屏时在 1/2、2/3、1/3 间循环", "Cycle half-screen widths when repeating the same command"),
			Disabled: !c.featureWindowManagement,
		}, func() {
			enabled := c.windowCycle
			ui.Switch(ctx, &enabled).Label(c.text("循环半屏", "Cycle halves"))
			if enabled != c.windowCycle {
				c.setFeature("windowManagementCycleOnRepeat", enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("窗口外边距", "Window gap"),
			Subtitle: c.text("分屏窗口与屏幕边缘及相邻窗口间的留白间距", "Spacing around tiled windows in DIPs"),
			Disabled: !c.featureWindowManagement,
		}, func() {
			ui.MenuButton(ctx, fmt.Sprintf("%d DIP", c.windowGap), func(m *ui.Menu) {
				for _, gap := range windowGapPresets {
					if m.Item(fmt.Sprintf("%d DIP", gap)).Checked(c.windowGap == gap).Chosen() {
						c.setWindowGap(gap)
					}
				}
			})
		})
	})
}

// builtinCommandsCard renders a dedicated SettingsCard for built-in feature
// commands using the unified ShortcutRecorder.
func (c *controller) builtinCommandsCard(ctx *ui.Context, tokens theme.Tokens, ids ...string) {
	if len(ids) == 0 {
		return
	}
	components.SettingsCard(ctx, tokens, c.text("命令快捷键", "Command Shortcuts"), func() {
		c.builtinCommandRows(ctx, tokens, ids...)
	})
}

func (c *controller) builtinCommandRows(ctx *ui.Context, tokens theme.Tokens, ids ...string) {
	for _, id := range ids {
		command, ok := builtinCommandByID(id)
		if !ok {
			continue
		}
		cmd := command
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text(cmd.zh, cmd.en),
			Subtitle: c.text("全局快捷键，可在任意应用中直接触发", "Global shortcut reachable from any application"),
		}, func() {
			c.commandShortcutRecorder(ctx, tokens, cmd.id)
		})
	}
}

func (c *controller) commandShortcutRecorder(ctx *ui.Context, tokens theme.Tokens, id string) {
	components.ShortcutRecorder(ctx, tokens, components.ShortcutRecorderOptions{
		Key:           id,
		Value:         c.commandHotkey(id),
		Recording:     c.commandShortcutRecording == id,
		Placeholder:   c.text("设置快捷键", "Record shortcut"),
		RecordingHint: c.text("按下组合键…", "Type chord…"),
		ClearTooltip:  c.text("清除快捷键", "Clear shortcut"),
		OnStart:       func() { c.beginCommandShortcutRecording(id) },
		OnCancel:      func() { c.cancelCommandShortcutRecording() },
		OnCapture:     func(accel string) { c.setCommandHotkey(id, accel) },
		OnClear:       func() { c.setCommandHotkey(id, "") },
	})
}

func (c *controller) clipboardSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	enabled := c.clipboardEnabled.Load()
	components.SettingsCard(ctx, tokens, c.text("历史记录", "History"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("启用剪贴板监听", "Clipboard history"),
			Subtitle: c.text("自动在本地保存复制过的文本、链接与图片", "Automatically store copied text, links, and images locally"),
			Icon:     icons.Glyph("clipboard"),
		}, func() {
			val := enabled
			ui.Switch(ctx, &val).Label(c.text("剪贴板监听", "Clipboard monitor"))
			if val != enabled {
				c.setFeature("clipboardMonitorEnabled", val)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("历史保留周期", "Retention"),
			Subtitle: c.text("超过周期的未置顶记录将自动清理", "Unpinned entries older than this window are pruned automatically"),
			Disabled: !enabled,
		}, func() {
			ui.MenuButton(ctx, clipboardRetentionLabel(c.language, c.clipboardRetention), func(m *ui.Menu) {
				for _, days := range clipboardRetentionPresets {
					label := clipboardRetentionLabel(c.language, days)
					if m.Item(label).Checked(c.clipboardRetention == days).Chosen() {
						c.setClipboardRetention(days)
					}
				}
			})
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("清空剪贴板历史", "Clear history"),
			Subtitle: c.text("删除所有未置顶历史记录，此操作不可撤销", "Remove stored clipboard entries immediately"),
		}, func() {
			btn := components.ModalActionButton(ctx, tokens, components.DialogAction{
				Label: c.text("清空历史", "Clear History"),
				Role:  components.DialogRoleDestructive,
			}, false)
			if btn.Clicked() {
				c.clearClipboardHistory()
			}
		})
		if c.clipboardError != "" {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceSM, 16).Children(func() {
				ui.Text(ctx, c.clipboardError).FontSize(theme.TrailingFont).TextColor(tokens.Destructive)
			})
		}
	})

	if enabled {
		c.builtinCommandsCard(ctx, tokens, "command:clipboard-history")
	}

	components.SettingsCard(ctx, tokens, c.text("排除应用", "Excluded Applications"), func() {
		if len(c.clipboardDisabled) == 0 {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceXL, 16).Children(func() {
				ui.Text(ctx, c.text("暂无排除应用。添加密码管理器等敏感应用后，其复制内容不会被记录。",
					"No excluded apps. Copies from added apps (such as password managers) are ignored.")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary)
			})
		}
		for _, stem := range c.clipboardDisabled {
			st := stem
			title := c.clipboardExclusionTitle(st)
			sub := ""
			if !strings.EqualFold(title, st) {
				sub = st
			}
			components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
				Title:    title,
				Subtitle: sub,
			}, func() {
				if ui.Button(ctx, c.text("移除", "Remove")).Clicked() {
					c.removeClipboardExcludedApp(st)
				}
			})
		}
		ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Children(func() {
			if ui.Button(ctx, c.text("添加应用…", "Add Application…")).Clicked() {
				c.pickClipboardExcludedApp()
			}
		})
	})
}

func (c *controller) emojiSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("偏好设置", "Preferences"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("默认肤色", "Default skin tone"),
			Subtitle: c.text("在 Emoji 面板中展示人物与手势表情时的默认肤色", "Applied to people and hand emoji in the picker"),
			Icon:     icons.Glyph("emoji"),
		}, func() {
			ui.MenuButton(ctx, c.view.EmojiTone.Label(), func(m *ui.Menu) {
				for _, tone := range emoji.AllTones {
					if m.Item(tone.Label()).Checked(c.view.EmojiTone == tone).Chosen() {
						c.setEmojiTone(tone)
					}
				}
			})
		})
	})
	c.builtinCommandsCard(ctx, tokens, "command:search-emoji")
}

func (c *controller) calendarSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("日历集成", "Calendar"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("启用日历与日程", "Enable Calendar"),
			Subtitle: c.text("读取 Windows 本地日历以展示即将开始的会议链接", "Read local Windows calendars for upcoming meetings and join links"),
			Icon:     icons.Glyph("calendar"),
		}, func() {
			enabled := c.featureCalendar
			ui.Switch(ctx, &enabled).Label(c.text("启用", "Enable"))
			if enabled != c.featureCalendar {
				c.setFeature("calendarEnabled", enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("在启动器中显示", "Show in launcher"),
			Subtitle: c.text("允许通过主搜索框搜索“我的日程”", "Make My Schedule searchable from the palette"),
			Disabled: !c.featureCalendar,
		}, func() {
			enabled := c.calendarShowInLauncher
			ui.Switch(ctx, &enabled).Label(c.text("启动器显示", "Show in launcher"))
			if enabled != c.calendarShowInLauncher {
				c.setFeature("calendarShowInLauncher", enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("会议开始自动入会", "Auto join meetings"),
			Subtitle: c.text("检测到会议链接临近开始时自动打开会议客户端", "Open meeting links automatically when they are about to start"),
			Disabled: !c.featureCalendar,
		}, func() {
			enabled := c.autoJoin
			ui.Switch(ctx, &enabled).Label(c.text("自动入会", "Auto join"))
			if enabled != c.autoJoin {
				c.setFeature("autoJoinMeetings", enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("自动入会前确认", "Confirm before auto join"),
			Subtitle: c.text("在自动打开会议链接前先弹出确认提示", "Ask before opening a meeting link automatically"),
			Disabled: !c.featureCalendar || !c.autoJoin,
		}, func() {
			enabled := c.autoJoinConfirms
			ui.Switch(ctx, &enabled).Label(c.text("入会前确认", "Confirm join"))
			if enabled != c.autoJoinConfirms {
				c.setFeature("autoJoinConfirms", enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("提醒提前量", "Join window"),
			Subtitle: c.text("提前多少分钟将会议标记为即将开始", "How many minutes ahead a meeting enters the join window"),
			Disabled: !c.featureCalendar,
		}, func() {
			ui.MenuButton(ctx, fmt.Sprintf(c.text("%d 分钟", "%d min"), c.joinWindowMinutes), func(m *ui.Menu) {
				for _, minutes := range joinWindowPresets {
					label := fmt.Sprintf(c.text("%d 分钟", "%d min"), minutes)
					if m.Item(label).Checked(c.joinWindowMinutes == minutes).Chosen() {
						c.setJoinWindow(minutes)
					}
				}
			})
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("摄像头预览", "Camera preview"),
			Subtitle: c.text("当前 Windows 版本暂未提供入会前摄像头预览", "Not available in this Windows build"),
			Disabled: true,
		}, func() {
			off := false
			ui.Switch(ctx, &off).Disabled(true)
		})
		if c.calendarError != "" {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceSM, 16).Children(func() {
				ui.Text(ctx, c.calendarError).FontSize(theme.TrailingFont).TextColor(tokens.Destructive)
			})
		}
	})
	if c.featureCalendar {
		c.builtinCommandsCard(ctx, tokens, "command:my-schedule")
	}
}

func (c *controller) permissionsSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("Windows 系统权限", "System Permissions"), func() {
		for _, permission := range settings.PermissionRows(zh) {
			perm := permission
			components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
				Title:    perm.Title,
				Subtitle: perm.Subtitle,
				Icon:     icons.Glyph("shield"),
			}, func() {
				if ui.Button(ctx, c.text("打开系统设置", "Open Settings")).Clicked() {
					c.openPermissionSettings(perm.URI)
				}
			})
		}
	})
}

func (c *controller) aboutSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	version := appVersion()
	// Brand Hero Card.
	ui.Column(ctx).
		FillWidth().
		Padding(theme.SpaceXXXL, theme.SpaceXXL).
		Gap(theme.SpaceLG).
		AlignItems(ui.Center).
		Radius(theme.DialogRadius).
		Background(tokens.CardFill).
		Border(1, tokens.CardStroke).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillGradient(
				ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 110},
				ui.LinearGradient{Angle: 180, From: tokens.Sheen, To: tokens.Sheen.Alpha(0)},
				theme.DialogRadius,
			)
		}).
		Children(func() {
			ui.Image(ctx, brand.IconBitmap()).Size(64, 64).Radius(16).Role(ui.RoleNone)
			ui.Column(ctx).AlignItems(ui.Center).Gap(theme.SpaceXS).Children(func() {
				ui.Text(ctx, "Wincast").FontSize(22).FontWeight(700).TextColor(tokens.Text)
				ui.Text(ctx, c.text("轻量、通透的 Windows 原生命令启动器", "A fast, translucent native command launcher for Windows.")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary).TextAlign(ui.Center)
			})
			ui.Row(ctx).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
				ui.Row(ctx).Padding(theme.SpaceXS, theme.SpaceLG).Radius(theme.BarButtonHeight / 2).
					Background(tokens.AccentSoft).Children(func() {
					ui.Text(ctx, "v"+version).Font(theme.MonospaceFont).FontSize(theme.CaptionFont).FontWeight(600).
						TextColor(tokens.PrimaryAction).SingleLine()
				})
				ui.Row(ctx).Padding(theme.SpaceXS, theme.SpaceLG).Radius(theme.BarButtonHeight / 2).
					Background(tokens.ControlSurface).Children(func() {
					ui.Text(ctx, runtime.Version()).Font(theme.MonospaceFont).FontSize(theme.CaptionFont).
						TextColor(tokens.TextSecondary).SingleLine()
				})
			})
			ui.Row(ctx).Gap(theme.SpaceMD).AlignItems(ui.Center).Padding(theme.SpaceXS, 0, 0, 0).Children(func() {
				ghBtn := ui.ButtonBase(ctx).Height(theme.DialogButtonHeight).Padding(0, 14).Gap(theme.SpaceSM).
					Center().Radius(theme.DialogButtonHeight / 2).Cursor(ui.CursorPointer).Label("GitHub")
				ghBg := tokens.ControlSurface
				if ghBtn.Pressed() {
					ghBg = tokens.ControlPress
				} else if ghBtn.Hovered() {
					ghBg = tokens.ControlHover
				}
				ghBtn.Background(ghBtn.AnimateColor("ab-gh", ghBg, theme.HoverAnim())).Children(func() {
					ui.Icon(ctx, icons.Glyph("external-link")).Size(13, 13).TextColor(tokens.TextSecondary)
					ui.Text(ctx, c.text("项目主页", "GitHub Repository")).FontSize(theme.TrailingFont).FontWeight(500).TextColor(tokens.Text).SingleLine()
				})
				if ghBtn.Clicked() {
					_ = c.openPermissionSettingsURL(projectURL)
				}

				supBtn := ui.ButtonBase(ctx).Height(theme.DialogButtonHeight).Padding(0, 14).Gap(theme.SpaceSM).
					Center().Radius(theme.DialogButtonHeight / 2).Cursor(ui.CursorPointer).Label("Support")
				supBg := tokens.Brand.Alpha(0.16)
				if supBtn.Pressed() {
					supBg = tokens.Brand.Alpha(0.30)
				} else if supBtn.Hovered() {
					supBg = tokens.Brand.Alpha(0.24)
				}
				supBtn.Background(supBtn.AnimateColor("ab-sup", supBg, theme.HoverAnim())).Children(func() {
					ui.Icon(ctx, icons.Glyph("heart")).Size(13, 13).TextColor(tokens.Brand)
					ui.Text(ctx, c.text("支持 Wincast", "Support Wincast")).FontSize(theme.TrailingFont).FontWeight(600).TextColor(tokens.Brand).SingleLine()
				})
				if supBtn.Clicked() {
					_ = c.openPermissionSettingsURL(supportCheckoutURL)
				}
			})
		})

	components.SettingsCard(ctx, tokens, c.text("提醒偏好", "Preferences"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("支持提醒", "Support reminders"),
			Subtitle: c.text("偶尔温和询问是否愿意支持项目持续开发", "Occasionally ask whether you would like to support Wincast"),
		}, func() {
			enabled := c.supportReminders
			ui.Switch(ctx, &enabled).Label(c.text("支持提醒", "Support reminders"))
			if enabled != c.supportReminders {
				c.setSupportReminders(enabled)
			}
		})
	})
}

func (c *controller) openPermissionSettingsURL(uri string) error {
	if err := openExternalURL(uri); err != nil {
		c.settingsStatus = c.text("无法打开链接", "Could not open the link")
		return err
	}
	return nil
}
