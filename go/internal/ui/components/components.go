// Package components builds the shared native pieces: rows, section headers,
// key caps, bar buttons, empty states, settings cards/rows, shortcut recorders,
// three-axis dialogs, and menus. Views compose these instead of repeating
// spacing, motion, and color decisions.
package components

import (
	"fmt"
	"strings"

	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// SectionHeader renders a category heading above a group of rows, shared by
// every palette list. Only the first section skips the leading SectionSpacing
// gap so later headers read as the previous section's closing margin.
func SectionHeader(c *ui.Context, tokens theme.Tokens, label string, isFirst bool) {
	topPad := theme.SectionSpacing
	if isFirst {
		topPad = theme.SpaceXS
	}
	ui.Row(c).FillWidth().
		Padding(topPad, theme.SpaceMD, theme.SectionHeaderBottom, theme.SpaceMD).
		AlignItems(ui.Center).
		Children(func() {
			ui.Text(c, label).
				FontSize(theme.SectionFont).
				FontWeight(500).
				TextColor(tokens.TextSecondary).
				SingleLine().
				Role(ui.RoleHeading)
		})
}

// Section keeps compatibility with call sites that do not distinguish first
// versus subsequent headers yet.
func Section(c *ui.Context, tokens theme.Tokens, label string) {
	SectionHeader(c, tokens, label, true)
}

// Hairline draws a subtle 1 DIP divider (used between a list and its preview
// pane or inside structured containers).
func Hairline(c *ui.Context, tokens theme.Tokens) {
	ui.Box(c).FillWidth().Height(theme.Hairline).Background(tokens.Separator)
}

// VerticalHairline draws a subtle 1 DIP vertical separator between a list and
// its preview pane (Clipboard, File Search).
func VerticalHairline(c *ui.Context, tokens theme.Tokens) {
	ui.Box(c).Width(theme.Hairline).FillHeight().Background(tokens.Separator)
}

// KeyCapStyle controls whether a keycap chip is filled or outlined.
type KeyCapStyle uint8

const (
	// KeyCapFilled uses ControlSurface fill (footer controls, shortcut badges).
	KeyCapFilled KeyCapStyle = iota
	// KeyCapOutlined uses a 1px Border stroke (row hotkey hints, tooltips).
	KeyCapOutlined
)

// KeyCapScale maps to the three sanctioned keycap sizes in Theme.swift.
type KeyCapScale uint8

const (
	KeyCapCompact KeyCapScale = iota
	KeyCapStandard
	KeyCapHero
)

// KeyCapChip renders a single vertically-centered keycap chip matching
// KeyCapChip.swift (Filled, Outlined, and Compact/Standard/Hero scales).
func KeyCapChip(c *ui.Context, tokens theme.Tokens, label string, style KeyCapStyle, scale KeyCapScale) {
	var side, fontSize, radius, padX float32
	switch scale {
	case KeyCapCompact:
		side = theme.CompactKeyCap
		fontSize = theme.CompactKeyCapFont
		radius = theme.RecorderKeyCapRadius
		padX = 3.5
	case KeyCapHero:
		side = theme.HeroKeyCap
		fontSize = theme.HeroKeyCapFont
		radius = theme.KeyCapRadius
		padX = theme.SpaceSM
	default:
		side = theme.KeyCapHeight
		fontSize = theme.KeyCapFont
		radius = theme.KeyCapRadius
		padX = theme.SpaceXS
	}

	chip := ui.Row(c).
		Height(side).
		MinWidth(side).
		Padding(0, padX).
		Center().
		Radius(radius)

	if style == KeyCapFilled {
		chip.Background(tokens.ControlSurface)
	} else {
		chip.Border(1, tokens.Border)
	}

	chip.Children(func() {
		ui.Text(c, label).
			FontSize(fontSize).
			FontWeight(500).
			TextColor(tokens.TextSecondary).
			TextAlign(ui.Center).
			SingleLine()
	})
}

// KeyCapOutline is the row hint's quiet outlined cap.
func KeyCapOutline(c *ui.Context, tokens theme.Tokens, label string) {
	KeyCapChip(c, tokens, label, KeyCapOutlined, KeyCapStandard)
}

// KeyCapFilledChip renders a standard filled keycap chip (used in footer pills).
func KeyCapFilledChip(c *ui.Context, tokens theme.Tokens, label string) {
	KeyCapChip(c, tokens, label, KeyCapFilled, KeyCapStandard)
}

// KeyCapCompactChip renders a compact filled keycap chip (used in recorders and hints).
func KeyCapCompactChip(c *ui.Context, tokens theme.Tokens, label string) {
	KeyCapChip(c, tokens, label, KeyCapFilled, KeyCapCompact)
}

// SplitShortcut splits an accelerator string like "Ctrl+Shift+K" or "Ctrl++"
// into displayable key tokens for side-by-side KeyCapChips.
func SplitShortcut(accel string) []string {
	raw := strings.TrimSpace(accel)
	if raw == "" {
		return nil
	}
	// Preserve a literal trailing "+" key (e.g. "Ctrl++").
	trailingPlus := strings.HasSuffix(raw, "++")
	if trailingPlus {
		raw = strings.TrimSuffix(raw, "+")
	}
	parts := strings.Split(raw, "+")
	out := make([]string, 0, len(parts)+1)
	for _, part := range parts {
		token := strings.TrimSpace(part)
		if token == "" {
			continue
		}
		out = append(out, displayKeyToken(token))
	}
	if trailingPlus {
		out = append(out, "+")
	}
	return out
}

func displayKeyToken(token string) string {
	switch strings.ToLower(token) {
	case "ctrl", "control":
		return "Ctrl"
	case "alt", "option":
		return "Alt"
	case "shift":
		return "Shift"
	case "super", "win", "meta", "cmd", "command":
		return "Win"
	case "enter", "return":
		return "↵"
	case "escape", "esc":
		return "Esc"
	case "space":
		return "Space"
	case "backspace":
		return "⌫"
	case "delete", "del":
		return "Del"
	case "tab":
		return "Tab"
	case "up":
		return "↑"
	case "down":
		return "↓"
	case "left":
		return "←"
	case "right":
		return "→"
	default:
		return token
	}
}

// KeyCapShortcut renders a multi-key shortcut chord as tightly spaced keycaps
// separated by SpaceXXS (2 DIP), matching Theme.Spacing.xxs.
func KeyCapShortcut(c *ui.Context, tokens theme.Tokens, accel string, style KeyCapStyle, scale KeyCapScale) {
	parts := SplitShortcut(accel)
	if len(parts) == 0 {
		return
	}
	ui.Row(c).Gap(theme.SpaceXXS).AlignItems(ui.Center).Children(func() {
		for _, part := range parts {
			KeyCapChip(c, tokens, part, style, scale)
		}
	})
}

// BarButtonChrome selects capsule (footer pills) or rounded rectangle (header pop-ups).
type BarButtonChrome uint8

const (
	BarButtonCapsule BarButtonChrome = iota
	BarButtonRounded
)

// BarButtonOptions configures a shared palette bar control.
type BarButtonOptions struct {
	Chrome   BarButtonChrome
	Selected bool
	Compact  bool
	Disabled bool
	Tooltip  string
	Label    string
}

// BarButton is the shared palette bar control: quiet at rest, smoothly fading
// into RowHover on hover and Selection when selected (Selected always beats
// Hovered), matching BarButton.swift.
func BarButton(c *ui.Context, tokens theme.Tokens, opts BarButtonOptions, content func()) ui.Element {
	radius := theme.BarButtonHeight / 2
	if opts.Chrome == BarButtonRounded {
		radius = theme.BarControlRadius
	}
	padX := theme.SpaceMD
	if opts.Compact {
		padX = theme.SpaceSM
	}

	btn := ui.ButtonBase(c).
		Height(theme.BarButtonHeight).
		Padding(0, padX).
		Center().
		Radius(radius).
		Cursor(ui.CursorPointer).
		Disabled(opts.Disabled)
	if opts.Tooltip != "" {
		btn.Tooltip(opts.Tooltip)
	}
	if opts.Label != "" {
		btn.Label(opts.Label)
	}
	if opts.Disabled {
		btn.Opacity(0.45)
	}

	target := ui.Transparent
	switch {
	case opts.Disabled:
		target = ui.Transparent
	case opts.Selected:
		target = tokens.Selection
	case btn.Pressed():
		target = tokens.ControlPress
	case btn.Hovered():
		target = tokens.RowHover
	}
	bg := btn.AnimateColor("bar-bg", target, theme.HoverAnim())
	btn.Background(bg).Children(func() {
		ui.Row(c).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(content)
	})
	return btn
}

// Row is one palette list item. Every mode shares the same fixed 26x26 leading
// icon slot so switching modes never shifts the title column horizontally.
type Row struct {
	Key            any
	Leading        func()
	Icon           *ui.Bitmap
	VectorIcon     *ui.SVG
	GlyphIcon      *ui.SVG
	GlyphColor     ui.Color
	Symbol         string
	Tint           ui.Color
	IconRadius     float32
	IconFit        ui.Fit
	IconLoading    bool
	Fallback       string
	AccentBar      ui.Color
	Title          string
	Subtitle       string
	Badge          string
	Trailing       string
	TrailingKeys   string
	TrailingKeycap bool
	Selected       bool
}

// ResultList leaves selection painting to ResultRow. MyGo's default list
// paints its own accent-colored row behind the content; a larger content
// radius otherwise exposes that darker fill at all four corners.
func ResultList(c *ui.Context, tokens theme.Tokens, state *ui.ListState, count int, row func(int)) ui.Element {
	previous := c.Theme()
	listTheme := *previous
	listTheme.Accent = ui.Transparent
	listTheme.AccentText = tokens.Text
	listTheme.Radius = theme.RowRadius
	c.SetTheme(&listTheme)
	defer c.SetTheme(previous)
	return ui.List(c, state, count, row)
}

// Sidebar uses the original's neutral hover and inactive selection. A focused
// selection still uses the system accent, as the native macOS sidebar does.
func Sidebar(c *ui.Context, tokens theme.Tokens, selected *string, fn func()) ui.Element {
	previous := c.Theme()
	sidebarTheme := *previous
	sidebarTheme.Surface = tokens.CardFill
	sidebarTheme.SurfaceHover = tokens.RowHover
	sidebarTheme.SurfacePressed = tokens.Selection
	c.SetTheme(&sidebarTheme)
	defer c.SetTheme(previous)
	return ui.Sidebar(c, selected, fn)
}

// ResultRow renders one unified palette list row: fixed 26x26 icon slot
// (eliminating ui.Avatar letter circles), optional calendar color bar, title +
// subtitle, optional quiet badge, and trailing label or outlined KeyCap.
// Selected always takes precedence over Hovered.
func ResultRow(c *ui.Context, tokens theme.Tokens, row Row) {
	el := ui.Row(c)
	if row.Key != nil {
		el.Key(row.Key)
	}
	el.Height(theme.RowHeight).
		Padding(theme.SpaceSM, theme.SpaceMD).
		Gap(theme.SpaceLG).
		AlignItems(ui.Center).
		Radius(theme.RowRadius)

	target := ui.Transparent
	switch {
	case row.Selected:
		target = tokens.Selection
	case el.Hovered():
		target = tokens.RowHover
	}
	bg := el.AnimateColor("row-bg", target, theme.HoverAnim())

	el.Background(bg).Children(func() {
		renderRowIconSlot(c, tokens, row)
		if row.AccentBar.A > 0 {
			ui.Box(c).
				Width(theme.CalendarBarWidth).
				Height(theme.CalendarBarHeight).
				Radius(theme.CalendarBarWidth / 2).
				Background(row.AccentBar).
				Role(ui.RoleNone)
		}
		ui.Column(c).Grow(1).Gap(1).Children(func() {
			ui.Text(c, row.Title).
				FontSize(theme.RowFont).
				TextColor(tokens.Text).
				SingleLine()
			if row.Subtitle != "" {
				ui.Text(c, row.Subtitle).
					FontSize(theme.TrailingFont).
					TextColor(tokens.TextSecondary).
					SingleLine()
			}
		})
		if row.Badge != "" {
			ui.Row(c).
				Padding(theme.SpaceXXS, theme.SpaceSM).
				Center().
				Radius(theme.KeyCapRadius).
				Background(tokens.ControlSurface).
				Children(func() {
					ui.Text(c, row.Badge).
						FontSize(theme.KeyCapFont).
						FontWeight(500).
						TextColor(tokens.TextSecondary).
						SingleLine()
				})
		}
		if row.TrailingKeys != "" {
			KeyCapShortcut(c, tokens, row.TrailingKeys, KeyCapOutlined, KeyCapStandard)
		} else if row.Trailing != "" {
			if row.TrailingKeycap {
				KeyCapShortcut(c, tokens, row.Trailing, KeyCapOutlined, KeyCapStandard)
			} else {
				ui.Text(c, row.Trailing).
					FontSize(theme.TrailingFont).
					TextColor(tokens.TextTertiary).
					SingleLine()
			}
		}
	})
}

func renderRowIconSlot(c *ui.Context, tokens theme.Tokens, row Row) {
	ui.Row(c).Size(theme.ResultRowIcon, theme.ResultRowIcon).Center().Role(ui.RoleNone).Children(func() {
		if row.Leading != nil {
			row.Leading()
			return
		}
		var source ui.ImageSource
		if row.VectorIcon != nil {
			source = row.VectorIcon
		} else if row.Icon != nil {
			source = row.Icon
		}
		if source != nil {
			img := ui.Image(c, source).
				Size(theme.ResultRowIcon, theme.ResultRowIcon).
				Fit(row.IconFit).
				Role(ui.RoleNone)
			if row.IconRadius > 0 {
				img.Radius(row.IconRadius)
			}
			return
		}
		if row.GlyphIcon != nil {
			renderGlyphTile(c, tokens, row.GlyphIcon, row.Tint, row.GlyphColor)
			return
		}
		if row.Symbol != "" {
			tileBg := row.Tint
			fg := ui.RGB(255, 255, 255)
			if tileBg.A == 0 {
				tileBg = tokens.ControlSurface
				fg = tokens.TextSecondary
			}
			ui.Column(c).
				Size(theme.ResultRowIcon, theme.ResultRowIcon).
				Center().
				Radius(theme.ThumbnailRadius).
				Background(tileBg).
				Role(ui.RoleNone).
				Children(func() {
					ui.Text(c, row.Symbol).
						Font("Segoe Fluent Icons").
						FontSize(theme.ResultRowIcon * 0.60).
						TextColor(fg).
						TextAlign(ui.Center)
				})
			return
		}
		if row.IconLoading {
			ui.Box(c).
				Size(theme.ResultRowIcon, theme.ResultRowIcon).
				Radius(theme.ThumbnailRadius).
				Background(tokens.IconPlaceholder).
				Role(ui.RoleNone)
			return
		}
		if glyph := icons.GlyphForFallback(row.Fallback); glyph != nil {
			renderGlyphTile(c, tokens, glyph, row.Tint, row.GlyphColor)
			return
		}
		if isStepBadge(row.Fallback) {
			ui.Row(c).
				Size(theme.ResultRowIcon, theme.ResultRowIcon).
				Center().
				Radius(theme.ThumbnailRadius).
				Background(tokens.ControlSurface).
				Role(ui.RoleNone).
				Children(func() {
					ui.Text(c, strings.TrimSpace(row.Fallback)).
						FontSize(theme.SectionFont).
						FontWeight(600).
						TextColor(tokens.TextSecondary).
						TextAlign(ui.Center).
						SingleLine()
				})
			return
		}
		// Quiet rounded placeholder while an application icon decodes or when an
		// entry carries no shell icon — matches EntryIconView.swift.
		ui.Box(c).
			Size(theme.ResultRowIcon, theme.ResultRowIcon).
			Radius(theme.ThumbnailRadius).
			Background(tokens.IconPlaceholder).
			Role(ui.RoleNone)
	})
}

func renderGlyphTile(c *ui.Context, tokens theme.Tokens, glyph *ui.SVG, tint, fg ui.Color) {
	tileBg := tint
	iconColor := fg
	if tileBg.A == 0 {
		tileBg = tokens.ControlSurface
		if iconColor.A == 0 {
			iconColor = tokens.TextSecondary
		}
	} else if iconColor.A == 0 {
		iconColor = ui.RGB(255, 255, 255)
	}
	ui.Row(c).
		Size(theme.ResultRowIcon, theme.ResultRowIcon).
		Center().
		Radius(theme.ThumbnailRadius).
		Background(tileBg).
		Role(ui.RoleNone).
		Children(func() {
			ui.Icon(c, glyph).Size(15, 15).TextColor(iconColor)
		})
}

func isStepBadge(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) == 0 || len(s) > 2 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// EmptyStateOptions configures a centered empty state placeholder.
type EmptyStateOptions struct {
	Icon        *ui.SVG
	Title       string
	Subtitle    string
	ActionLabel string
	OnAction    func()
}

// EmptyState renders a calm centered empty state (icon tile, title, secondary
// description, and optional action button) in place of bare padded text.
func EmptyState(c *ui.Context, tokens theme.Tokens, opts EmptyStateOptions) {
	ui.Column(c).
		Grow(1).
		Fill().
		Center().
		Padding(theme.SpaceXXL).
		Gap(theme.SpaceMD).
		Children(func() {
			if opts.Icon != nil {
				ui.Row(c).
					Size(44, 44).
					Center().
					Radius(theme.EmojiCellRadius).
					Background(tokens.ControlSurface).
					Role(ui.RoleNone).
					Children(func() {
						ui.Icon(c, opts.Icon).Size(22, 22).TextColor(tokens.TextSecondary)
					})
			}
			if opts.Title != "" {
				ui.Text(c, opts.Title).
					FontSize(theme.PanelTitleFont).
					FontWeight(600).
					TextColor(tokens.Text).
					TextAlign(ui.Center)
			}
			if opts.Subtitle != "" {
				ui.Text(c, opts.Subtitle).
					FontSize(theme.TrailingFont).
					TextColor(tokens.TextSecondary).
					TextAlign(ui.Center).
					MaxWidth(340)
			}
			if opts.ActionLabel != "" && opts.OnAction != nil {
				btn := ModalActionButton(c, tokens, DialogAction{
					Label: opts.ActionLabel,
					Role:  DialogRoleStandard,
				}, false)
				if btn.Clicked() {
					opts.OnAction()
				}
			}
		})
}

// PaletteFooterOptions configures the Tinycast-aligned floating bottom bar:
// circular glass app-menu button on the left, quiet status in the middle, and
// a glass capsule holding the primary action + Actions trigger on the right.
type PaletteFooterOptions struct {
	Status         string
	PrimaryLabel   string
	PrimaryEnabled bool
	PrimaryDanger  bool
	ActionsLabel   string
	ShowActions    bool
	OnPrimary      func()
	OnActions      func()
	OnAppMenu      func()
}

// PaletteFooter renders the palette's floating bottom bar aligned with the
// Swift original's layout: menu circle leading, glass action capsule trailing.
func PaletteFooter(c *ui.Context, tokens theme.Tokens, opts PaletteFooterOptions) {
	ui.Row(c).
		Height(theme.BottomBarHeight).
		Padding(theme.SpaceMD, theme.SpaceMD*2).
		Gap(theme.SpaceLG).
		AlignItems(ui.Center).
		Children(func() {
			if opts.OnAppMenu != nil {
				menuBtn := ui.ButtonBase(c).
					Size(theme.MenuButton, theme.MenuButton).
					Center().
					Radius(theme.MenuButton / 2).
					Tooltip("Wincast").
					Label("Wincast menu").
					Cursor(ui.CursorPointer)
				target := tokens.GlassPillFill
				switch {
				case menuBtn.Pressed():
					target = tokens.ControlPress
				case menuBtn.Hovered():
					target = tokens.ControlHover
				}
				fill := menuBtn.AnimateColor("pf-menu", target, theme.HoverAnim())
				menuBtn.Background(fill).Border(1, tokens.GlassPillBorder).Children(func() {
					ui.Icon(c, icons.Glyph("more")).Size(16, 16).TextColor(tokens.TextSecondary)
				})
				if menuBtn.Clicked() {
					opts.OnAppMenu()
				}
			}

			if opts.Status != "" {
				ui.Text(c, opts.Status).
					FontSize(theme.SectionFont).
					TextColor(tokens.TextTertiary).
					Grow(1).
					SingleLine().
					Role(ui.RoleStatus)
			} else {
				ui.Spacer(c).Grow(1)
			}

			hasPrimary := opts.PrimaryLabel != ""
			hasActions := opts.ShowActions && opts.OnActions != nil
			if !hasPrimary && !hasActions {
				return
			}

			// Unified floating glass capsule holding primary + Actions controls.
			// Outer capsule height = 36 (radius 18), inner BarButton height = 28
			// (radius 14), padding = 4 -> exact concentric corners (18 - 4 = 14).
			ui.Row(c).
				Height(theme.MenuButton).
				Padding(0, theme.SpaceXS).
				Gap(theme.SpaceXS).
				AlignItems(ui.Center).
				Radius(theme.MenuButton / 2).
				Background(tokens.GlassPillFill).
				Border(1, tokens.GlassPillBorder).
				Children(func() {
					if hasPrimary {
						color := tokens.Text
						if opts.PrimaryDanger {
							color = tokens.Destructive
						}
						if !opts.PrimaryEnabled {
							color = tokens.TextTertiary
						}
						primaryBtn := BarButton(c, tokens, BarButtonOptions{
							Chrome:   BarButtonCapsule,
							Disabled: !opts.PrimaryEnabled,
							Tooltip:  opts.PrimaryLabel,
							Label:    opts.PrimaryLabel,
						}, func() {
							ui.Text(c, opts.PrimaryLabel).
								FontSize(theme.BarFont).
								FontWeight(600).
								TextColor(color).
								SingleLine()
							KeyCapFilledChip(c, tokens, "↵")
						})
						if primaryBtn.Clicked() && opts.PrimaryEnabled && opts.OnPrimary != nil {
							opts.OnPrimary()
						}
					}
					if hasPrimary && hasActions {
						ui.Box(c).Width(theme.Hairline).Height(14).Background(tokens.Separator)
					}
					if hasActions {
						actionsLabel := opts.ActionsLabel
						if actionsLabel == "" {
							actionsLabel = "Actions"
						}
						actionsBtn := BarButton(c, tokens, BarButtonOptions{
							Chrome:  BarButtonCapsule,
							Tooltip: actionsLabel + " (Ctrl+K)",
							Label:   actionsLabel,
						}, func() {
							ui.Text(c, actionsLabel).
								FontSize(theme.BarFont).
								FontWeight(500).
								TextColor(tokens.TextSecondary).
								SingleLine()
							KeyCapShortcut(c, tokens, "Ctrl+K", KeyCapFilled, KeyCapCompact)
						})
						if actionsBtn.Clicked() {
							opts.OnActions()
						}
					}
				})
		})
}

// EdgeFadeOverlay wraps a scrolling palette body and draws soft top/bottom
// fade transitions via DrawOver so rows dissolve gently toward floating bars
// without hard horizontal dividers.
func EdgeFadeOverlay(c *ui.Context, tokens theme.Tokens, material bool, fn func()) {
	fade := tokens.EdgeFadeColor(material)
	if material {
		fade = fade.Alpha(0.32)
	}
	ui.Column(c).Grow(1).FillWidth().Clip().DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.H < 48 {
			return
		}
		topH := float32(14)
		botH := float32(16)
		fadeEnd := fade.Alpha(0)
		p.FillGradient(
			ui.Rect{X: r.X, Y: r.Y, W: r.W, H: topH},
			ui.LinearGradient{Angle: 180, From: fade, To: fadeEnd},
			0,
		)
		p.FillGradient(
			ui.Rect{X: r.X, Y: r.Y + r.H - botH, W: r.W, H: botH},
			ui.LinearGradient{Angle: 0, From: fade, To: fadeEnd},
			0,
		)
	}).Children(fn)
}

