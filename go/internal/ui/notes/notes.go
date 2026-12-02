// Package notes draws the floating notes window. It owns display state only;
// filesystem work stays in the app and storage layers.
package notes

import (
	"fmt"
	"time"

	"github.com/YYHCOPPOLO/wincast/go/internal/ui/components"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

// Row is one switcher result.
type Row struct {
	ID       string
	Title    string
	Modified time.Time
}

type Callbacks struct {
	Search     func(query string) []Row
	Select     func(id string)
	Create     func()
	Delete     func(id string)
	Save       func()
	OpenFolder func()
	Hide       func()
	Edited     func()
}

// View is UI-thread-owned note state. Body is the canonical Markdown source.
type View struct {
	Chinese   bool
	Title     string
	Status    string
	Dirty     bool
	Count     int
	HasNote   bool
	Switcher  bool
	Query     string
	Results   []Row
	Chosen    int
	focusBody bool

	Body        *ui.TextBuffer
	queryHandle ui.Handle
	list        ui.ListState
	callbacks   Callbacks
}

func New(chinese bool, callbacks Callbacks) *View {
	return &View{Chinese: chinese, Body: ui.NewTextBuffer(""), Chosen: -1, callbacks: callbacks}
}

func (v *View) Text(zh, en string) string {
	if v.Chinese {
		return zh
	}
	return en
}

// SetNote replaces the literal source and clears the edit marker.
func (v *View) SetNote(title, body string, count int) {
	v.Title = title
	v.HasNote = true
	v.Dirty = false
	v.Count = count
	v.Body.Set(body)
	v.focusBody = true
}

func (v *View) ClearNote() {
	v.Title = ""
	v.HasNote = false
	v.Dirty = false
	v.Count = 0
	v.Body.Set("")
}

// OpenSwitcher lists notes and focuses the query field.
func (v *View) OpenSwitcher(rows []Row) {
	v.Switcher = true
	v.Query = ""
	v.Results = rows
	v.Chosen = -1
	if len(rows) > 0 {
		v.Chosen = 0
	}
	v.list.ScrollIntoView(0)
}

func (v *View) CloseSwitcher() { v.Switcher = false }

// FocusQuery enters the switcher search field after the frame that built it.
func (v *View) FocusQuery() { v.queryHandle.Focus() }

func (v *View) Render(c *ui.Context) {
	tokens := theme.ForContext(c)
	c.SetTheme(tokens.Theme())
	// The note switcher's ResultList temporarily changes the widget theme,
	// which resets the root too; the window surface must be applied last.
	defer c.Root().Background(tokens.PanelBackground(c.Vibrancy()))
	c.OnShortcut(ui.Ctrl, ui.KeyN, v.callbacks.Create)
	c.OnShortcut(ui.Ctrl, ui.KeyP, v.toggleSwitcher)
	c.OnShortcut(ui.Ctrl, ui.KeyO, v.callbacks.OpenFolder)
	c.OnShortcut(0, ui.KeyEscape, v.escape)
	c.OnShortcut(ui.Ctrl, ui.KeyS, v.callbacks.Save)

	ui.Column(c).Fill().Children(func() {
		// Titlebar aligned to Tinycast Notes: fixed status slot on the left,
		// centered clickable title opening the switcher, and compact glass icon
		// capsule on the right.
		ui.Row(c).Height(theme.NoteTitlebar).Padding(theme.SpaceMD, theme.SpaceXL+2).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
			// Fixed-width leading status slot keeps the title centered.
			ui.Row(c).Width(104).AlignItems(ui.Center).Children(func() {
				if v.Status != "" {
					ui.Text(c, v.Status).FontSize(theme.KeyCapFont).TextColor(tokens.TextTertiary).SingleLine().Role(ui.RoleStatus)
				}
			})

			// Centered clickable title opens or closes the switcher.
			ui.Row(c).Grow(1).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				title := v.Title
				if title == "" {
					title = v.Text("笔记", "Notes")
				}
				titleBtn := components.BarButton(c, tokens, components.BarButtonOptions{
					Chrome:   components.BarButtonCapsule,
					Selected: v.Switcher,
					Tooltip:  v.Text("切换笔记 (Ctrl+P)", "Switch note (Ctrl+P)"),
					Label:    title,
				}, func() {
					ui.Icon(c, icons.Glyph("note")).Size(13, 13).TextColor(tokens.TextSecondary)
					ui.Text(c, title).FontSize(theme.RowFont).FontWeight(600).TextColor(tokens.Text).SingleLine()
					if v.Dirty {
						ui.Box(c).Size(6, 6).Radius(3).Background(tokens.Amber)
					}
					ui.Icon(c, icons.Glyph("chevron-down")).Size(11, 11).TextColor(tokens.TextTertiary)
				})
				if titleBtn.Clicked() {
					v.toggleSwitcher()
				}
			})

			// Right compact frosted glass icon capsule (New / Browse / Folder).
			ui.Row(c).Width(104).Justify(ui.End).AlignItems(ui.Center).Children(func() {
				ui.Row(c).
					Height(theme.MenuButton).
					Padding(0, theme.SpaceXS).
					Gap(theme.SpaceXXS).
					AlignItems(ui.Center).
					Radius(theme.MenuButton / 2).
					Background(tokens.GlassPillFill).
					Border(1, tokens.GlassPillBorder).
					Children(func() {
						if components.BarButton(c, tokens, components.BarButtonOptions{
							Chrome:  components.BarButtonCapsule,
							Compact: true,
							Tooltip: v.Text("新建笔记 (Ctrl+N)", "New note (Ctrl+N)"),
							Label:   v.Text("新建笔记", "New note"),
						}, func() {
							ui.Icon(c, icons.Glyph("plus")).Size(14, 14).TextColor(tokens.TextSecondary)
						}).Clicked() {
							v.callbacks.Create()
						}
						if components.BarButton(c, tokens, components.BarButtonOptions{
							Chrome:   components.BarButtonCapsule,
							Compact:  true,
							Selected: v.Switcher,
							Tooltip:  v.Text("浏览笔记 (Ctrl+P)", "Browse notes (Ctrl+P)"),
							Label:    v.Text("浏览笔记", "Browse notes"),
						}, func() {
							ui.Icon(c, icons.Glyph("search")).Size(13, 13).TextColor(tokens.TextSecondary)
						}).Clicked() {
							v.toggleSwitcher()
						}
						if components.BarButton(c, tokens, components.BarButtonOptions{
							Chrome:  components.BarButtonCapsule,
							Compact: true,
							Tooltip: v.Text("打开笔记目录 (Ctrl+O)", "Reveal notes folder (Ctrl+O)"),
							Label:   v.Text("打开笔记文件夹", "Open notes folder"),
						}, func() {
							ui.Icon(c, icons.Glyph("folder")).Size(13, 13).TextColor(tokens.TextSecondary)
						}).Clicked() {
							v.callbacks.OpenFolder()
						}
					})
			})
		})

		components.Hairline(c, tokens)

		if v.Switcher {
			v.switcher(c, tokens)
			return
		}
		if !v.HasNote {
			v.empty(c, tokens)
			return
		}
		editor := ui.TextAreaBufferBase(c, v.Body).Grow(1).Padding(14, 18).FontSize(14).
			TextColor(tokens.NoteText).SelectionColor(tokens.TextSelection).
			Label(v.Text("笔记内容", "Note content")).OnChange(v.edited)
		if v.focusBody {
			editor = editor.AutoFocus()
			v.focusBody = false
		}
		ui.Row(c).Height(theme.NoteFooterHeight).Padding(0, 18).Gap(theme.SpaceMD).AlignItems(ui.Center).
			BorderWidth(1, 0, 0, 0).BorderColor(tokens.Line2).Children(func() {
			ui.Text(c, v.countLabel()).Font(theme.MonospaceFont).FontSize(theme.KeyCapFont).TextColor(tokens.TextTertiary).Grow(1)
			ui.Row(c).Gap(theme.SpaceXS).AlignItems(ui.Center).Children(func() {
				dotColor := tokens.Success
				saveLabel := v.Text("已自动保存", "Saved")
				if v.Dirty {
					dotColor = tokens.Amber
					saveLabel = v.Text("编辑中…", "Editing…")
				}
				ui.Box(c).Size(6, 6).Radius(3).Background(dotColor)
				ui.Text(c, saveLabel).FontSize(theme.KeyCapFont).TextColor(tokens.TextTertiary)
			})
		})
	})
}

