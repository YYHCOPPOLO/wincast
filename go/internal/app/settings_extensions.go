package app

import (
	"fmt"
	"log"
	"strings"

	"github.com/YYHCOPPOLO/wincast/go/internal/domain/extension"
	"github.com/YYHCOPPOLO/wincast/go/internal/features/extensions"
	"github.com/YYHCOPPOLO/wincast/go/internal/features/settings"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/components"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/palette"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// extensionAppearance is the launcher icon override for one extension.
type extensionAppearance struct {
	Symbol string `json:"symbol"`
	Tint   string `json:"tint"`
}

var extensionAppearanceSymbols = []string{
	"puzzlepiece.extension", "bolt", "star", "heart", "folder", "globe",
	"gear", "magnifyingglass", "clipboard", "calendar", "clock", "link",
	"person", "bell", "check", "plus", "doc.text", "photo", "terminal",
}

var extensionAppearanceTints = []string{
	"red", "maroon", "rose", "pink", "purple", "indigo", "blue", "cyan",
	"teal", "mint", "green", "lime", "yellow", "orange", "tan", "brown",
	"gray", "slate",
}

func (c *controller) extensionAppearanceFor(name string) *extensionAppearance {
	if appearance, ok := c.extensionAppearances[name]; ok && appearance.Symbol != "" {
		return &appearance
	}
	return nil
}

// setExtensionAppearance stores or clears one launcher icon override.
func (c *controller) setExtensionAppearance(name string, appearance *extensionAppearance) {
	if c.extensionAppearances == nil {
		c.extensionAppearances = make(map[string]extensionAppearance)
	}
	if appearance == nil || appearance.Symbol == "" {
		delete(c.extensionAppearances, name)
	} else {
		c.extensionAppearances[name] = *appearance
	}
	if c.settingsDocument != nil && c.settingsWritable {
		_ = c.settingsDocument.Set("extensionAppearances", c.extensionAppearances)
	}
	c.queueSettingsSave()
	c.refreshExtras()
	c.updateSettings(func() {})
}

// extensionsSettingsPage is the native Extensions pane: the consent switch,
// the installed set, the three install routes and the preference editor.
func (c *controller) extensionsSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	c.extensionEnableAlert(ctx, tokens, zh)
	c.extensionUninstallAlert(ctx, tokens, zh)
	if c.extensionPrefsOpen {
		c.extensionPreferencesCard(ctx, tokens, zh)
		return
	}
	if c.extensionSearchOpen {
		c.extensionSearchCard(ctx, tokens, zh)
		return
	}
	components.SettingsCard(ctx, tokens, c.text("扩展运行时", "Extensions Runtime"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("启用 Raycast 扩展", "Enable Extensions"),
			Subtitle: c.text("开启即表示允许第三方 JavaScript 在本机运行；关闭时不扫描、不加载任何扩展", "Consent to run third-party JavaScript locally; nothing loads while off"),
			Icon:     icons.Glyph("puzzle"),
			IconTint: tokens.Brand,
		}, func() {
			enabled := c.extensionsEnabled
			ui.Switch(ctx, &enabled).Label(c.text("启用扩展", "Enable extensions"))
			if enabled != c.extensionsEnabled {
				if enabled {
					c.extensionEnableConfirm = true
				} else {
					c.setExtensionsEnabled(false)
				}
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("在启动器中显示扩展命令", "Show extension commands in launcher"),
			Subtitle: c.text("在主搜索结果中列出已安装扩展的命令", "List installed extension commands in root search"),
			Disabled: !c.extensionsEnabled,
		}, func() {
			enabled := c.extensionsShowInLauncher
			ui.Switch(ctx, &enabled).Label(c.text("启动器显示", "Show in launcher"))
			if enabled != c.extensionsShowInLauncher {
				c.setExtensionsShowInLauncher(enabled)
			}
		})
		if c.extensionInstallStatus != "" {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceSM, 16).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
				ui.Icon(ctx, icons.Glyph("info")).Size(13, 13).TextColor(tokens.TextSecondary)
				ui.Text(ctx, c.extensionInstallStatus).FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary).Grow(1)
			})
		}
	})

	if !c.extensionsEnabled || c.extensions == nil {
		return
	}
	c.installedExtensionsCard(ctx, tokens, zh)
	c.installExtensionsCard(ctx, tokens, zh)
	c.registryCard(ctx, tokens, zh)
}