// Footer is the palette's floating action bar kept for compatibility.
func Footer(c *ui.Context, tokens theme.Tokens, status, hints, primary string, primaryEnabled, primaryDanger bool, onPrimary, onAppMenu func()) {
	PaletteFooter(c, tokens, PaletteFooterOptions{
		Status:         status,
		PrimaryLabel:   primary,
		PrimaryEnabled: primaryEnabled,
		PrimaryDanger:  primaryDanger,
		OnPrimary:      onPrimary,
		OnAppMenu:      onAppMenu,
	})
}

// SettingsPageHeader renders the top title and description of a Settings pane.
func SettingsPageHeader(c *ui.Context, tokens theme.Tokens, title, subtitle string) {
	ui.Column(c).FillWidth().Gap(theme.SpaceXS).Padding(0, 0, theme.SpaceXS, 0).Children(func() {
		ui.Text(c, title).
			FontSize(theme.PageTitleFont).
			FontWeight(600).
			TextColor(tokens.Text).
			Role(ui.RoleHeading)
		if subtitle != "" {
			ui.Text(c, subtitle).
				FontSize(theme.PageSubtitleFont).
				TextColor(tokens.TextSecondary)
		}
	})
}

// SettingsTabIcon renders a tinted rounded square tile containing a crisp glyph,
// matching SettingsTabIcon in SettingsComponents.swift.
func SettingsTabIcon(c *ui.Context, glyph *ui.SVG, tint ui.Color, size float32) {
	if glyph == nil {
		return
	}
	if size <= 0 {
		size = theme.SettingsSidebarGlyph + theme.SpaceXS*2 // 22
	}
	glyphSize := size * (theme.SettingsSidebarGlyph / (theme.SettingsSidebarGlyph + theme.SpaceXS*2))
	radius := theme.ThumbnailRadius * (size / (theme.SettingsSidebarGlyph + theme.SpaceXS*2))
	ui.Row(c).
		Size(size, size).
		Center().
		Radius(radius).
		Background(tint.Alpha(0.14)).
		Role(ui.RoleNone).
		Children(func() {
			ui.Icon(c, glyph).Size(glyphSize, glyphSize).TextColor(tint)
		})
}

