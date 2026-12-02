package palette

import (
	"fmt"

	"github.com/YYHCOPPOLO/wincast/go/internal/domain"
	"github.com/YYHCOPPOLO/wincast/go/internal/domain/template"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/components"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

// ArgumentForm is one captured argument prompt. Answers follow the spec order
// and are committed one field at a time because the palette has one input.
type ArgumentForm struct {
	Entry     domain.Application
	Specs     []template.Argument
	Values    []string
	Index     int
	Choice    int
	Problem   string
	Extension bool
}

// SetModeArguments starts collecting the arguments a template still needs.
func (v *View) SetModeArguments(entry domain.Application, specs []template.Argument) bool {
	if len(specs) == 0 {
		return false
	}
	if v.Mode == ModeLauncher {
		v.launcherQuery = v.Query
	}
	v.Mode = ModeArguments
	v.Query = ""
	v.inputText.Set("")
	v.Argument = &ArgumentForm{
		Entry:  entry,
		Specs:  append([]template.Argument(nil), specs...),
		Values: make([]string, len(specs)),
	}
	v.argumentList.Selected = nil
	v.argumentList.ScrollIntoView(0)
	v.Input.Focus()
	return true
}

func (v *View) InArguments() bool { return v.Mode == ModeArguments }

// ArgumentValues returns the answers once every field has been committed.
func (v *View) ArgumentValues() []string {
	if v.Argument == nil {
		return nil
	}
	return append([]string(nil), v.Argument.Values...)
}

func (v *View) cancelArguments() {
	v.Argument = nil
	v.launcherQuery = ""
	v.SetModeLauncher()
}

func (v *View) argumentCurrent() *template.Argument {
	if v.Argument == nil || v.Argument.Index < 0 || v.Argument.Index >= len(v.Argument.Specs) {
		return nil
	}
	return &v.Argument.Specs[v.Argument.Index]
}

func (v *View) argumentCommit() {
	form := v.Argument
	if form == nil {
		return
	}
	value := v.Query
	if options := form.Specs[form.Index].Options; len(options) > 0 {
		choice := form.Choice
		if choice < 0 || choice >= len(options) {
			choice = 0
		}
		value = options[choice]
	}
	form.Values[form.Index] = value
	if form.Index+1 < len(form.Specs) {
		form.Index++
		form.Choice = 0
		form.Problem = ""
		v.Query = ""
		v.inputText.Set("")
		v.argumentList.ScrollIntoView(form.Index)
		return
	}
	entry := form.Entry
	values := append([]string(nil), form.Values...)
	v.Argument = nil
	v.Query = ""
	v.inputText.Set("")
	v.launcherQuery = ""
	v.Mode = ModeLauncher
	v.Filter()
	if form.Extension && v.callbacks.SubmitExtensionArguments != nil {
		v.callbacks.SubmitExtensionArguments(entry, values)
	} else if v.callbacks.SubmitArguments != nil {
		v.callbacks.SubmitArguments(entry, values)
	}
	v.Input.Focus()
}

func (v *View) argumentStepBack() {
	form := v.Argument
	if form == nil || form.Index == 0 {
		return
	}
	form.Index--
	form.Choice = 0
	v.Query = form.Values[form.Index]
	v.inputText.Set(v.Query)
	v.argumentList.ScrollIntoView(form.Index)
}

func (v *View) argumentMoveChoice(step int) {
	form := v.Argument
	if form == nil {
		return
	}
	options := form.Specs[form.Index].Options
	if len(options) == 0 {
		return
	}
	form.Choice = max(0, min(form.Choice+step, len(options)-1))
}

func (v *View) argumentChoose(option int) {
	form := v.Argument
	if form == nil {
		return
	}
	options := form.Specs[form.Index].Options
	if option < 0 || option >= len(options) {
		return
	}
	form.Choice = option
	v.Query = options[option]
	v.inputText.Set(v.Query)
}

func (v *View) argumentsBody(c *ui.Context, tokens theme.Tokens) {
	form := v.Argument
	if form == nil {
		return
	}
	current := form.Specs[form.Index]

	// Top summary row: target name + step progress pill + filled argument chips.
	ui.Column(c).FillWidth().Padding(theme.SpaceSM, theme.SpaceMD*2).Gap(theme.SpaceSM).Children(func() {
		ui.Row(c).FillWidth().Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
			ui.Text(c, form.Entry.Name).FontSize(theme.SectionFont).FontWeight(600).
				TextColor(tokens.TextSecondary).Grow(1).SingleLine().Role(ui.RoleHeading)
			ui.Row(c).Padding(theme.SpaceXXS, theme.SpaceMD).Radius(theme.BarButtonHeight / 2).
				Background(tokens.AccentSoft).Children(func() {
				progress := fmt.Sprintf(v.Text("步骤 %d / %d", "Step %d / %d"), form.Index+1, len(form.Specs))
				ui.Text(c, progress).FontSize(theme.KeyCapFont).FontWeight(600).
					TextColor(tokens.PrimaryAction).SingleLine()
			})
		})
		if form.Index > 0 {
			ui.Row(c).FillWidth().Wrap().Gap(theme.SpaceSM).Children(func() {
				for idx := 0; idx < form.Index; idx++ {
					val := form.Values[idx]
					if val == "" {
						val = "—"
					}
					ui.Row(c).Padding(theme.SpaceXXS, theme.SpaceMD).Gap(theme.SpaceXS).
						AlignItems(ui.Center).Radius(theme.KeyCapRadius).
						Background(tokens.CardFill).Border(1, tokens.CardStroke).
						Children(func() {
							ui.Icon(c, icons.Glyph("check")).Size(11, 11).TextColor(tokens.Success)
							ui.Text(c, form.Specs[idx].Name+":").FontSize(theme.CaptionFont).TextColor(tokens.TextTertiary).SingleLine()
							ui.Text(c, val).FontSize(theme.CaptionFont).FontWeight(500).TextColor(tokens.Text).SingleLine()
						})
				}
			})
		}
	})

	ui.Scroll(c).Grow(1).Children(func() {
		ui.Column(c).FillWidth().Padding(theme.SpaceXS, theme.SpaceMD, theme.SpaceXL, theme.SpaceMD).Gap(2).Children(func() {
			components.SectionHeader(c, tokens, v.Text("参数步骤", "Arguments"), true)
			for index, spec := range form.Specs {
				subtitle := form.Values[index]
				if subtitle == "" && index > form.Index {
					subtitle = v.Text("待填写", "Pending")
				} else if index == form.Index && subtitle == "" {
					subtitle = v.Text("正在输入…", "Current field")
				}
				rowSpec := components.Row{
					Title:    spec.Name,
					Subtitle: subtitle,
					Selected: index == form.Index,
					Badge:    specOptionsBadge(len(spec.Options), v.Chinese),
				}
				switch {
				case index < form.Index:
					rowSpec.GlyphIcon = icons.Glyph("check")
					rowSpec.Tint = tokens.GreenSoft
					rowSpec.GlyphColor = tokens.Success
				case index == form.Index:
					rowSpec.GlyphIcon = icons.Glyph("chevron-right")
					rowSpec.Tint = tokens.AccentSoft
					rowSpec.GlyphColor = tokens.PrimaryAction
				default:
					rowSpec.Fallback = fmt.Sprintf("%d", index+1)
				}
				components.ResultRow(c, tokens, rowSpec)
			}

			if len(current.Options) > 0 {
				components.SectionHeader(c, tokens, v.Text("可选项", "Options"), false)
				for index, option := range current.Options {
					selected := index == form.Choice
					idx := index
					optRow := ui.Row(c).Height(theme.RowHeight).Padding(theme.SpaceSM, theme.SpaceMD).
						Gap(theme.SpaceLG).AlignItems(ui.Center).Radius(theme.RowRadius).
						Cursor(ui.CursorPointer).Role(ui.RoleButton).
						OnClick(func() { v.argumentChoose(idx) })
					target := ui.Transparent
					if selected {
						target = tokens.Selection
					} else if optRow.Hovered() {
						target = tokens.RowHover
					}
					optRow.Background(optRow.AnimateColor("arg-opt", target, theme.HoverAnim())).Children(func() {
						ui.Row(c).Size(theme.ResultRowIcon, theme.ResultRowIcon).Center().Children(func() {
							if selected {
								ui.Icon(c, icons.Glyph("check")).Size(15, 15).TextColor(tokens.PrimaryAction)
							} else {
								ui.Box(c).Size(6, 6).Radius(3).Background(tokens.Border)
							}
						})
						ui.Text(c, option).FontSize(theme.RowFont).TextColor(tokens.Text).Grow(1).SingleLine()
					})
				}
			}

			if form.Problem != "" {
				ui.Row(c).FillWidth().Padding(theme.SpaceMD, theme.SpaceXL).Gap(theme.SpaceMD).
					AlignItems(ui.Center).Radius(theme.CardRadius).Background(tokens.DestructiveSoft).Children(func() {
					ui.Icon(c, icons.Glyph("alert-triangle")).Size(14, 14).TextColor(tokens.Destructive)
					ui.Text(c, form.Problem).FontSize(theme.TrailingFont).TextColor(tokens.Destructive).Grow(1)
				})
			}
		})
	})
}

func specOptionsBadge(count int, chinese bool) string {
	if count == 0 {
		return ""
	}
	if chinese {
		return fmt.Sprintf("%d 个选项", count)
	}
	return fmt.Sprintf("%d options", count)
}