func (c *controller) catalogFailures() []string { return nil }

func (c *controller) extensionEnableAlert(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	if !c.extensionEnableConfirm {
		return
	}
	components.ActionDialog(ctx, tokens, &c.extensionEnableConfirm, components.DialogSpec{
		Icon:  icons.Glyph("puzzle"),
		Tone:  components.DialogToneDanger,
		Title: c.text("启用扩展运行时？", "Enable Extensions?"),
		Message: c.text("扩展是第三方 JavaScript，可访问网络、文件和剪贴板。请只安装你信任的扩展。",
			"Extensions are third-party JavaScript with access to network, files, and clipboard. Install only extensions you trust."),
		Actions: []components.DialogAction{
			{
				Label: c.text("取消", "Cancel"),
				Role:  components.DialogRoleCancel,
				OnClick: func() {
					c.extensionEnableConfirm = false
				},
			},
			{
				Label: c.text("启用扩展", "Enable"),
				Role:  components.DialogRolePrimary,
				OnClick: func() {
					c.extensionEnableConfirm = false
					c.setExtensionsEnabled(true)
				},
			},
		},
	})
}

func (c *controller) extensionUninstallAlert(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	if c.extensionUninstallConfirm == "" || c.extensions == nil {
		return
	}
	open := true
	components.ActionDialog(ctx, tokens, &open, components.DialogSpec{
		Icon:    icons.Glyph("trash"),
		Tone:    components.DialogToneDanger,
		Title:   c.text("卸载扩展？", "Uninstall Extension?"),
		Message: c.text("扩展文件、偏好设置和本地存储都会被永久删除。", "The extension files, preferences, and local storage will be removed."),
		Actions: []components.DialogAction{
			{
				Label: c.text("取消", "Cancel"),
				Role:  components.DialogRoleCancel,
				OnClick: func() {
					c.extensionUninstallConfirm = ""
				},
			},
			{
				Label: c.text("卸载", "Uninstall"),
				Role:  components.DialogRoleDestructive,
				OnClick: func() {
					name := c.extensionUninstallConfirm
					c.extensionUninstallConfirm = ""
					for _, owner := range c.extensions.Installed() {
						if owner.ID() != name {
							continue
						}
						if err := c.extensions.Uninstall(owner); err != nil {
							c.extensionInstallStatus = err.Error()
						} else {
							c.extensionInstallStatus = c.text("已卸载 ", "Uninstalled ") + owner.Title()
						}
						break
					}
					c.refreshExtras()
					c.updateSettings(func() {})
				},
			},
		},
		OnDismiss: func() {
			c.extensionUninstallConfirm = ""
		},
	})
}