// SettingsCard groups SettingsRow children inside a rounded card with subtle
// hairline dividers automatically drawn between rows via Element.Dividers.
func SettingsCard(c *ui.Context, tokens theme.Tokens, title string, fn func()) {
	ui.Column(c).FillWidth().Gap(theme.SpaceSM).Children(func() {
		if title != "" {
			ui.Text(c, title).
				FontSize(theme.SectionFont).
				FontWeight(600).
				TextColor(tokens.TextSecondary).
				Padding(0, theme.SpaceXS).
				Role(ui.RoleHeading)
		}
		ui.Column(c).
			FillWidth().
			Radius(theme.CardRadius).
			Background(tokens.CardFill).
			Border(1, tokens.CardStroke).
			Dividers(theme.Hairline, tokens.Line2).
			Gap(1).
			Children(fn)
	})
}

// SettingsRowOptions configures a modern two-column Settings row.
type SettingsRowOptions struct {
	Title    string
	Subtitle string
	Icon     *ui.SVG
	IconTint ui.Color
	Disabled bool
}

// SettingsRow renders a modern desktop setting row: optional leading icon tile,
// primary title + muted subtitle on the left, and a right-aligned control on
// the right. Disabled rows dim smoothly to 45% opacity, matching
// `.settingsEnabled(false)` in SettingsComponents.swift.
func SettingsRow(c *ui.Context, tokens theme.Tokens, opts SettingsRowOptions, control func()) {
	row := ui.Row(c).
		FillWidth().
		Padding(theme.SpaceXL, 16).
		Gap(theme.SpaceXL).
		AlignItems(ui.Center)
	if opts.Disabled {
		row.Disabled(true).Opacity(0.45)
	}
	row.Children(func() {
		if opts.Icon != nil {
			tint := opts.IconTint
			if tint.A == 0 {
				tint = tokens.Accent
			}
			SettingsTabIcon(c, opts.Icon, tint, theme.SettingsRowIcon+theme.SpaceXS)
		}
		ui.Column(c).Grow(1).Gap(theme.SpaceXXS).Children(func() {
			ui.Text(c, opts.Title).
				FontSize(theme.FormLabelFont).
				FontWeight(500).
				TextColor(tokens.Text).
				SingleLine()
			if opts.Subtitle != "" {
				ui.Text(c, opts.Subtitle).
					FontSize(theme.CaptionFont).
					TextColor(tokens.TextSecondary)
			}
		})
		if control != nil {
			ui.Row(c).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(control)
		}
	})
}

