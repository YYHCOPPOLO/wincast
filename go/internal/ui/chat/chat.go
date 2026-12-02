// Package chat paints the AI transcript. The transcript follows its tail
// unless the user has scrolled up, and assistant Markdown is rendered by the
// native MyGo Markdown view.
package chat

import (
	"math"
	"strings"

	domainai "github.com/YYHCOPPOLO/wincast/go/internal/domain/ai"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/components"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// The options pointer must stay stable across frames so a streaming message
// keeps its parse when it becomes complete.
var renderOptions = &markdown.Options{ShareSelection: true, WrapCode: true}

// BodyOptions carries optional display metadata and actions for the chat view.
type BodyOptions struct {
	ModelLabel string
	OnCopy     func(string)
}

func Body(c *ui.Context, tokens theme.Tokens, messages []domainai.ChatMessage, notice string, thinking, streaming, chinese bool, scroll *ui.ScrollState, opts ...BodyOptions) {
	var opt BodyOptions
	if len(opts) > 0 {
		opt = opts[0]
	}
	if scroll.Y >= scroll.MaxY {
		scroll.Y = math.MaxFloat32
	}
	if len(messages) == 0 && notice == "" && !thinking {
		title := "Ask anything"
		subtitle := "Type a question above and press Enter, or pick a model in the header."
		if chinese {
			title = "随时提问"
			subtitle = "在上方输入问题后按 Enter 发送，也可在右上角切换 AI 模型。"
		}
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:     icons.Glyph("sparkles"),
			Title:    title,
			Subtitle: subtitle,
		})
		return
	}
	ui.Scroll(c).Grow(1).TrackScroll(scroll).Selectable().Children(func() {
		ui.Column(c).FillWidth().Padding(theme.SpaceXL, theme.SpaceXXL, theme.SpaceXXXL, theme.SpaceXXL).Gap(14).Children(func() {
			for index, message := range messages {
				messageRow(c, tokens, message, index == len(messages)-1 && streaming, chinese, opt)
			}
			if thinking {
				ui.Row(c).Gap(theme.SpaceMD).AlignItems(ui.Center).Padding(theme.SpaceXS, 0).Children(func() {
					ui.Spinner(c).Size(14, 14)
					label := "Thinking…"
					if chinese {
						label = "正在思考…"
					}
					ui.Text(c, label).FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary)
				})
			}
			if notice != "" {
				ui.Row(c).FillWidth().Padding(theme.SpaceMD, theme.SpaceXL).Gap(theme.SpaceMD).
					AlignItems(ui.Center).Radius(theme.CardRadius).
					Background(tokens.DestructiveSoft).Border(1, tokens.Destructive.Alpha(0.28)).
					Children(func() {
						ui.Icon(c, icons.Glyph("alert-triangle")).Size(14, 14).TextColor(tokens.Destructive)
						ui.Text(c, notice).FontSize(theme.TrailingFont).TextColor(tokens.Destructive).Grow(1)
					})
			}
		})
	})
}

func messageRow(c *ui.Context, tokens theme.Tokens, message domainai.ChatMessage, live, chinese bool, opt BodyOptions) {
	if message.Role == domainai.ChatUser {
		ui.Column(c).
			AlignSelf(ui.End).
			AlignItems(ui.Start).
			MaxWidthPercent(80).
			Padding(theme.SpaceMD, 14).
			Radius(14).
			Background(tokens.AccentSoft).
			Border(1, tokens.Accent.Alpha(0.22)).
			Children(func() {
				ui.Text(c, message.Text).FontSize(theme.RowFont).TextColor(tokens.Text)
			})
		return
	}

	ui.Column(c).FillWidth().Gap(theme.SpaceSM).Children(func() {
		ui.Row(c).FillWidth().Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Size(18, 18).Center().Radius(5).Background(tokens.Brand.Alpha(0.16)).Role(ui.RoleNone).Children(func() {
				ui.Icon(c, icons.Glyph("sparkles")).Size(11, 11).TextColor(tokens.Brand)
			})
			label := assistantLabel(chinese)
			if strings.TrimSpace(opt.ModelLabel) != "" {
				label = opt.ModelLabel
			}
			ui.Text(c, label).FontSize(theme.SectionFont).FontWeight(600).TextColor(tokens.TextSecondary).SingleLine()
			ui.Spacer(c).Grow(1)
			if !live && strings.TrimSpace(message.Text) != "" && opt.OnCopy != nil {
				copyTip := "Copy response"
				if chinese {
					copyTip = "复制回复"
				}
				copyBtn := ui.ButtonBase(c).Size(22, 22).Center().Radius(theme.MenuRadius).
					Tooltip(copyTip).Label(copyTip).Cursor(ui.CursorPointer)
				bg := ui.Transparent
				if copyBtn.Pressed() {
					bg = tokens.ControlPress
				} else if copyBtn.Hovered() {
					bg = tokens.RowHover
				}
				copyBtn.Background(copyBtn.AnimateColor("msg-cp", bg, theme.HoverAnim())).Children(func() {
					ui.Icon(c, icons.Glyph("copy")).Size(12, 12).TextColor(tokens.TextTertiary)
				})
				if copyBtn.Clicked() {
					opt.OnCopy(message.Text)
				}
			}
		})

		ui.Column(c).FillWidth().Padding(0, 0, 0, 24).Gap(theme.SpaceXS).Children(func() {
			switch {
			case live && message.State == domainai.StateStreaming:
				markdown.Stream(c, message.Text, renderOptions)
			default:
				markdown.View(c, message.Text, renderOptions)
			}
			if message.State == domainai.StateFailed {
				ui.Row(c).Gap(theme.SpaceXS).AlignItems(ui.Center).Padding(theme.SpaceXXS, 0).Children(func() {
					ui.Icon(c, icons.Glyph("alert-triangle")).Size(12, 12).TextColor(tokens.Amber)
					ui.Text(c, failedLabel(chinese)).FontSize(theme.CaptionFont).TextColor(tokens.TextTertiary)
				})
			}
		})
	})
}

func assistantLabel(chinese bool) string {
	if chinese {
		return "AI 助手"
	}
	return "Assistant"
}

func failedLabel(chinese bool) string {
	if chinese {
		return "回复未完成"
	}
	return "Response incomplete"
}
