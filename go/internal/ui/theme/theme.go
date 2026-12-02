// Package theme carries the design tokens shared by every native view.
// Values follow the original macOS app's design system (../tinycast, tag
// v0.10.2), adapted to Windows 11 Acrylic/Mica backdrops, Segoe UI typography,
// and MyGo's widget metrics.
package theme

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Spacing tokens matching Theme.Spacing in ../tinycast/Tinycast/DesignSystem/Theme.swift.
const (
	SpaceXXS            float32 = 2
	SpaceXS             float32 = 4
	SpaceSM             float32 = 6
	SpaceMD             float32 = 8
	SpaceLG             float32 = 10
	SpaceXL             float32 = 12
	SpaceDialogInset    float32 = 18
	SpaceXXL            float32 = 20
	SpaceXXXL           float32 = 28
	SectionHeaderBottom float32 = 4
	SectionSpacing      float32 = 12
	EmojiSectionSpacing float32 = 14
)

// Radius tokens matching Theme.Radius (concentric rule: outer - gap = inner).
const (
	PanelRadius          float32 = 26
	DialogRadius         float32 = 20
	DialogSymbolRadius   float32 = 16
	MenuPanelRadius      float32 = 16
	EmojiCellRadius      float32 = 12
	RowRadius            float32 = 10
	CardRadius           float32 = 10
	MenuRowRadius        float32 = 10
	BarControlRadius     float32 = 8
	ControlRadius        float32 = 8
	AttachmentChipRadius float32 = 8
	TooltipRadius        float32 = 8
	MenuRadius           float32 = 6
	KeyCapRadius         float32 = 6
	ThumbnailRadius      float32 = 6
	RecorderKeyCapRadius float32 = 4
	GlyphRadius          float32 = 2
)

// Size tokens matching Theme.Size, with Windows-adapted control widths where
// Windows key names (e.g. "Ctrl+Shift+Space") are wider than macOS glyphs.
const (
	PanelWidth          float32 = 750
	PanelHeight         float32 = 475
	HeaderHeight        float32 = 44
	HeaderIconSlot      float32 = 22
	HeaderPadding       float32 = 10
	CompactHeight       float32 = HeaderHeight + HeaderPadding*2 // 64
	SearchHeight        float32 = 40
	BottomBarHeight     float32 = 52
	BarButtonHeight     float32 = 28
	MenuButton          float32 = 36
	RowHeight           float32 = 38
	RowIcon             float32 = 24
	ResultRowIcon       float32 = 26
	SectionHeaderHeight float32 = 22
	MenuIcon            float32 = 20
	MenuWidth           float32 = 276
	ActionMenuWidth     float32 = 320
	ClipboardListWidth  float32 = 290
	ColorDot            float32 = 8
	CalendarBarWidth    float32 = 3
	CalendarBarHeight   float32 = 18
	CheckboxSize        float32 = 16
	Hairline            float32 = 1

	// Keycaps: compact hints, standard palette caps, recorder caps, and hero caps.
	CompactKeyCap         float32 = 15
	RecorderKeyCap        float32 = 16
	KeyCapHeight          float32 = 18
	HeroKeyCap            float32 = 22
	ShortcutRecorderWidth float32 = 140 // Windows adaptation: fits "Ctrl+Shift+K"

	// Settings window metrics.
	SettingsWidth           float32 = 900
	SettingsHeight          float32 = 700
	SettingsSidebar         float32 = 215
	SettingsRow             float32 = 48
	SettingsRowIcon         float32 = 20
	SettingsSidebarGlyph    float32 = 14
	SettingsControlHeight   float32 = 28
	SettingsMaxContentWidth float32 = 700

	// Dialog, HUD, Notes, Quick Actions, and Emoji metrics.
	DialogCompactWidth    float32 = 310
	DialogWidth           float32 = 420
	DialogButtonHeight    float32 = 34
	DialogSymbolSize      float32 = 28
	DialogSymbolContainer float32 = 52
	DialogIconSize        float32 = 32
	HUDWidth              float32 = 200
	HUDHeight             float32 = 100
	HUDMaxWidth           float32 = 420
	VolumeTrackHeight     float32 = 6
	VolumeReadout         float32 = 44
	EmojiCell             float32 = 56
	EmojiGridInset        float32 = 16
	NoteTitlebar          float32 = 52
	NoteFooterHeight      float32 = 28
	QuickActionPanelWidth float32 = 520

	// Calculator answer card, from the original CalculatorCard and LeadCard.
	CalcResultFont    float32 = 22
	CalcBadgeFont     float32 = 10
	CalcArrowFont     float32 = 15
	CalcCardRadius    float32 = 10
	CalcCardInset     float32 = 8
	CalcCardGapY      float32 = 4
	CalcCardPaddingY  float32 = 28
	CalcCardPaddingX  float32 = 12
	CalcColumnPadding float32 = 8
	CalcColumnGap     float32 = 8
	CalcBadgePadX     float32 = 6
	CalcBadgePadY     float32 = 2
	CalcBadgeRadius   float32 = 6
)

