package palette

import (
	"fmt"
	"strings"

	"github.com/YYHCOPPOLO/wincast/go/internal/ui/components"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

type Definition struct {
	Word, Phonetic string
	Badges         []string
	Sections       []DefinitionSection
}

type DefinitionSection struct{ Label, Text string }

func (v *View) dictionaryBody(c *ui.Context, tokens theme.Tokens) {
	if v.Definition == nil {
		if v.DictionaryLoading {
			ui.Column(c).Grow(1).Fill().Center().Gap(theme.SpaceMD).Children(func() {
				ui.Spinner(c).Size(18, 18)
				ui.Text(c, v.Text("正在查询词典…", "Looking up word…")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary).Role(ui.RoleStatus)
			})
			return
		}
		if len(v.Suggestions) == 0 {
			title := v.Text("查询词典", "Dictionary")
			subtitle := v.Text("输入英文单词即可即时查看音标、词性与释义", "Type an English word to inspect phonetics and definitions")
			if strings.TrimSpace(v.Query) != "" {
				title = v.Text("没有找到词条", "No entry found")
				subtitle = v.Text("检查拼写或尝试输入词根", "Check spelling or try the base form of the word")
			}
			if v.DictionaryError != "" {
				title = v.Text("词典不可用", "Dictionary unavailable")
				subtitle = v.DictionaryError
			}
			components.EmptyState(c, tokens, components.EmptyStateOptions{
				Icon:     icons.Glyph("book"),
				Title:    title,
				Subtitle: subtitle,
			})
			return
		}
		// Not found, with wrapping spelling suggestion chips.
		ui.Scroll(c).Grow(1).TrackScroll(&v.dictionaryScroll).Children(func() {
			ui.Column(c).FillWidth().Padding(theme.SpaceXXL, theme.SpaceXXL).Gap(theme.SpaceXL).Children(func() {
				ui.Row(c).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
					ui.Row(c).Size(32, 32).Center().Radius(theme.BarControlRadius).Background(tokens.ControlSurface).Role(ui.RoleNone).Children(func() {
						ui.Icon(c, icons.Glyph("book")).Size(16, 16).TextColor(tokens.TextSecondary)
					})
					ui.Column(c).Gap(2).Children(func() {
						ui.Text(c, v.Text("没有找到精确词条", "No exact dictionary entry")).
							FontSize(theme.PanelTitleFont).FontWeight(600).TextColor(tokens.Text)
						ui.Text(c, v.Text("点击下方相近拼写立即查询", "Click a suggestion below to look it up")).
							FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary)
					})
				})
				ui.Column(c).FillWidth().Gap(theme.SpaceMD).Children(func() {
					ui.Text(c, v.Text("你是不是想找", "Did you mean")).
						FontSize(theme.SectionFont).FontWeight(600).TextColor(tokens.TextSecondary)
					ui.Row(c).FillWidth().Wrap().Gap(theme.SpaceSM).Children(func() {
						for _, suggestion := range v.Suggestions {
							chip := ui.ButtonBase(c).Height(theme.BarButtonHeight).Padding(0, theme.SpaceXL).
								Center().Radius(theme.BarButtonHeight / 2).Cursor(ui.CursorPointer).Label(suggestion)
							target := tokens.ControlSurface
							if chip.Pressed() {
								target = tokens.ControlPress
							} else if chip.Hovered() {
								target = tokens.ControlHover
							}
							chip.Background(chip.AnimateColor("dict-sug", target, theme.HoverAnim())).
								Border(1, tokens.CardStroke).
								Children(func() {
									ui.Text(c, suggestion).FontSize(theme.RowFont).FontWeight(500).TextColor(tokens.Text).SingleLine()
								})
							if chip.Clicked() {
								v.SetQuery(suggestion)
							}
						}
					})
				})
			})
		})
		return
	}

	ui.Scroll(c).Grow(1).TrackScroll(&v.dictionaryScroll).Children(func() {
		ui.Column(c).FillWidth().Padding(theme.SpaceXL, theme.SpaceXXL, theme.SpaceXXL, theme.SpaceXXL).Gap(14).Selectable().Children(func() {
			// Word head + phonetic pill + micro-pill badges.
			ui.Column(c).FillWidth().Gap(theme.SpaceMD).Children(func() {
				ui.Row(c).FillWidth().Wrap().Gap(theme.SpaceLG).AlignItems(ui.Center).Children(func() {
					ui.Text(c, v.Definition.Word).FontSize(theme.HeadingFont).FontWeight(700).
						TextColor(tokens.Text).Role(ui.RoleHeading)
					if v.Definition.Phonetic != "" {
						ui.Row(c).Padding(theme.SpaceXS, theme.SpaceMD).Radius(theme.BarButtonHeight / 2).
							Background(tokens.ControlSurface).Children(func() {
							ui.Text(c, v.Definition.Phonetic).Font(theme.MonospaceFont).
								FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary).SingleLine()
						})
					}
				})
				if len(v.Definition.Badges) > 0 {
					ui.Row(c).FillWidth().Wrap().Gap(theme.SpaceSM).Children(func() {
						for idx, badge := range v.Definition.Badges {
							bg, fg := dictionaryBadgeColors(tokens, idx)
							ui.Row(c).Padding(theme.SpaceXXS, theme.SpaceMD).Radius(theme.KeyCapRadius).
								Background(bg).Children(func() {
								ui.Text(c, badge).FontSize(theme.CaptionFont).FontWeight(500).TextColor(fg).SingleLine()
							})
						}
					})
				}
			})

			// Definition sections as crisp structured cards.
			for _, section := range v.Definition.Sections {
				if strings.TrimSpace(section.Text) == "" {
					continue
				}
				ui.Column(c).FillWidth().Padding(theme.SpaceXL, 14).Gap(theme.SpaceSM).
					Radius(theme.CardRadius).Background(tokens.CardFill).Border(1, tokens.CardStroke).
					Children(func() {
						ui.Text(c, section.Label).FontSize(theme.SectionFont).FontWeight(600).
							TextColor(tokens.TextSecondary).Role(ui.RoleHeading)
						ui.Text(c, section.Text).FontSize(theme.RowFont).TextColor(tokens.Text)
					})
			}
		})
	})
}

func dictionaryBadgeColors(tokens theme.Tokens, index int) (ui.Color, ui.Color) {
	switch index % 3 {
	case 0:
		return tokens.AccentSoft, tokens.PrimaryAction
	case 1:
		return tokens.GreenSoft, tokens.Success
	default:
		return tokens.ControlSurface, tokens.TextSecondary
	}
}

func (v *View) CopyText() string {
	// A native menu can run before Changed has rebuilt the view. Invalidate
	// an old definition before deciding what the current input can copy.
	v.syncQuery(v.inputText.String())
	if v.Mode != ModeDictionary || v.Definition == nil {
		return v.Query
	}
	var text strings.Builder
	text.WriteString(v.Definition.Word)
	if v.Definition.Phonetic != "" {
		fmt.Fprintf(&text, "  %s", v.Definition.Phonetic)
	}
	if len(v.Definition.Badges) > 0 {
		fmt.Fprintf(&text, "\n%s", strings.Join(v.Definition.Badges, " · "))
	}
	for _, section := range v.Definition.Sections {
		if section.Text != "" {
			fmt.Fprintf(&text, "\n\n%s\n%s", section.Label, section.Text)
		}
	}
	return text.String()
}