func (c *controller) installedExtensionsCard(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	installed := c.extensions.Installed()
	components.SettingsCard(ctx, tokens, fmt.Sprintf(c.text("已安装扩展 (%d)", "Installed Extensions (%d)"), len(installed)), func() {
		if len(installed) == 0 {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceXXL, 16).Center().Children(func() {
				ui.Text(ctx, c.text("还没有安装扩展，可从下方扩展商店搜索安装。", "No extensions installed yet. Browse the store below to install one.")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextTertiary)
			})
			return
		}
		for _, item := range installed {
			owner := item
			expanded := c.extensionSettingsName == owner.ID()
			appearance := c.extensionAppearanceFor(owner.ID())
			ui.Column(ctx).FillWidth().Children(func() {
				row := ui.Row(ctx).FillWidth().Padding(theme.SpaceXL, 16).Gap(theme.SpaceLG).AlignItems(ui.Center)
				bg := ui.Transparent
				if row.Hovered() {
					bg = tokens.RowHover
				}
				row.Background(row.AnimateColor("ext-inst", bg, theme.HoverAnim())).Children(func() {
					// Extension icon tile (appearance override or default puzzle tile).
					if appearance != nil {
						ui.Column(ctx).Size(28, 28).Center().Radius(theme.ThumbnailRadius).
							Background(palette.ExtensionTintColor(appearance.Tint)).Role(ui.RoleNone).Children(func() {
							ui.Text(ctx, palette.ExtensionSymbolGlyph(appearance.Symbol)).Font("Segoe Fluent Icons").
								FontSize(15).TextColor(ui.RGB(255, 255, 255)).TextAlign(ui.Center)
						})
					} else {
						components.SettingsTabIcon(ctx, icons.Glyph("puzzle"), tokens.Brand, 28)
					}

					ui.Column(ctx).Grow(1).Gap(2).Children(func() {
						ui.Row(ctx).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
							ui.Text(ctx, owner.Title()).FontSize(theme.RowFont).FontWeight(600).TextColor(tokens.Text).SingleLine()
							ui.Row(ctx).Padding(1, theme.SpaceSM).Radius(theme.KeyCapRadius).Background(tokens.ControlSurface).Children(func() {
								ui.Text(ctx, fmt.Sprintf(c.text("%d 命令", "%d cmds"), len(owner.Manifest.Commands))).
									FontSize(theme.KeyCapFont).TextColor(tokens.TextSecondary).SingleLine()
							})
							if owner.Manifest.Author != "" {
								ui.Row(ctx).Padding(1, theme.SpaceSM).Radius(theme.KeyCapRadius).Background(tokens.Card2).Children(func() {
									ui.Text(ctx, owner.Manifest.Author).FontSize(theme.KeyCapFont).TextColor(tokens.TextTertiary).SingleLine()
								})
							}
						})
						if owner.Manifest.Description != "" {
							ui.Text(ctx, owner.Manifest.Description).FontSize(theme.CaptionFont).TextColor(tokens.TextSecondary).SingleLine()
						}
					})

					if components.BarButton(ctx, tokens, components.BarButtonOptions{
						Chrome:   components.BarButtonRounded,
						Selected: expanded,
						Tooltip:  c.text("展开命令与快捷键", "Show commands & shortcuts"),
						Label:    c.text("命令", "Commands"),
					}, func() {
						ui.Text(ctx, c.text("命令", "Commands")).FontSize(theme.CaptionFont).FontWeight(500).TextColor(tokens.TextSecondary).SingleLine()
						ui.Icon(ctx, icons.Glyph("chevron-down")).Size(11, 11).TextColor(tokens.TextTertiary)
					}).Clicked() {
						if expanded {
							c.extensionSettingsName = ""
							c.extensionSettingsCommand = ""
						} else {
							c.extensionSettingsName = owner.ID()
							c.extensionSettingsCommand = ""
						}
					}

					if components.BarButton(ctx, tokens, components.BarButtonOptions{
						Chrome:  components.BarButtonRounded,
						Compact: true,
						Tooltip: c.text("打开目录", "Reveal folder"),
						Label:   c.text("文件夹", "Folder"),
					}, func() {
						ui.Icon(ctx, icons.Glyph("folder")).Size(13, 13).TextColor(tokens.TextSecondary)
					}).Clicked() {
						_ = mygo.Shell.OpenPath(owner.Directory)
					}

					if components.BarButton(ctx, tokens, components.BarButtonOptions{
						Chrome:  components.BarButtonRounded,
						Compact: true,
						Tooltip: c.text("扩展偏好", "Preferences"),
						Label:   c.text("偏好", "Preferences"),
					}, func() {
						ui.Icon(ctx, icons.Glyph("sliders")).Size(13, 13).TextColor(tokens.TextSecondary)
					}).Clicked() {
						c.openExtensionPreferences(owner.ID(), "")
					}

					if components.BarButton(ctx, tokens, components.BarButtonOptions{
						Chrome:  components.BarButtonRounded,
						Compact: true,
						Tooltip: c.text("卸载扩展", "Uninstall"),
						Label:   c.text("卸载", "Uninstall"),
					}, func() {
						ui.Icon(ctx, icons.Glyph("trash")).Size(13, 13).TextColor(tokens.Destructive)
					}).Clicked() {
						c.extensionUninstallConfirm = owner.ID()
					}
				})

				if expanded {
					ui.Column(ctx).FillWidth().Padding(theme.SpaceSM, 16, theme.SpaceXL, 54).Gap(theme.SpaceSM).
						Background(tokens.Card2).Children(func() {
						c.extensionAppearanceRow(ctx, tokens, owner)
						for _, command := range owner.Manifest.Commands {
							cmd := command
							entryID := extensions.CommandRef{ExtensionName: owner.ID(), CommandName: cmd.Name}.EntryID()
							ui.Row(ctx).FillWidth().Padding(theme.SpaceXS, 0).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
								ui.Icon(ctx, icons.Glyph("terminal")).Size(12, 12).TextColor(tokens.TextTertiary)
								ui.Text(ctx, cmd.Title).FontSize(theme.TrailingFont).FontWeight(500).TextColor(tokens.Text).Grow(1).SingleLine()
								if cmd.Mode.Supported() {
									c.extensionCommandShortcutRecorder(ctx, tokens, entryID)
								} else {
									ui.Row(ctx).Padding(theme.SpaceXXS, theme.SpaceSM).Radius(theme.KeyCapRadius).Background(tokens.ControlSurface).Children(func() {
										ui.Text(ctx, c.text("菜单栏命令", "Menu bar")).FontSize(theme.KeyCapFont).TextColor(tokens.TextTertiary)
									})
								}
								if components.BarButton(ctx, tokens, components.BarButtonOptions{
									Chrome:  components.BarButtonRounded,
									Compact: true,
									Tooltip: c.text("命令偏好", "Command Preferences"),
									Label:   c.text("命令偏好", "Command Preferences"),
								}, func() {
									ui.Icon(ctx, icons.Glyph("sliders")).Size(12, 12).TextColor(tokens.TextSecondary)
								}).Clicked() {
									c.openExtensionPreferences(owner.ID(), cmd.Name)
								}
							})
						}
					})
				}
			})
		}
	})
}