// Card is a general grouped surface kept for existing views while they migrate
// to SettingsCard / SettingsRow.
func Card(c *ui.Context, tokens theme.Tokens, fn func()) {
	ui.Column(c).FillWidth().Padding(16).Gap(theme.SpaceLG).Radius(theme.CardRadius).
		Background(tokens.CardFill).Border(1, tokens.CardStroke).Children(fn)
}

// FormRow aligns a label with a control that may grow.
func FormRow(c *ui.Context, tokens theme.Tokens, label string, control func()) {
	ui.Row(c).FillWidth().Gap(theme.SpaceXL).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(theme.FormLabelFont).TextColor(tokens.Text).
			Width(190).SingleLine()
		ui.Column(c).Grow(1).Children(control)
	})
}

// ShortcutRecorderOptions configures the unified keyboard shortcut recorder.
type ShortcutRecorderOptions struct {
	Key           any
	Value         string
	Recording     bool
	Placeholder   string
	RecordingHint string
	ClearTooltip  string
	Disabled      bool
	Width         float32
	OnStart       func()
	OnCancel      func()
	OnCapture     func(string)
	OnClear       func()
}

// ShortcutRecorder renders a fixed-width shortcut field displaying the binding
// as crisp compact KeyCapChips, switching into a highlighted focusable capture
// pill when recording. Escape cancels, Backspace/Delete clears, and valid chords
// invoke OnCapture immediately.
func ShortcutRecorder(c *ui.Context, tokens theme.Tokens, opts ShortcutRecorderOptions) {
	width := opts.Width
	if width <= 0 {
		width = theme.ShortcutRecorderWidth
	}
	placeholder := opts.Placeholder
	if placeholder == "" {
		placeholder = "Record shortcut"
	}
	recordingHint := opts.RecordingHint
	if recordingHint == "" {
		recordingHint = "Type shortcut…"
	}
	clearTip := opts.ClearTooltip
	if clearTip == "" {
		clearTip = "Clear shortcut"
	}

	wrapper := ui.Row(c)
	if opts.Key != nil {
		wrapper.Key(opts.Key)
	}
	wrapper.Width(width).Height(theme.SettingsControlHeight).AlignItems(ui.Center)
	if opts.Disabled {
		wrapper.Disabled(true).Opacity(0.45)
	}
	wrapper.Children(func() {
		if opts.Recording && !opts.Disabled {
			rec := ui.Row(c).
				Key("recording").
				Fill().
				Padding(0, theme.SpaceSM).
				Gap(theme.SpaceXS).
				AlignItems(ui.Center).
				Radius(theme.MenuRadius).
				Background(tokens.AccentSoft).
				Border(1.5, tokens.Accent).
				Focusable().
				AutoFocus().
				Cursor(ui.CursorPointer)

			rec.HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind != ui.InputKeyDown {
					return false
				}
				if ev.Mods == 0 && ev.Key == ui.KeyEscape {
					if opts.OnCancel != nil {
						opts.OnCancel()
					}
					return true
				}
				if ev.Mods == 0 && (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete) {
					if opts.OnClear != nil {
						opts.OnClear()
					}
					return true
				}
				if accel, ok := FormatAccelerator(ev.Mods, ev.Key); ok {
					if opts.OnCapture != nil {
						opts.OnCapture(accel)
					}
					return true
				}
				// Swallow incomplete chords while recording so keys do not leak.
				return true
			})

			rec.Children(func() {
				ui.Text(c, recordingHint).
					FontSize(theme.KeyCapFont).
					FontWeight(500).
					TextColor(tokens.PrimaryAction).
					Grow(1).
					SingleLine()
				KeyCapChip(c, tokens, "Esc", KeyCapOutlined, KeyCapCompact)
			})
			if rec.PressedOutside() && opts.OnCancel != nil {
				opts.OnCancel()
			}
			return
		}

		pill := ui.Row(c).
			Key("idle").
			Fill().
			Padding(0, theme.SpaceSM).
			Gap(theme.SpaceXS).
			AlignItems(ui.Center).
			Radius(theme.MenuRadius).
			Border(1, tokens.CardStroke)

		target := tokens.CardFill
		if !opts.Disabled && pill.Hovered() {
			target = tokens.ControlHover
		}
		pill.Background(pill.AnimateColor("sr-bg", target, theme.HoverAnim()))

		pill.Children(func() {
			trigger := ui.ButtonBase(c).
				Grow(1).
				FillHeight().
				AlignItems(ui.Center).
				Justify(ui.Center).
				Cursor(ui.CursorPointer).
				Disabled(opts.Disabled).
				Label(placeholder)
			trigger.Children(func() {
				if strings.TrimSpace(opts.Value) != "" {
					KeyCapShortcut(c, tokens, opts.Value, KeyCapFilled, KeyCapCompact)
				} else {
					ui.Text(c, placeholder).
						FontSize(theme.KeyCapFont).
						TextColor(tokens.TextTertiary).
						SingleLine()
				}
			})
			if trigger.Clicked() && !opts.Disabled && opts.OnStart != nil {
				opts.OnStart()
			}

			if strings.TrimSpace(opts.Value) != "" && opts.OnClear != nil && !opts.Disabled {
				clearBtn := ui.ButtonBase(c).
					Size(18, 18).
					Center().
					Radius(theme.RecorderKeyCapRadius).
					Tooltip(clearTip).
					Label(clearTip).
					Cursor(ui.CursorPointer)
				clearFill := ui.Transparent
				if clearBtn.Pressed() {
					clearFill = tokens.ControlPress
				} else if clearBtn.Hovered() {
					clearFill = tokens.ControlHover
				}
				clearBtn.Background(clearBtn.AnimateColor("sr-clr", clearFill, theme.HoverAnim())).
					Children(func() {
						ui.Icon(c, icons.Glyph("x")).Size(10, 10).TextColor(tokens.TextTertiary)
					})
				if clearBtn.Clicked() {
					opts.OnClear()
				}
			}
		})
	})
}