// Typography tokens calibrated for Windows Segoe UI Variable / Segoe UI.
const (
	HeadingFont       float32 = 26
	PageTitleFont     float32 = 20
	SearchFont        float32 = 20
	PanelTitleFont    float32 = 15
	BodyFont          float32 = 13
	RowFont           float32 = 13
	FormLabelFont     float32 = 13
	HeroKeyCapFont    float32 = 13
	TrailingFont      float32 = 12
	BarFont           float32 = 12
	PageSubtitleFont  float32 = 12
	CodeFont          float32 = 12
	SectionFont       float32 = 11
	CaptionFont       float32 = 11
	KeyCapFont        float32 = 10
	CompactKeyCapFont float32 = 9.5

	MonospaceFont = "Cascadia Code, Consolas, monospace"
)

// Motion durations matching Theme.Duration in the Swift original.
const (
	DurationHover        = 120 * time.Millisecond
	DurationEnter        = 180 * time.Millisecond
	DurationExit         = 120 * time.Millisecond
	DurationDialogEnter  = 120 * time.Millisecond
	DurationDialogExit   = 100 * time.Millisecond
	DurationTooltip      = 150 * time.Millisecond
	DurationCopyFeedback = 1200 * time.Millisecond
)

// HoverAnim returns the restrained 120ms ease-out animation for pointer hover
// and selection color transitions.
func HoverAnim() ui.Animation {
	return ui.Animation{Duration: DurationHover, Ease: ui.EaseOut}
}

// EnterAnim returns the 180ms ease-out animation for appearing surfaces.
func EnterAnim() ui.Animation {
	return ui.Animation{Duration: DurationEnter, Ease: ui.EaseOut}
}

// ExitAnim returns the 120ms ease-out animation for dismissing surfaces.
func ExitAnim() ui.Animation {
	return ui.Animation{Duration: DurationExit, Ease: ui.EaseOut}
}