// extensionAppearanceRow edits the launcher icon override: a symbol and a
// tint, or the extension's own artwork when no override is set.
func (c *controller) extensionAppearanceRow(ctx *ui.Context, tokens theme.Tokens, owner *extensions.Installed) {
	appearance := c.extensionAppearanceFor(owner.ID())
	symbol := "puzzlepiece.extension"
	tint := "purple"
	if appearance != nil {
		symbol = appearance.Symbol
		if appearance.Tint != "" {
			tint = appearance.Tint
		}
	}
	ui.Row(ctx).FillWidth().Padding(theme.SpaceXS, 0, theme.SpaceSM, 0).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
		ui.Text(ctx, c.text("启动器图标", "Launcher Icon")).FontSize(theme.CaptionFont).FontWeight(500).
			TextColor(tokens.TextSecondary).Width(92)
		ui.Column(ctx).Width(22).Height(22).Center().Radius(5).
			Background(palette.ExtensionTintColor(tint)).Children(func() {
			ui.Text(ctx, palette.ExtensionSymbolGlyph(symbol)).Font("Segoe Fluent Icons").
				FontSize(13).TextColor(ui.RGB(255, 255, 255)).TextAlign(ui.Center)
		})
		ui.MenuButton(ctx, symbol, func(menu *ui.Menu) {
			for _, candidate := range extensionAppearanceSymbols {
				if menu.Item(candidate).Checked(candidate == symbol).Chosen() {
					c.setExtensionAppearance(owner.ID(), &extensionAppearance{Symbol: candidate, Tint: tint})
				}
			}
		}).MaxWidth(180)
		ui.MenuButton(ctx, strings.ToUpper(tint[:1])+tint[1:], func(menu *ui.Menu) {
			for _, candidate := range extensionAppearanceTints {
				label := strings.ToUpper(candidate[:1]) + candidate[1:]
				if menu.Item(label).Checked(candidate == tint).Chosen() {
					c.setExtensionAppearance(owner.ID(), &extensionAppearance{Symbol: symbol, Tint: candidate})
				}
			}
		}).MaxWidth(110)
		if appearance != nil {
			if ui.Button(ctx, c.text("恢复默认", "Reset")).Clicked() {
				c.setExtensionAppearance(owner.ID(), nil)
			}
		}
	})
}