func (v *View) edited() { v.callbacks.Edited() }

func (v *View) switcher(c *ui.Context, tokens theme.Tokens) {
	ui.Row(c).Padding(theme.SpaceLG, 16).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
		ui.Row(c).FillWidth().Height(34).Padding(0, theme.SpaceLG).Gap(theme.SpaceMD).AlignItems(ui.Center).
			Radius(theme.BarControlRadius).Background(tokens.ControlSurface).Border(1, tokens.CardStroke).Children(func() {
			ui.Icon(c, icons.Glyph("search")).Size(14, 14).TextColor(tokens.TextTertiary)
			if ui.TextInputBase(c, &v.Query).Bind(&v.queryHandle).Grow(1).FontSize(theme.RowFont).
				Placeholder(v.Text("搜索笔记标题…", "Search notes…")).
				Label(v.Text("搜索笔记", "Search notes")).Changed() {
				v.Results = v.callbacks.Search(v.Query)
				v.Chosen = -1
				if len(v.Results) > 0 {
					v.Chosen = 0
				}
				v.list.ScrollIntoView(0)
			}
		})
	})

	if len(v.Results) == 0 {
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:        icons.Glyph("note"),
			Title:       v.Text("没有匹配的笔记", "No matching notes"),
			Subtitle:    v.Text("按 Ctrl+N 新建一篇 Markdown 笔记", "Press Ctrl+N to create a new Markdown note"),
			ActionLabel: v.Text("新建笔记", "New Note"),
			OnAction:    v.callbacks.Create,
		})
		return
	}

	v.list.Selected = &v.Chosen
	v.list.Key = func(i int) any { return v.Results[i].ID }
	v.list.Label = func(i int) string { return v.Results[i].Title }
	list := components.ResultList(c, tokens, &v.list, len(v.Results), func(i int) {
		item := v.Results[i]
		trailing := ""
		if !item.Modified.IsZero() {
			trailing = item.Modified.Format("01-02 15:04")
		}
		components.ResultRow(c, tokens, components.Row{
			GlyphIcon: icons.Glyph("note"),
			Title:     item.Title,
			Trailing:  trailing,
			Selected:  i == v.Chosen,
		})
	}).Grow(1).Padding(0, theme.SpaceMD).Label(v.Text("笔记列表", "Notes"))
	if list.Submitted() {
		v.choose(v.Chosen)
	}

	if v.Chosen >= 0 && v.Chosen < len(v.Results) {
		ui.Row(c).FillWidth().Padding(theme.SpaceMD, 16).Gap(theme.SpaceMD).AlignItems(ui.Center).
			BorderWidth(1, 0, 0, 0).BorderColor(tokens.Line2).Children(func() {
			id := v.Results[v.Chosen].ID
			delBtn := components.ModalActionButton(c, tokens, components.DialogAction{
				Label: v.Text("删除", "Delete"),
				Role:  components.DialogRoleDestructive,
			}, false)
			if delBtn.Clicked() {
				v.callbacks.Delete(id)
			}
			ui.Spacer(c).Grow(1)
			openBtn := components.ModalActionButton(c, tokens, components.DialogAction{
				Label: v.Text("打开笔记", "Open Note"),
				Role:  components.DialogRolePrimary,
			}, false)
			if openBtn.Clicked() {
				v.choose(v.Chosen)
			}
		})
	}
}