// Tokens is one appearance. Views use ForContext to follow the desktop accent.
type Tokens struct {
	Dark bool

	// Solid fallback backgrounds (used when Windows glass backdrop is disabled).
	Page         ui.Color
	Surface      ui.Color
	SurfaceHover ui.Color
	SurfacePress ui.Color

	// Panel rim & inner sheen for borderless floating surfaces.
	PanelBorder         ui.Color
	PanelInnerHighlight ui.Color

	// Unified alpha-ramp borders & hairlines.
	Border     ui.Color
	Separator  ui.Color
	Line       ui.Color
	Line2      ui.Color
	Card2      ui.Color
	CardFill   ui.Color
	CardStroke ui.Color
	CardHover  ui.Color

	// Translucent floating control surfaces (bottom bar capsule, menu circle).
	GlassFrost      ui.Color
	GlassPillFill   ui.Color
	GlassPillBorder ui.Color

	// Control surface ramp: resting < hover < pressed (fixed in both appearances).
	ControlSurface ui.Color
	ControlHover   ui.Color
	ControlPress   ui.Color

	// High-contrast elevated floating overlays (Popovers, Dialogs, HUDs, Toasts).
	// Windows adaptation: in-window overlays do not get per-element Acrylic blur,
	// so they carry high opacity to prevent underlying text bleed-through.
	PopoverSurface ui.Color
	PopoverBorder  ui.Color
	PopoverShadow  ui.Color
	TooltipSurface ui.Color
	TooltipShadow  ui.Color
	DialogDimming  ui.Color

	// Ink & text hierarchy (white alpha ramp in Dark, black alpha ramp in Light).
	Muted           ui.Color
	Text            ui.Color
	TextSecondary   ui.Color
	TextTertiary    ui.Color
	MenuSymbol      ui.Color
	NoteText        ui.Color
	IconPlaceholder ui.Color
	Sheen           ui.Color
	Fg2             ui.Color
	Faint           ui.Color
	CtlFg           ui.Color

	// Selection & hover fills (Selection always takes precedence over RowHover).
	Selection     ui.Color
	RowHover      ui.Color
	MenuHover     ui.Color
	TextSelection ui.Color
	PillHover     ui.Color

	// Brand, accent, and modal button semantic tints.
	Brand              ui.Color
	Accent             ui.Color
	AccentHover        ui.Color
	AccentPressed      ui.Color
	AccentSoft         ui.Color
	AccentText         ui.Color
	Focus              ui.Color
	PrimaryAction      ui.Color
	PrimaryActionSoft  ui.Color
	PrimaryActionHover ui.Color
	PrimaryActionPress ui.Color

	// Semantic status hues & soft fills.
	Destructive      ui.Color
	DestructiveSoft  ui.Color
	DestructiveHover ui.Color
	DestructivePress ui.Color
	Success          ui.Color
	GreenSoft        ui.Color
	RedSoft          ui.Color
	Amber            ui.Color
	AmberSoft        ui.Color

	// Scrim, Emoji grid, and AI Chat composer marks.
	Scrim            ui.Color
	EmojiCell        ui.Color
	EmojiHover       ui.Color
	EmojiSelected    ui.Color
	EmojiInnerBorder ui.Color
	ComposerSend     ui.Color
	ComposerSendInk  ui.Color
}

func For(dark bool) Tokens {
	if dark {
		return Dark()
	}
	return Light()
}

// ForContext keeps the original's neutral ink ramp while using the desktop's
// accent for native controls. Preferences are refreshed by MyGo on system changes.
func ForContext(c *ui.Context) Tokens {
	t := For(c.Theme().Dark)
	if accent := c.Preferences().Accent; accent.A > 0 {
		t = t.withAccent(accent)
	}
	return t
}