// extensionCommandShortcutRecorder edits one extension command's global
// shortcut via the unified ShortcutRecorder widget.
func (c *controller) extensionCommandShortcutRecorder(ctx *ui.Context, tokens theme.Tokens, entryID string) {
	recordingID := "extension:" + entryID
	components.ShortcutRecorder(ctx, tokens, components.ShortcutRecorderOptions{
		Key:           recordingID,
		Value:         c.extensionHotkey(entryID),
		Recording:     c.commandShortcutRecording == recordingID,
		Placeholder:   c.text("快捷键", "Shortcut"),
		RecordingHint: c.text("按下组合键…", "Type chord…"),
		ClearTooltip:  c.text("清除快捷键", "Clear shortcut"),
		OnStart:       func() { c.beginCommandShortcutRecording(recordingID) },
		OnCancel:      func() { c.cancelCommandShortcutRecording() },
		OnCapture:     func(accel string) { c.setExtensionHotkey(entryID, accel) },
		OnClear:       func() { c.setExtensionHotkey(entryID, "") },
	})
}

func (c *controller) installExtensionsCard(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("安装扩展", "Install Extensions"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("获取新扩展", "Get extensions"),
			Subtitle: c.text("仅复制 package.json、已构建命令与 assets，从不执行安装脚本", "Copies package.json, built bundles, and assets only; install scripts never run"),
		}, func() {
			if ui.PrimaryButton(ctx, c.text("扩展商店…", "Store…")).Clicked() {
				c.extensionSearchOpen = true
				c.extensionSearchQuery = ""
				c.extensionSearchResults = nil
				c.extensionSearchFailures = nil
			}
			if ui.Button(ctx, c.text("Raycast 导入", "Import Raycast")).Clicked() {
				c.importFromRaycast()
			}
			if ui.Button(ctx, c.text("本地目录…", "Folder…")).Clicked() {
				c.installFromFolder()
			}
		})
	})
}

func (c *controller) registryCard(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("扩展源注册表", "Registries"), func() {
		for _, registry := range extensions.DefaultRegistries() {
			components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
				Title:    registry.Name,
				Subtitle: c.text("GitHub 源需本机 Node.js 与包管理器；商店源开箱即用", "GitHub installs need Node.js + package manager; Store works out of the box"),
			}, func() {
				ui.Row(ctx).Padding(theme.SpaceXXS, theme.SpaceMD).Gap(theme.SpaceXS).AlignItems(ui.Center).
					Radius(theme.BarButtonHeight / 2).Background(tokens.GreenSoft).Children(func() {
					ui.Box(ctx).Size(6, 6).Radius(3).Background(tokens.Success)
					ui.Text(ctx, c.text("已启用", "Enabled")).FontSize(theme.KeyCapFont).FontWeight(600).TextColor(tokens.Success)
				})
			})
		}
	})
}

