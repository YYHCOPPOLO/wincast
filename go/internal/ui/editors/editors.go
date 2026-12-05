// Package editors draws the shared command, quicklink and snippet forms.
// They share one elevated dialog grammar so save, cancel, delete, dirty state,
// and shortcut recording behave identically everywhere.
package editors

import (
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/components"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

type Kind uint8

const (
	Command Kind = iota
	Quicklink
	Snippet
)

// Model is the draft being edited. The app owns it; the view only renders
// and forwards intent.
type Model struct {
	Open bool
	Kind Kind
	ID   string

	Name     string
	Text     string
	Keyword  string
	Body     *ui.TextBuffer
	Enabled  bool
	Confirm  bool
	ShowRoot bool
	ShowHud  bool
	Hotkey   string

	Recording   bool
	InsertToken string
	Error       string
	Dirty       bool
}

type Callbacks struct {
	Save         func()
	Cancel       func()
	Delete       func()
	SetRecording func(bool)
	Captured     func(string)
}

var insertTokens = []string{
	"{clipboard}",
	"{selection}",
	"{date}",
	"{time}",
	"{datetime}",
	"{uuid}",
	`{argument name="Name"}`,
	"{cursor}",
}

func Render(c *ui.Context, tokens theme.Tokens, model *Model, chinese bool, callbacks Callbacks) {
	if model == nil {
		return
	}
	txt := func(zh, en string) string {
		if chinese {
			return zh
		}
		return en
	}

	dlg := ui.DialogBase(c, &model.Open, func(backdrop, panel ui.Element) {
		backdrop.Background(tokens.DialogDimming)
		panel.Width(500).
			Padding(theme.SpaceXXL).
			Radius(theme.DialogRadius).
			Background(tokens.PopoverSurface).
			Border(1, tokens.PopoverBorder).
			Shadow(0, 18, 44, 0, tokens.PopoverShadow).
			Children(func() {
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					// Header with subject icon tile + title + subtitle.
					ui.Row(c).FillWidth().Gap(theme.SpaceXL).AlignItems(ui.Center).Children(func() {
						components.SettingsTabIcon(c, kindGlyph(model.Kind), tokens.Accent, 36)
						ui.Column(c).Grow(1).Gap(2).Children(func() {
							ui.Row(c).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
								ui.Text(c, title(model.Kind, model.ID == "", chinese)).
									FontSize(theme.PanelTitleFont + 1).FontWeight(600).TextColor(tokens.Text).Role(ui.RoleHeading)
								if model.Dirty {
									ui.Row(c).Padding(1, theme.SpaceSM).Gap(theme.SpaceXS).AlignItems(ui.Center).
										Radius(theme.BarButtonHeight / 2).Background(tokens.AmberSoft).Children(func() {
										ui.Box(c).Size(6, 6).Radius(3).Background(tokens.Amber)
										ui.Text(c, txt("未保存", "Unsaved")).FontSize(theme.KeyCapFont).FontWeight(500).TextColor(tokens.Amber)
									})
								}
							})
							ui.Text(c, subtitle(model.Kind, chinese)).FontSize(theme.CaptionFont).TextColor(tokens.TextSecondary)
						})
					})

					components.Hairline(c, tokens)

					fieldRow(c, tokens, txt("名称", "Name"), func() {
						if ui.TextInput(c, &model.Name).Grow(1).
							Placeholder(txt("输入名称…", "Enter a name…")).Changed() {
							model.Dirty = true
						}
					})

					switch model.Kind {
					case Command:
						fieldRow(c, tokens, txt("命令", "Command"), func() {
							if ui.TextInput(c, &model.Text).Grow(1).
								Placeholder(txt("例如 powershell -Command ...", "e.g. code . or wt.exe")).Changed() {
								model.Dirty = true
							}
						})
						ui.Text(c, txt("原样交给 CreateProcessW：PATH 查找、工作目录为用户主目录、无控制台窗口。",
							"Passed verbatim to CreateProcessW with PATH lookup, home working directory, and no console window.")).
							FontSize(theme.KeyCapFont).TextColor(tokens.TextTertiary)
						toggleRow(c, tokens, txt("运行前确认", "Confirm before running"), &model.Confirm, func() { model.Dirty = true })

					case Quicklink:
						fieldRow(c, tokens, txt("目标地址", "Destination"), func() {
							if ui.TextInput(c, &model.Text).Grow(1).
								Placeholder(txt("https://example.com/?q={argument name=\"Query\"}", "https://example.com/?q={argument name=\"Query\"}")).Changed() {
								model.Dirty = true
							}
						})
						ui.Text(c, txt("支持 {clipboard}、{selection}、{date}、{argument name=\"名称\"} 等占位符，URL 参数会自动编码。",
							"Supports {clipboard}, {selection}, {date}, and {argument name=\"Name\"} placeholders; URL parameters are encoded automatically.")).
							FontSize(theme.KeyCapFont).TextColor(tokens.TextTertiary)
						toggleRow(c, tokens, txt("在启动器中显示", "Show in launcher"), &model.ShowRoot, func() { model.Dirty = true })

					case Snippet:
						fieldRow(c, tokens, txt("展开关键词", "Keyword"), func() {
							if ui.TextInput(c, &model.Keyword).Grow(1).
								Placeholder(txt("例如 ;email（可选）", "e.g. ;email (optional)")).Changed() {
								model.Dirty = true
							}
						})
						toggleRow(c, tokens, txt("启用片段", "Enabled"), &model.Enabled, func() { model.Dirty = true })
						toggleRow(c, tokens, txt("展开时显示提示", "Show confirmation"), &model.ShowHud, func() { model.Dirty = true })
						ui.Column(c).FillWidth().Gap(theme.SpaceSM).Children(func() {
							ui.Text(c, txt("片段内容", "Snippet Content")).FontSize(theme.FormLabelFont).FontWeight(500).TextColor(tokens.TextSecondary)
							ui.Column(c).FillWidth().Radius(theme.RowRadius).Background(tokens.CardFill).
								Border(1, tokens.CardStroke).Clip().Children(func() {
								ui.TextAreaBufferBase(c, model.Body).Height(180).Padding(theme.SpaceLG, theme.SpaceXL).FontSize(theme.BodyFont).
									Label(txt("片段内容", "Snippet body")).OnChange(func() { model.Dirty = true })
							})
							// Quick-insert placeholder chips.
							ui.Row(c).FillWidth().Wrap().Gap(theme.SpaceXS).Children(func() {
								for _, token := range insertTokens {
									tok := token
									chip := ui.ButtonBase(c).Height(22).Padding(0, theme.SpaceMD).Center().
										Radius(theme.KeyCapRadius).Border(1, tokens.CardStroke).Cursor(ui.CursorPointer).Label(tok)
									bg := tokens.CardFill
									if chip.Pressed() {
										bg = tokens.ControlPress
									} else if chip.Hovered() {
										bg = tokens.ControlHover
									}
									chip.Background(chip.AnimateColor("tok-chip", bg, theme.HoverAnim())).Children(func() {
										ui.Text(c, tok).Font(theme.MonospaceFont).FontSize(theme.KeyCapFont).TextColor(tokens.TextSecondary).SingleLine()
									})
									if chip.Clicked() {
										model.Body.Set(model.Body.String() + tok)
										model.Dirty = true
									}
								}
							})
						})
					}

					// Unified ShortcutRecorder row.
					fieldRow(c, tokens, txt("全局快捷键", "Shortcut"), func() {
						components.ShortcutRecorder(c, tokens, components.ShortcutRecorderOptions{
							Key:           "editor-hotkey",
							Value:         model.Hotkey,
							Recording:     model.Recording,
							Placeholder:   txt("录制快捷键", "Record shortcut"),
							RecordingHint: txt("按下组合键…", "Type chord…"),
							ClearTooltip:  txt("清除快捷键", "Clear shortcut"),
							Width:         160,
							OnStart: func() {
								if callbacks.SetRecording != nil {
									callbacks.SetRecording(true)
								}
							},
							OnCancel: func() {
								if callbacks.SetRecording != nil {
									callbacks.SetRecording(false)
								}
							},
							OnCapture: func(accel string) {
								if callbacks.Captured != nil {
									callbacks.Captured(accel)
								}
							},
							OnClear: func() {
								if callbacks.Captured != nil {
									callbacks.Captured("")
								}
							},
						})
					})

					if model.Error != "" {
						ui.Row(c).FillWidth().Padding(theme.SpaceMD, theme.SpaceXL).Gap(theme.SpaceSM).AlignItems(ui.Center).
							Radius(theme.BarControlRadius).Background(tokens.DestructiveSoft).Children(func() {
							ui.Icon(c, icons.Glyph("alert-triangle")).Size(14, 14).TextColor(tokens.Destructive)
							ui.Text(c, model.Error).FontSize(theme.TrailingFont).TextColor(tokens.Destructive).Grow(1)
						})
					}

					components.Hairline(c, tokens)

					// Footer action bar: Destructive Delete leading, Cancel + Primary Save trailing.
					ui.Row(c).FillWidth().Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
						if model.ID != "" && callbacks.Delete != nil {
							delBtn := components.ModalActionButton(c, tokens, components.DialogAction{
								Label: txt("删除", "Delete"),
								Role:  components.DialogRoleDestructive,
							}, false)
							if delBtn.Clicked() {
								callbacks.Delete()
							}
						}
						ui.Spacer(c).Grow(1)
						cancelBtn := components.ModalActionButton(c, tokens, components.DialogAction{
							Label: txt("取消", "Cancel"),
							Role:  components.DialogRoleCancel,
						}, false)
						if cancelBtn.Clicked() && callbacks.Cancel != nil {
							callbacks.Cancel()
						}
						saveBtn := components.ModalActionButton(c, tokens, components.DialogAction{
							Label: txt("保存", "Save"),
							Role:  components.DialogRolePrimary,
						}, false)
						if saveBtn.Clicked() && callbacks.Save != nil {
							callbacks.Save()
						}
					})
				})
			})
	})
	if dlg.Valid() && dlg.Dismissed() && callbacks.Cancel != nil {
		callbacks.Cancel()
	}
}