func (v *View) empty(c *ui.Context, tokens theme.Tokens) {
	components.EmptyState(c, tokens, components.EmptyStateOptions{
		Icon:        icons.Glyph("note"),
		Title:       v.Text("还没有笔记", "No notes yet"),
		Subtitle:    v.Text("随时记录想法、会议纪要或 Markdown 草稿，自动保存到本地", "Jot down quick ideas or Markdown drafts with instant local autosave"),
		ActionLabel: v.Text("新建笔记", "Create Note"),
		OnAction:    v.callbacks.Create,
	})
}

func (v *View) choose(index int) {
	if index < 0 || index >= len(v.Results) {
		return
	}
	v.callbacks.Select(v.Results[index].ID)
}

func (v *View) openSwitcher() {
	if v.callbacks.Search == nil {
		return
	}
	v.OpenSwitcher(v.callbacks.Search(""))
	v.queryHandle.Focus()
}

func (v *View) toggleSwitcher() {
	if v.Switcher {
		v.CloseSwitcher()
		return
	}
	v.openSwitcher()
}

func (v *View) escape() {
	if v.Switcher {
		v.Switcher = false
		return
	}
	if v.callbacks.Hide != nil {
		v.callbacks.Hide()
	}
}

func (v *View) countLabel() string {
	return fmt.Sprintf(v.Text("%d 字符", "%d chars"), v.Count)
}