func (c *controller) extensionSearchCard(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("扩展商店", "Extension Store"), func() {
		ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
			if components.BarButton(ctx, tokens, components.BarButtonOptions{
				Chrome:  components.BarButtonRounded,
				Compact: true,
				Tooltip: c.text("返回已安装列表", "Back"),
				Label:   c.text("返回", "Back"),
			}, func() {
				ui.Icon(ctx, icons.Glyph("chevron-left")).Size(15, 15).TextColor(tokens.TextSecondary)
			}).Clicked() {
				c.extensionSearchOpen = false
			}
			ui.TextInput(ctx, &c.extensionSearchQuery).Grow(1).
				Placeholder(c.text("输入扩展名称或关键词…", "Search Raycast extensions…")).
				OnSubmit(c.searchExtensions)
			if ui.PrimaryButton(ctx, c.text("搜索", "Search")).Clicked() {
				c.searchExtensions()
			}
		})
		if c.extensionSearchBusy {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceXXL, 16).Center().Gap(theme.SpaceMD).Children(func() {
				ui.Spinner(ctx).Size(16, 16)
				ui.Text(ctx, c.text("正在搜索扩展商店…", "Searching registries…")).FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary)
			})
		}
		for _, failure := range c.extensionSearchFailures {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceSM, 16).Children(func() {
				ui.Text(ctx, failure).FontSize(theme.TrailingFont).TextColor(tokens.Destructive)
			})
		}
		for index := range c.extensionSearchResults {
			listing := c.extensionSearchResults[index]
			row := ui.Row(ctx).FillWidth().Padding(theme.SpaceXL, 16).Gap(theme.SpaceLG).AlignItems(ui.Center)
			bg := ui.Transparent
			if row.Hovered() {
				bg = tokens.RowHover
			}
			row.Background(row.AnimateColor("ext-store", bg, theme.HoverAnim())).Children(func() {
				components.SettingsTabIcon(ctx, icons.Glyph("puzzle"), tokens.Accent, 28)
				ui.Column(ctx).Grow(1).Gap(2).Children(func() {
					ui.Row(ctx).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
						ui.Text(ctx, listing.Title).FontSize(theme.RowFont).FontWeight(600).TextColor(tokens.Text).SingleLine()
						ui.Row(ctx).Padding(1, theme.SpaceSM).Radius(theme.KeyCapRadius).Background(tokens.ControlSurface).Children(func() {
							ui.Text(ctx, fmt.Sprintf(c.text("%d 命令", "%d cmds"), listing.CommandCount)).
								FontSize(theme.KeyCapFont).TextColor(tokens.TextSecondary).SingleLine()
						})
						if listing.Downloads > 0 {
							ui.Row(ctx).Padding(1, theme.SpaceSM).Radius(theme.KeyCapRadius).Background(tokens.Card2).Children(func() {
								ui.Text(ctx, fmt.Sprintf("%d installs", listing.Downloads)).
									FontSize(theme.KeyCapFont).TextColor(tokens.TextTertiary).SingleLine()
							})
						}
					})
					summary := listing.Summary
					if len(summary) > 120 {
						summary = summary[:120] + "…"
					}
					if summary != "" {
						ui.Text(ctx, summary).FontSize(theme.CaptionFont).TextColor(tokens.TextSecondary).SingleLine()
					}
					if listing.Author != "" {
						ui.Text(ctx, c.text("作者：", "By ")+listing.Author).FontSize(theme.KeyCapFont).TextColor(tokens.TextTertiary).SingleLine()
					}
				})
				if ui.PrimaryButton(ctx, c.text("安装", "Install")).Clicked() {
					c.installListing(listing)
				}
			})
		}
		if !c.extensionSearchBusy && len(c.extensionSearchResults) == 0 && c.extensionSearchQuery != "" {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceXXL, 16).Center().Children(func() {
				ui.Text(ctx, c.text("未找到匹配的扩展", "No extensions found")).FontSize(theme.TrailingFont).TextColor(tokens.TextTertiary)
			})
		}
	})
}

func (c *controller) extensionPreferencesCard(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	title := c.extensionPrefsName
	if c.extensionPrefsCommand != "" {
		title += " · " + c.extensionPrefsCommand
	}
	components.SettingsCard(ctx, tokens, title, func() {
		ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
			if components.BarButton(ctx, tokens, components.BarButtonOptions{
				Chrome:  components.BarButtonRounded,
				Compact: true,
				Tooltip: c.text("返回扩展列表", "Back"),
				Label:   c.text("返回", "Back"),
			}, func() {
				ui.Icon(ctx, icons.Glyph("chevron-left")).Size(15, 15).TextColor(tokens.TextSecondary)
			}).Clicked() {
				c.extensionPrefsOpen = false
			}
			ui.Text(ctx, c.text("扩展偏好设置", "Extension Preferences")).FontSize(theme.RowFont).FontWeight(600).TextColor(tokens.Text)
		})
		owner, command, ok := c.extensionPreferenceOwner()
		if !ok {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceXL, 16).Children(func() {
				ui.Text(ctx, c.text("扩展未安装。", "The extension is not installed.")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary)
			})
			return
		}
		schemas := append([]extension.Preference(nil), owner.Manifest.Preferences...)
		if command != nil {
			schemas = append(schemas, command.Preferences...)
		}
		if len(schemas) == 0 {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceXL, 16).Children(func() {
				ui.Text(ctx, c.text("此命令没有可配置的偏好设置。", "This command has no preferences.")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary)
			})
			return
		}
		c.ensurePreferenceDrafts(owner, schemas)
		for _, schema := range schemas {
			c.extensionPreferenceRow(ctx, tokens, schema)
		}
		ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Gap(theme.SpaceMD).Justify(ui.End).AlignItems(ui.Center).Children(func() {
			if c.extensionPrefsStatus != "" {
				ui.Text(ctx, c.extensionPrefsStatus).FontSize(theme.CaptionFont).TextColor(tokens.Success).Grow(1)
			}
			if ui.Button(ctx, c.text("取消", "Cancel")).Clicked() {
				c.extensionPrefsOpen = false
			}
			if ui.PrimaryButton(ctx, c.text("保存偏好", "Save Preferences")).Clicked() {
				c.saveExtensionPreferences(owner, schemas)
			}
		})
	})
}