// FormatAccelerator converts one key chord into mygo's accelerator syntax.
// Bare characters without modifiers return false so recording cannot hijack
// ordinary typing.
func FormatAccelerator(mods ui.Modifiers, key ui.Key) (string, bool) {
	if mods == 0 && key == ui.KeyEscape {
		return "", false
	}
	name, ok := acceleratorKeyName(key)
	if !ok {
		return "", false
	}
	parts := make([]string, 0, 5)
	if mods&ui.Super != 0 {
		parts = append(parts, "Super")
	}
	if mods&ui.Ctrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	parts = append(parts, name)
	if mods&(ui.Ctrl|ui.Alt|ui.Super) == 0 && !(key >= ui.KeyF1 && key <= ui.KeyF12) {
		return "", false
	}
	return strings.Join(parts, "+"), true
}

func acceleratorKeyName(key ui.Key) (string, bool) {
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		return string(rune('A' + (key - ui.KeyA))), true
	case key >= ui.Key0 && key <= ui.Key9:
		return string(rune('0' + (key - ui.Key0))), true
	case key >= ui.KeyF1 && key <= ui.KeyF12:
		return fmt.Sprintf("F%d", 1+int(key-ui.KeyF1)), true
	}
	switch key {
	case ui.KeyEnter:
		return "Enter", true
	case ui.KeyTab:
		return "Tab", true
	case ui.KeySpace:
		return "Space", true
	case ui.KeyBackspace:
		return "Backspace", true
	case ui.KeyDelete:
		return "Delete", true
	case ui.KeyInsert:
		return "Insert", true
	case ui.KeyHome:
		return "Home", true
	case ui.KeyEnd:
		return "End", true
	case ui.KeyPageUp:
		return "PageUp", true
	case ui.KeyPageDown:
		return "PageDown", true
	case ui.KeyLeft:
		return "Left", true
	case ui.KeyRight:
		return "Right", true
	case ui.KeyUp:
		return "Up", true
	case ui.KeyDown:
		return "Down", true
	case ui.KeyMinus:
		return "-", true
	case ui.KeyEqual:
		return "=", true
	case ui.KeyComma:
		return ",", true
	case ui.KeyPeriod:
		return ".", true
	case ui.KeySlash:
		return "/", true
	case ui.KeySemicolon:
		return ";", true
	case ui.KeyQuote:
		return "'", true
	case ui.KeyBracketLeft:
		return "[", true
	case ui.KeyBracketRight:
		return "]", true
	case ui.KeyBackslash:
		return "\\", true
	case ui.KeyBackquote:
		return "`", true
	}
	return "", false
}