func kindGlyph(kind Kind) *ui.SVG {
	switch kind {
	case Command:
		return icons.Glyph("terminal")
	case Quicklink:
		return icons.Glyph("link")
	default:
		return icons.Glyph("snippet")
	}
}

func title(kind Kind, isNew, chinese bool) string {
	if chinese {
		switch kind {
		case Command:
			if isNew {
				return "新建命令"
			}
			return "编辑命令"
		case Quicklink:
			if isNew {
				return "新建快捷链接"
			}
			return "编辑快捷链接"
		default:
			if isNew {
				return "新建片段"
			}
			return "编辑片段"
		}
	}
	switch kind {
	case Command:
		if isNew {
			return "New Command"
		}
		return "Edit Command"
	case Quicklink:
		if isNew {
			return "New Quicklink"
		}
		return "Edit Quicklink"
	default:
		if isNew {
			return "New Snippet"
		}
		return "Edit Snippet"
	}
}

func subtitle(kind Kind, chinese bool) string {
	if chinese {
		switch kind {
		case Command:
			return "配置命令行动作、执行确认与全局快捷键。"
		case Quicklink:
			return "配置支持动态占位符的链接或本地路径。"
		default:
			return "编写可复用模板正文与自动展开关键词。"
		}
	}
	switch kind {
	case Command:
		return "Configure a custom shell command, confirmation prompt, and shortcut."
	case Quicklink:
		return "Configure a reusable URL or path with dynamic placeholders."
	default:
		return "Author reusable text content with an optional auto-expand keyword."
	}
}

func fieldRow(c *ui.Context, tokens theme.Tokens, label string, control func()) {
	ui.Row(c).FillWidth().Gap(theme.SpaceXL).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(theme.FormLabelFont).FontWeight(500).TextColor(tokens.TextSecondary).Width(116).SingleLine()
		ui.Row(c).Grow(1).AlignItems(ui.Center).Children(control)
	})
}

func toggleRow(c *ui.Context, tokens theme.Tokens, label string, value *bool, changed func()) {
	fieldRow(c, tokens, label, func() {
		if ui.Switch(c, value).Changed() {
			changed()
		}
	})
}

// FormatAccelerator delegates to components.FormatAccelerator for a single
// source of truth across settings and form editors.
func FormatAccelerator(mods ui.Modifiers, key ui.Key) (string, bool) {
	return components.FormatAccelerator(mods, key)
}