func (c *controller) extensionPreferenceOwner() (*extensions.Installed, *extension.Command, bool) {
	if c.extensions == nil || c.extensionPrefsName == "" {
		return nil, nil, false
	}
	for _, owner := range c.extensions.Installed() {
		if owner.ID() != c.extensionPrefsName {
			continue
		}
		if c.extensionPrefsCommand == "" {
			return owner, nil, true
		}
		if command, ok := owner.Command(c.extensionPrefsCommand); ok {
			return owner, &command, true
		}
		return owner, nil, true
	}
	return nil, nil, false
}

func (c *controller) ensurePreferenceDrafts(owner *extensions.Installed, schemas []extension.Preference) {
	if c.extensionPrefsText == nil {
		c.extensionPrefsText = make(map[string]string)
	}
	if c.extensionPrefsBool == nil {
		c.extensionPrefsBool = make(map[string]bool)
	}
	resolved := c.extensions.Storage().ResolvePreferences(owner.ID(), schemas)
	for _, schema := range schemas {
		value := resolved[schema.Name]
		if schema.Kind == extension.PreferenceCheckbox {
			if _, ok := c.extensionPrefsBool[schema.Name]; !ok {
				c.extensionPrefsBool[schema.Name] = value.BoolValue()
			}
			continue
		}
		if _, ok := c.extensionPrefsText[schema.Name]; !ok {
			c.extensionPrefsText[schema.Name] = value.StringValue()
		}
	}
}

func (c *controller) extensionPreferenceRow(ctx *ui.Context, tokens theme.Tokens, schema extension.Preference) {
	components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
		Title:    schema.DisplayTitle(),
		Subtitle: schema.Description,
	}, func() {
		switch schema.Kind {
		case extension.PreferenceCheckbox:
			checked := c.extensionPrefsBool[schema.Name]
			ui.Switch(ctx, &checked)
			c.extensionPrefsBool[schema.Name] = checked
		case extension.PreferenceDropdown:
			titles := make([]string, 0, len(schema.Options))
			values := make(map[string]string, len(schema.Options))
			current := ""
			for _, option := range schema.Options {
				titles = append(titles, option.Title)
				values[option.Title] = option.Value
				if option.Value == c.extensionPrefsText[schema.Name] {
					current = option.Title
				}
			}
			if current == "" && len(titles) > 0 {
				current = titles[0]
			}
			ui.Select(ctx, &current, titles).Width(200)
			if value, ok := values[current]; ok {
				c.extensionPrefsText[schema.Name] = value
			}
		case extension.PreferenceFile, extension.PreferenceDirectory:
			value := c.extensionPrefsText[schema.Name]
			input := ui.TextInput(ctx, &value).Width(180)
			if input.Changed() {
				c.extensionPrefsText[schema.Name] = value
			}
			if ui.Button(ctx, c.text("选择…", "Choose…")).Clicked() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Parent: c.settings, Title: schema.DisplayTitle(),
					Directory: schema.Kind == extension.PreferenceDirectory,
					Multiple:  false,
				})
				if err == nil && len(paths) > 0 {
					c.extensionPrefsText[schema.Name] = paths[0]
				}
			}
		default:
			value := c.extensionPrefsText[schema.Name]
			input := ui.TextInput(ctx, &value).Width(240)
			if input.Changed() {
				c.extensionPrefsText[schema.Name] = value
			}
			if schema.Kind == extension.PreferencePassword {
				input.Password()
			}
			if schema.Placeholder != "" {
				input.Placeholder(schema.Placeholder)
			}
		}
	})
}

func (c *controller) saveExtensionPreferences(owner *extensions.Installed, schemas []extension.Preference) {
	for _, schema := range schemas {
		if schema.Kind == extension.PreferenceCheckbox {
			value := extension.PreferenceValue{Kind: extension.ValueBool, Bool: c.extensionPrefsBool[schema.Name]}
			c.extensions.Storage().SetPreference(owner.ID(), schema.Name, value.Any())
			continue
		}
		value := extension.PreferenceValue{Kind: extension.ValueString, String: c.extensionPrefsText[schema.Name]}
		c.extensions.Storage().SetPreference(owner.ID(), schema.Name, value.Any())
	}
	c.extensions.Storage().Flush()
	c.extensionPrefsStatus = c.text("偏好已保存", "Preferences saved")
}