func (t Tokens) withAccent(accent ui.Color) Tokens {
	black, white := ui.RGB(0, 0, 0), ui.RGB(255, 255, 255)
	accent = ui.RGB(accent.R, accent.G, accent.B)
	t.Accent = accent
	// Compare contrast in linear sRGB, including for bright Windows accents.
	linear := func(channel uint8) float64 {
		x := float64(channel) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	luminance := 0.2126*linear(accent.R) + 0.7152*linear(accent.G) + 0.0722*linear(accent.B)
	t.AccentText = white
	shade := black
	if (luminance+0.05)/0.05 > 1.05/(luminance+0.05) {
		t.AccentText = black
		shade = white
	}
	// Move away from the text color, so hover/press never weaken its contrast.
	t.AccentHover = accent.Mix(shade, 0.10)
	t.AccentPressed = accent.Mix(shade, 0.18)
	t.AccentSoft = accent.Alpha(0.12)
	t.TextSelection = accent.Alpha(0.25)
	t.Focus = accent.Alpha(0.55)

	// Modal primary action button uses a translucent tinted pill with legible ink
	// (matching ModalActionButtonStyle in the Swift original). Ensure ink stays
	// legible against dark or light elevated popover surfaces.
	primaryInk := accent
	if t.Dark {
		t.AccentSoft = accent.Alpha(0.18)
		t.TextSelection = accent.Alpha(0.35)
		t.Focus = accent.Mix(white, 0.2).Alpha(0.60)
		if luminance < 0.28 {
			primaryInk = accent.Mix(white, 0.35)
		}
	} else if luminance > 0.42 {
		primaryInk = accent.Mix(black, 0.30)
	}
	t.PrimaryAction = primaryInk
	t.PrimaryActionSoft = accent.Alpha(0.18)
	t.PrimaryActionHover = accent.Alpha(0.26)
	t.PrimaryActionPress = accent.Alpha(0.36)
	return t
}

// PanelBackground leaves Windows Acrylic visible. DWM supplies its own tint
// and contrast treatment; adding the macOS scrim on top washes out the blur.
// Unsupported systems and disabled glass use a crisp solid surface.
func (t Tokens) PanelBackground(material bool) ui.Color {
	if material {
		return ui.Transparent
	}
	return t.Surface
}

// PageBackground leaves Windows Mica/Acrylic visible on Settings and document
// windows when glass is enabled, falling back to the solid page layer when off.
func (t Tokens) PageBackground(material bool) ui.Color {
	if material {
		return ui.Transparent
	}
	return t.Page
}

// EdgeFadeColor returns the solid-to-transparent edge dissolve base color for
// scrolling lists. In solid mode it matches Surface seamlessly; in Acrylic mode
// it uses a subtle low-alpha atmospheric scrim that softens scrolled rows
// approaching the floating header/footer without opaque banding.
func (t Tokens) EdgeFadeColor(material bool) ui.Color {
	if !material {
		return t.Surface
	}
	if t.Dark {
		return ui.RGBA(20, 20, 24, 0.72)
	}
	return ui.RGBA(246, 246, 248, 0.76)
}

func Light() Tokens {
	destructive := ui.Hex("#dc2626")
	return Tokens{
		Page:                ui.Hex("#f3f3f6"),
		Surface:             ui.Hex("#fbfbfc"),
		SurfaceHover:        ui.RGBA(0, 0, 0, 0.05),
		SurfacePress:        ui.RGBA(0, 0, 0, 0.10),
		PanelBorder:         ui.RGBA(0, 0, 0, 0.12),
		PanelInnerHighlight: ui.RGBA(255, 255, 255, 0.75),
		Border:              ui.RGBA(0, 0, 0, 0.18),
		Separator:           ui.RGBA(0, 0, 0, 0.12),
		Line:                ui.RGBA(0, 0, 0, 0.12),
		Line2:               ui.RGBA(0, 0, 0, 0.07),
		Card2:               ui.RGBA(0, 0, 0, 0.03),
		CardFill:            ui.RGBA(0, 0, 0, 0.04),
		CardStroke:          ui.RGBA(0, 0, 0, 0.10),
		CardHover:           ui.RGBA(0, 0, 0, 0.07),
		GlassFrost:          ui.RGBA(255, 255, 255, 0.55),
		GlassPillFill:       ui.RGBA(255, 255, 255, 0.72),
		GlassPillBorder:     ui.RGBA(0, 0, 0, 0.10),
		// Strictly ascending ramp matching Theme.swift (light: 0.08 / 0.14 / 0.20).
		ControlSurface:   ui.RGBA(0, 0, 0, 0.08),
		ControlHover:     ui.RGBA(0, 0, 0, 0.14),
		ControlPress:     ui.RGBA(0, 0, 0, 0.20),
		PopoverSurface:   ui.RGBA(250, 250, 252, 0.97),
		PopoverBorder:    ui.RGBA(0, 0, 0, 0.12),
		PopoverShadow:    ui.RGBA(0, 0, 0, 0.16),
		TooltipSurface:   ui.RGBA(252, 252, 254, 0.98),
		TooltipShadow:    ui.RGBA(0, 0, 0, 0.18),
		DialogDimming:    ui.RGBA(0, 0, 0, 0.34),
		Muted:            ui.RGBA(0, 0, 0, 0.08),
		Text:             ui.RGB(0, 0, 0),
		TextSecondary:    ui.RGBA(0, 0, 0, 0.60),
		TextTertiary:     ui.RGBA(0, 0, 0, 0.42),
		MenuSymbol:       ui.RGBA(0, 0, 0, 0.70),
		NoteText:         ui.RGBA(0, 0, 0, 0.85),
		IconPlaceholder:  ui.RGBA(0, 0, 0, 0.06),
		Sheen:            ui.RGBA(0, 0, 0, 0.04),
		Fg2:              ui.RGBA(0, 0, 0, 0.60),
		Faint:            ui.RGBA(0, 0, 0, 0.18),
		CtlFg:            ui.RGBA(0, 0, 0, 0.60),
		Selection:        ui.RGBA(0, 0, 0, 0.09),
		RowHover:         ui.RGBA(0, 0, 0, 0.045),
		MenuHover:        ui.RGBA(0, 0, 0, 0.09),
		PillHover:        ui.RGBA(0, 0, 0, 0.10),
		Brand:            ui.RGB(134, 59, 255),
		Destructive:      destructive,
		DestructiveSoft:  destructive.Alpha(0.14),
		DestructiveHover: destructive.Alpha(0.22),
		DestructivePress: destructive.Alpha(0.32),
		Success:          ui.Hex("#16a34a"),
		GreenSoft:        ui.RGBA(22, 163, 74, 0.12),
		RedSoft:          ui.RGBA(220, 38, 38, 0.10),
		Amber:            ui.Hex("#d97706"),
		AmberSoft:        ui.RGBA(217, 119, 6, 0.12),
		Scrim:            ui.RGBA(255, 255, 255, 0.55),
		EmojiCell:        ui.RGBA(0, 0, 0, 0.04),
		EmojiHover:       ui.RGBA(0, 0, 0, 0.34),
		EmojiSelected:    ui.RGBA(0, 0, 0, 0.72),
		EmojiInnerBorder: ui.RGBA(255, 255, 255, 0.72),
		ComposerSend:     ui.RGBA(0, 0, 0, 0.92),
		ComposerSendInk:  ui.RGB(255, 255, 255),
	}.withAccent(ui.Hex("#0078d4"))
}

func Dark() Tokens {
	destructive := ui.Hex("#f87171")
	return Tokens{
		Dark:                true,
		Page:                ui.Hex("#19191d"),
		Surface:             ui.Hex("#212126"),
		SurfaceHover:        ui.RGBA(255, 255, 255, 0.06),
		SurfacePress:        ui.RGBA(255, 255, 255, 0.12),
		PanelBorder:         ui.RGBA(255, 255, 255, 0.14),
		PanelInnerHighlight: ui.RGBA(255, 255, 255, 0.08),
		Border:              ui.RGBA(255, 255, 255, 0.20),
		Separator:           ui.RGBA(255, 255, 255, 0.10),
		Line:                ui.RGBA(255, 255, 255, 0.10),
		Line2:               ui.RGBA(255, 255, 255, 0.07),
		Card2:               ui.RGBA(255, 255, 255, 0.04),
		CardFill:            ui.RGBA(255, 255, 255, 0.05),
		CardStroke:          ui.RGBA(255, 255, 255, 0.10),
		CardHover:           ui.RGBA(255, 255, 255, 0.08),
		GlassFrost:          ui.RGBA(255, 255, 255, 0.06),
		GlassPillFill:       ui.RGBA(255, 255, 255, 0.09),
		GlassPillBorder:     ui.RGBA(255, 255, 255, 0.14),
		// Frozen dark baseline matching Theme.swift (dark: 0.10 / 0.16 / 0.24).
		ControlSurface:   ui.RGBA(255, 255, 255, 0.10),
		ControlHover:     ui.RGBA(255, 255, 255, 0.16),
		ControlPress:     ui.RGBA(255, 255, 255, 0.24),
		PopoverSurface:   ui.RGBA(34, 34, 40, 0.96),
		PopoverBorder:    ui.RGBA(255, 255, 255, 0.14),
		PopoverShadow:    ui.RGBA(0, 0, 0, 0.42),
		TooltipSurface:   ui.RGBA(28, 28, 34, 0.96),
		TooltipShadow:    ui.RGBA(0, 0, 0, 0.24),
		DialogDimming:    ui.RGBA(0, 0, 0, 0.34),
		Muted:            ui.RGBA(255, 255, 255, 0.10),
		Text:             ui.RGB(255, 255, 255),
		TextSecondary:    ui.RGBA(255, 255, 255, 0.60),
		TextTertiary:     ui.RGBA(255, 255, 255, 0.40),
		MenuSymbol:       ui.RGBA(255, 255, 255, 0.70),
		NoteText:         ui.RGBA(255, 255, 255, 0.90),
		IconPlaceholder:  ui.RGBA(255, 255, 255, 0.06),
		Sheen:            ui.RGBA(255, 255, 255, 0.04),
		Fg2:              ui.RGBA(255, 255, 255, 0.60),
		Faint:            ui.RGBA(255, 255, 255, 0.24),
		CtlFg:            ui.RGBA(255, 255, 255, 0.60),
		Selection:        ui.RGBA(255, 255, 255, 0.10),
		RowHover:         ui.RGBA(255, 255, 255, 0.05),
		MenuHover:        ui.RGBA(255, 255, 255, 0.10),
		PillHover:        ui.RGBA(255, 255, 255, 0.12),
		Brand:            ui.RGB(134, 59, 255),
		Destructive:      destructive,
		DestructiveSoft:  destructive.Alpha(0.18),
		DestructiveHover: destructive.Alpha(0.28),
		DestructivePress: destructive.Alpha(0.36),
		Success:          ui.Hex("#4ade80"),
		GreenSoft:        ui.RGBA(74, 222, 128, 0.15),
		RedSoft:          ui.RGBA(248, 113, 113, 0.15),
		Amber:            ui.Hex("#fbbf24"),
		AmberSoft:        ui.RGBA(251, 191, 36, 0.15),
		Scrim:            ui.RGBA(0, 0, 0, 0.40),
		EmojiCell:        ui.RGBA(255, 255, 255, 0.045),
		EmojiHover:       ui.RGBA(255, 255, 255, 0.42),
		EmojiSelected:    ui.RGBA(255, 255, 255, 0.92),
		EmojiInnerBorder: ui.RGBA(0, 0, 0, 0.72),
		ComposerSend:     ui.RGBA(255, 255, 255, 0.92),
		ComposerSendInk:  ui.RGBA(0, 0, 0, 0.85),
	}.withAccent(ui.Hex("#3b82f6"))
}

// Theme maps the tokens onto MyGo's widget theme. Background is the panel's
// own surface; Page is what a settings window paints behind its cards.
func (t Tokens) Theme() *ui.Theme {
	base := ui.LightTheme()
	if t.Dark {
		base = ui.DarkTheme()
	}
	base.Background = t.Surface
	base.Surface = t.ControlSurface
	base.SurfaceHover = t.ControlHover
	base.SurfacePressed = t.ControlPress
	base.Border = t.CardStroke
	base.Text = t.Text
	base.TextMuted = t.TextSecondary
	base.Accent = t.Accent
	base.AccentHover = t.AccentHover
	base.AccentPressed = t.AccentPressed
	base.AccentText = t.AccentText
	base.Danger = t.Destructive
	base.Warning = t.Amber
	base.Success = t.Success
	base.Selection = t.TextSelection
	base.Focus = t.Focus
	base.Inverse = t.Text
	base.InverseText = t.Surface
	base.Scrollbar = t.Faint
	base.ScrollbarWidth = 4
	base.Radius = ControlRadius
	base.Spacing = 4
	base.FontSize = BodyFont
	return base
}