func ScrollPane(c *ui.Context, state *ui.ScrollState, fn func()) {
	ui.Scroll(c).Grow(1).TrackScroll(state).Children(fn)
}

// DialogTone tints ONLY the dialog's subject icon tile (Axis 2 of the Swift
// original's three-axis dialog grammar; never derives icon or button role).
type DialogTone uint8

const (
	DialogToneNeutral DialogTone = iota
	DialogToneSuccess
	DialogToneDanger
)

// DialogActionRole selects a dialog button's visual role (Axis 3).
type DialogActionRole uint8

const (
	DialogRoleStandard DialogActionRole = iota
	DialogRolePrimary
	DialogRoleDestructive
	DialogRoleCancel
)

// DialogAction describes one button inside ActionDialog or a modal footer.
type DialogAction struct {
	Label    string
	Role     DialogActionRole
	Disabled bool
	OnClick  func()
}

// DialogSpec configures a three-axis Tinycast-style dialog:
// Axis 1 = Subject Icon, Axis 2 = Tone (tints icon only), Axis 3 = Button Role.
type DialogSpec struct {
	Icon      *ui.SVG
	Tone      DialogTone
	Title     string
	Message   string
	Width     float32
	Accessory func()
	Actions   []DialogAction
	OnDismiss func()
}