func (c *controller) searchExtensions() {
	query := strings.TrimSpace(c.extensionSearchQuery)
	if query == "" || c.extensions == nil || c.extensionSearchBusy {
		return
	}
	c.extensionSearchBusy = true
	c.extensionSearchResults = nil
	c.extensionSearchFailures = nil
	c.updateSettings(func() {})
	go func() {
		listings, failures := c.extensions.SearchRegistries(query)
		c.updateSettings(func() {
			c.extensionSearchBusy = false
			c.extensionSearchResults = listings
			c.extensionSearchFailures = failures
		})
	}()
}

func (c *controller) installListing(listing extensions.Listing) {
	if c.extensions == nil {
		return
	}
	c.extensionInstallStatus = c.text("正在安装 ", "Installing ") + listing.Title + "…"
	c.updateSettings(func() {})
	go func() {
		installed, err := c.extensions.InstallListing(listing)
		c.updateSettings(func() {
			if err != nil {
				c.extensionInstallStatus = err.Error()
				log.Printf("extension install failed: %v", err)
				return
			}
			c.extensionInstallStatus = c.text("已安装 ", "Installed ") + installed.Title()
			c.extensionSearchOpen = false
			if c.panel != nil {
				c.panel.Update(func() {
					c.refreshExtras()
					c.reconcileItemHotkeys()
				})
			}
		})
	}()
}

func (c *controller) installFromFolder() {
	if c.extensions == nil {
		return
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: c.settings, Title: c.text("选择扩展文件夹", "Choose Extension Folder"),
		Directory: true, Multiple: false,
	})
	if err != nil || len(paths) == 0 {
		return
	}
	c.extensionInstallStatus = c.text("正在安装…", "Installing…")
	c.updateSettings(func() {})
	go func() {
		installed, err := c.extensions.InstallFolder(paths[0])
		c.updateSettings(func() {
			if err != nil {
				c.extensionInstallStatus = err.Error()
				return
			}
			c.extensionInstallStatus = c.text("已安装 ", "Installed ") + installed.Title()
			if c.panel != nil {
				c.panel.Update(func() {
					c.refreshExtras()
					c.reconcileItemHotkeys()
				})
			}
		})
	}()
}

func (c *controller) importFromRaycast() {
	if c.extensions == nil {
		return
	}
	c.extensionInstallStatus = c.text("正在从 Raycast 导入…", "Importing from Raycast…")
	c.updateSettings(func() {})
	go func() {
		imported, failures := c.extensions.ImportRaycast()
		c.updateSettings(func() {
			if len(imported) == 0 && len(failures) == 0 {
				c.extensionInstallStatus = c.text("没有找到可导入的 Raycast 扩展", "No Raycast extensions were found")
				return
			}
			c.extensionInstallStatus = fmt.Sprintf(c.text("已导入 %d 个扩展", "Imported %d extensions"), len(imported))
			if len(failures) > 0 {
				c.extensionInstallStatus += " · " + failures[0]
			}
			if c.panel != nil {
				c.panel.Update(func() {
					c.refreshExtras()
					c.reconcileItemHotkeys()
				})
			}
		})
	}()
}

// openExtensionPreferences opens the pane and seeds the editor for one
// extension or command. Empty names open the pane's main view.
func (c *controller) openExtensionPreferences(extensionName, commandName string) {
	c.extensionSettingsName = extensionName
	c.extensionSettingsCommand = commandName
	if extensionName == "" {
		c.extensionPrefsOpen = false
	} else {
		c.extensionPrefsOpen = true
		c.extensionPrefsName = extensionName
		c.extensionPrefsCommand = commandName
		c.extensionPrefsText = nil
		c.extensionPrefsBool = nil
		c.extensionPrefsStatus = ""
	}
	c.settingsTab = settings.Extensions
	c.openSettings()
	if c.settings != nil {
		c.updateSettings(func() {})
	}
}