// ModalActionButton renders a matte capsule action button matching
// ModalActionButtonStyle.swift: Primary (tinted accent), Destructive (tinted
// red), Standard (neutral controlSurface), and Cancel (secondary label).
func ModalActionButton(c *ui.Context, tokens theme.Tokens, action DialogAction, fillWidth bool) ui.Element {
	btn := ui.ButtonBase(c).
		Height(theme.DialogButtonHeight).
		Padding(0, theme.SpaceXL).
		Center().
		Radius(theme.DialogButtonHeight / 2).
		Cursor(ui.CursorPointer).
		Disabled(action.Disabled).
		Label(action.Label)
	if fillWidth {
		btn.Grow(1)
	}
	if action.Disabled {
		btn.Opacity(0.45)
	}

	var targetFill, labelColor ui.Color
	switch action.Role {
	case DialogRolePrimary:
		labelColor = tokens.PrimaryAction
		switch {
		case btn.Pressed():
			targetFill = tokens.PrimaryActionPress
		case btn.Hovered():
			targetFill = tokens.PrimaryActionHover
		default:
			targetFill = tokens.PrimaryActionSoft
		}
	case DialogRoleDestructive:
		labelColor = tokens.Destructive
		switch {
		case btn.Pressed():
			targetFill = tokens.DestructivePress
		case btn.Hovered():
			targetFill = tokens.DestructiveHover
		default:
			targetFill = tokens.DestructiveSoft
		}
	case DialogRoleCancel:
		labelColor = tokens.TextSecondary
		switch {
		case btn.Pressed():
			targetFill = tokens.ControlPress
		case btn.Hovered():
			targetFill = tokens.ControlHover
		default:
			targetFill = tokens.ControlSurface
		}
	default:
		labelColor = tokens.Text
		switch {
		case btn.Pressed():
			targetFill = tokens.ControlPress
		case btn.Hovered():
			targetFill = tokens.ControlHover
		default:
			targetFill = tokens.ControlSurface
		}
	}

	bg := btn.AnimateColor("modal-btn", targetFill, theme.HoverAnim())
	btn.Background(bg).Children(func() {
		ui.Text(c, action.Label).
			FontSize(theme.TrailingFont).
			FontWeight(500).
			TextColor(labelColor).
			TextAlign(ui.Center).
			SingleLine()
	})
	return btn
}

// ActionDialog presents a unified Tinycast three-axis dialog on top of
// ui.DialogBase: dimmed backdrop, high-legibility elevated panel, subject icon
// tile, clear title/message hierarchy, optional accessory, and role-ordered
// action buttons (Cancel always leading in a 2-button pair).
func ActionDialog(c *ui.Context, tokens theme.Tokens, open *bool, spec DialogSpec) ui.Element {
	width := spec.Width
	if width <= 0 {
		if spec.Accessory != nil {
			width = theme.DialogWidth
		} else {
			width = theme.DialogCompactWidth
		}
	}

	el := ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		backdrop.Background(tokens.DialogDimming)
		panel.Width(width).
			Padding(theme.SpaceDialogInset).
			Radius(theme.DialogRadius).
			Background(tokens.PopoverSurface).
			Border(1, tokens.PopoverBorder).
			Shadow(0, 16, 40, 0, tokens.PopoverShadow).
			Children(func() {
				ui.Column(c).FillWidth().Gap(theme.SpaceXXL).Children(func() {
					ui.Column(c).
						FillWidth().
						Padding(theme.SpaceXS, theme.SpaceXS, 0, theme.SpaceXS).
						Gap(theme.SpaceLG).
						Children(func() {
							if spec.Icon != nil {
								renderDialogSubjectTile(c, tokens, spec.Icon, spec.Tone)
							}
							ui.Column(c).FillWidth().Gap(theme.SpaceSM).Children(func() {
								if spec.Title != "" {
									ui.Text(c, spec.Title).
										FontSize(theme.PanelTitleFont).
										FontWeight(600).
										TextColor(tokens.Text).
										Role(ui.RoleHeading)
								}
								if spec.Message != "" {
									ui.Text(c, spec.Message).
										FontSize(theme.BodyFont).
										TextColor(tokens.TextSecondary)
								}
							})
							if spec.Accessory != nil {
								spec.Accessory()
							}
						})

					if len(spec.Actions) > 0 {
						renderDialogActions(c, tokens, spec.Actions)
					}
				})
			})
	})

	if el.Valid() && el.Dismissed() && spec.OnDismiss != nil {
		spec.OnDismiss()
	}
	return el
}

func renderDialogSubjectTile(c *ui.Context, tokens theme.Tokens, glyph *ui.SVG, tone DialogTone) {
	var tileFill, glyphTint ui.Color
	switch tone {
	case DialogToneSuccess:
		tileFill = tokens.GreenSoft
		glyphTint = tokens.Success
	case DialogToneDanger:
		tileFill = tokens.DestructiveSoft
		glyphTint = tokens.Destructive
	default:
		tileFill = tokens.ControlSurface
		glyphTint = tokens.TextSecondary
	}
	ui.Row(c).
		Size(theme.DialogSymbolContainer, theme.DialogSymbolContainer).
		Center().
		Radius(theme.DialogSymbolRadius).
		Background(tileFill).
		Role(ui.RoleNone).
		Children(func() {
			ui.Icon(c, glyph).Size(theme.DialogSymbolSize, theme.DialogSymbolSize).TextColor(glyphTint)
		})
}

func renderDialogActions(c *ui.Context, tokens theme.Tokens, actions []DialogAction) {
	// Match DialogView.visualOrder: Cancel renders leading in a 2-button pair;
	// 3+ actions stack vertically in caller order.
	if len(actions) > 2 {
		ui.Column(c).FillWidth().Gap(theme.SpaceMD).Children(func() {
			for _, action := range actions {
				btn := ModalActionButton(c, tokens, action, true)
				if btn.Clicked() && !action.Disabled && action.OnClick != nil {
					action.OnClick()
				}
			}
		})
		return
	}

	ordered := make([]DialogAction, 0, len(actions))
	for _, a := range actions {
		if a.Role == DialogRoleCancel {
			ordered = append(ordered, a)
		}
	}
	for _, a := range actions {
		if a.Role != DialogRoleCancel {
			ordered = append(ordered, a)
		}
	}
	ui.Row(c).FillWidth().Gap(theme.SpaceMD).Children(func() {
		for _, action := range ordered {
			btn := ModalActionButton(c, tokens, action, true)
			if btn.Clicked() && !action.Disabled && action.OnClick != nil {
				action.OnClick()
			}
		}
	})
}

// Dialog upgrades the existing modal helper to use ui.DialogBase with the
// shared elevated popover surface, dimming scrim, and 20 DIP dialog radius.
func Dialog(c *ui.Context, open *bool, fn func()) {
	tokens := theme.ForContext(c)
	ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		backdrop.Background(tokens.DialogDimming)
		panel.Width(theme.DialogWidth).
			Padding(theme.SpaceDialogInset).
			Radius(theme.DialogRadius).
			Background(tokens.PopoverSurface).
			Border(1, tokens.PopoverBorder).
			Shadow(0, 16, 40, 0, tokens.PopoverShadow).
			Children(func() {
				ui.Column(c).FillWidth().Gap(theme.SpaceXL).Children(fn)
			})
	})
}

// MenuAction is one native menu entry. Separator entries ignore the other
// fields; Click runs on the UI thread after the menu closes.
type MenuAction struct {
	Label       string
	Accelerator string
	Disabled    bool
	Separator   bool
	Submenu     []MenuAction
	Click       func()
}

func Menu(actions []MenuAction) *mygo.Menu {
	return mygo.NewMenu(buildMenuItems(actions))
}

func buildMenuItems(actions []MenuAction) []*mygo.MenuItem {
	items := make([]*mygo.MenuItem, 0, len(actions))
	for _, action := range actions {
		if action.Separator {
			items = append(items, mygo.Separator())
			continue
		}
		if len(action.Submenu) > 0 {
			items = append(items, &mygo.MenuItem{Label: action.Label, Submenu: buildMenuItems(action.Submenu)})
			continue
		}
		click := action.Click
		items = append(items, &mygo.MenuItem{
			Label: action.Label, Accelerator: action.Accelerator, Disabled: action.Disabled,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				if click != nil {
					click()
				}
			},
		})
	}
	return items
}
