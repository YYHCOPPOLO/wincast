package icons

import (
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// Monochrome 24x24 vector glyphs rasterized as GPU coverage masks by ui.Icon.
// Strokes use uniform 1.8px rounded geometry to match Windows 11 Fluent and
// macOS SF Symbols optical weight across 100%-200% DPI scales.
const svgHeader = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#000000" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">`
const svgFooter = `</svg>`

var glyphPaths = map[string]string{
	// Navigation & chrome
	"search":         `<circle cx="11" cy="11" r="7"/><path d="m20 20-3.8-3.8"/>`,
	"chevron-left":   `<path d="m15 18-6-6 6-6"/>`,
	"chevron-right":  `<path d="m9 18 6-6-6-6"/>`,
	"chevron-down":   `<path d="m6 9 6 6 6-6"/>`,
	"x":              `<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`,
	"more":           `<circle cx="5" cy="12" r="1.4" fill="#000000" stroke="none"/><circle cx="12" cy="12" r="1.4" fill="#000000" stroke="none"/><circle cx="19" cy="12" r="1.4" fill="#000000" stroke="none"/>`,
	"plus":           `<path d="M12 5v14"/><path d="M5 12h14"/>`,
	"trash":          `<path d="M3 6h18"/><path d="M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2"/><path d="M19 6v13a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M10 11v6"/><path d="M14 11v6"/>`,
	"copy":           `<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>`,
	"check":          `<path d="M20 6 9 17l-5-5"/>`,
	"check-circle":   `<circle cx="12" cy="12" r="9"/><path d="m8.5 12.2 2.4 2.4 4.8-5"/>`,
	"alert-triangle": `<path d="M10.3 3.9 2.4 17.5a2 2 0 0 0 1.7 3h15.8a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0Z"/><path d="M12 9v4.2"/><circle cx="12" cy="16.8" r="0.9" fill="#000000" stroke="none"/>`,
	"info":           `<circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><circle cx="12" cy="8" r="0.9" fill="#000000" stroke="none"/>`,
	"edit":           `<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/>`,
	"external-link":  `<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>`,
	"arrow-right":    `<path d="M5 12h14"/><path d="m13 6 6 6-6 6"/>`,
	"filter":         `<path d="M3 5h18l-7 8v5l-4 2v-7Z"/>`,
	"refresh":        `<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v5h-5"/>`,
	"eye":            `<path d="M2 12s3.8-6.5 10-6.5S22 12 22 12s-3.8 6.5-10 6.5S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/>`,
	"eye-off":        `<path d="M9.9 5.2A10.4 10.4 0 0 1 12 5.5c6.2 0 10 6.5 10 6.5a17.6 17.6 0 0 1-3.3 4"/><path d="M6.6 6.6A17.7 17.7 0 0 0 2 12s3.8 6.5 10 6.5c1.5 0 2.9-.3 4.2-.9"/><path d="m3 3 18 18"/>`,
	"send":           `<path d="M12 19V5"/><path d="m6 11 6-6 6 6"/>`,
	"stop":           `<rect x="6" y="6" width="12" height="12" rx="2.5" fill="#000000" stroke="none"/>`,

	// Semantic & feature glyphs (also used for Settings sidebar 19 pages)
	"settings":    `<circle cx="12" cy="12" r="3.2"/><path d="M19.4 15a1.6 1.6 0 0 0 0.3 1.8l0.1 0.1a2 2 0 1 1 -2.8 2.8l-0.1 -0.1a1.6 1.6 0 0 0 -1.8 -0.3 1.6 1.6 0 0 0 -1 1.5V21a2 2 0 1 1 -4 0v-0.2a1.6 1.6 0 0 0 -1 -1.5 1.6 1.6 0 0 0 -1.8 0.3l-0.1 0.1a2 2 0 1 1 -2.8 -2.8l0.1 -0.1a1.6 1.6 0 0 0 0.3 -1.8 1.6 1.6 0 0 0 -1.5 -1H3a2 2 0 1 1 0 -4h0.2a1.6 1.6 0 0 0 1.5 -1 1.6 1.6 0 0 0 -0.3 -1.8l-0.1 -0.1a2 2 0 1 1 2.8 -2.8l0.1 0.1a1.6 1.6 0 0 0 1.8 0.3h0.1a1.6 1.6 0 0 0 1 -1.5V3a2 2 0 1 1 4 0v0.2a1.6 1.6 0 0 0 1 1.5 1.6 1.6 0 0 0 1.8 -0.3l0.1 -0.1a2 2 0 1 1 2.8 2.8l-0.1 0.1a1.6 1.6 0 0 0 -0.3 1.8v0.1a1.6 1.6 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-0.2a1.6 1.6 0 0 0 -1.4 1Z"/>`,
	"shield":      `<path d="M12 2.8 4.5 6v5.5c0 4.9 3.2 8.7 7.5 10 4.3-1.3 7.5-5.1 7.5-10V6L12 2.8Z"/>`,
	"apps":        `<rect x="3.5" y="3.5" width="7" height="7" rx="1.8"/><rect x="13.5" y="3.5" width="7" height="7" rx="1.8"/><rect x="3.5" y="13.5" width="7" height="7" rx="1.8"/><rect x="13.5" y="13.5" width="7" height="7" rx="1.8"/>`,
	"sliders":     `<path d="M4 7h16"/><circle cx="9" cy="7" r="2.2" fill="#000000" stroke="none"/><path d="M4 12h16"/><circle cx="15" cy="12" r="2.2" fill="#000000" stroke="none"/><path d="M4 17h16"/><circle cx="10" cy="17" r="2.2" fill="#000000" stroke="none"/>`,
	"bolt":        `<path d="M13 2.5 4.5 13h6.5l-1 8.5L19.5 11H13l0-8.5Z"/>`,
	"terminal":    `<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="m7.5 9.5 3 2.5-3 2.5"/><path d="M12.5 14.5h4"/>`,
	"link":        `<path d="M10 13a5 5 0 0 0 7.1 0l2.4-2.4a5 5 0 0 0-7.1-7.1L11 4.9"/><path d="M14 11a5 5 0 0 0-7.1 0l-2.4 2.4a5 5 0 0 0 7.1 7.1L13 19.1"/>`,
	"sparkles":    `<path d="M12 3 13.8 8.2 19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8L12 3Z"/><path d="M18.5 15.5 19.3 17.7 21.5 18.5 19.3 19.3 18.5 21.5 17.7 19.3 15.5 18.5 17.7 17.7 18.5 15.5Z"/>`,
	"wand":        `<path d="m4 20 11 -11"/><path d="m14 5 1.5 -2 1.5 2 2 1.5 -2 1.5 -1.5 2 -1.5 -2 -2 -1.5 2 -1.5Z"/><path d="m18.5 13.5 1 1 1 -1"/><path d="m9 4 0.8 0.8 0.8 -0.8"/>`,
	"file-search": `<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8Z"/><path d="M14 3v5h5"/><circle cx="11.5" cy="14" r="2.8"/><path d="m15.8 18.3-2.2-2.2"/>`,
	"file":        `<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8Z"/><path d="M14 3v5h5"/>`,
	"file-text":   `<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8Z"/><path d="M14 3v5h5"/><path d="M8.5 13h7"/><path d="M8.5 16.5h5"/>`,
	"folder":      `<path d="M3 7a2 2 0 0 1 2-2h4.2l2 2.2H19a2 2 0 0 1 2 2v8.8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/>`,
	"image":       `<rect x="3" y="4" width="18" height="16" rx="2.5"/><circle cx="8.5" cy="9" r="1.5"/><path d="m21 15.5-4.8-4.8L7 20"/>`,
	"note":        `<path d="M15.5 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7.5Z"/><path d="M15 3v5h5"/><path d="M8 12.5h8"/><path d="M8 16h5.5"/>`,
	"snippet":     `<path d="M8 5a2 2 0 0 0-2 2v3a2 2 0 0 1-2 2 2 2 0 0 1 2 2v3a2 2 0 0 0 2 2"/><path d="M16 5a2 2 0 0 1 2 2v3a2 2 0 0 0 2 2 2 2 0 0 0-2 2v3a2 2 0 0 1-2 2"/>`,
	"window":      `<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="M3 9h18"/><path d="M11 9v11"/>`,
	"clipboard":   `<rect x="8" y="2.5" width="8" height="3.5" rx="1"/><path d="M16 4h2a2 2 0 0 1 2 2v13.5a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/>`,
	"emoji":       `<circle cx="12" cy="12" r="9"/><path d="M8.5 14.5a4.5 4.5 0 0 0 7 0"/><circle cx="9.2" cy="9.8" r="1" fill="#000000" stroke="none"/><circle cx="14.8" cy="9.8" r="1" fill="#000000" stroke="none"/>`,
	"calendar":    `<rect x="3" y="5" width="18" height="16" rx="2.5"/><path d="M8 3v4"/><path d="M16 3v4"/><path d="M3 10h18"/>`,
	"puzzle":      `<path d="M14.5 4a2 2 0 1 1 2 2H19a1.5 1.5 0 0 1 1.5 1.5v3a2 2 0 1 0 0 4v3A1.5 1.5 0 0 1 19 19h-3.5a2 2 0 1 1-4 0H8a1.5 1.5 0 0 1-1.5-1.5v-3a2 2 0 1 1 0-4v-3A1.5 1.5 0 0 1 8 6h2.5a2 2 0 1 1 4-2Z"/>`,
	"archive":     `<rect x="3" y="4" width="18" height="4.5" rx="1.2"/><path d="M5 8.5v9.5a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8.5"/><path d="M10 13h4"/>`,
	"calculator":  `<rect x="4.5" y="3" width="15" height="18" rx="2.5"/><path d="M8 7.5h8"/><path d="M8 12h2"/><path d="M14 12h2"/><path d="M8 16h2"/><path d="M14 16h2"/>`,
	"clock":       `<circle cx="12" cy="12" r="9"/><path d="M12 7.5V12l3 2"/>`,
	"pin":         `<path d="M12 17v5"/><path d="M8.5 3.5h7l-1 5.5 2.5 2.5v1.5h-10v-1.5L9.5 9l-1-5.5Z"/>`,
	"star":        `<path d="m12 3.2 2.7 5.5 6.1.9-4.4 4.3 1 6.1-5.4-2.9-5.4 2.9 1-6.1-4.4-4.3 6.1-.9L12 3.2Z"/>`,
	"star-filled": `<path d="m12 3.2 2.7 5.5 6.1.9-4.4 4.3 1 6.1-5.4-2.9-5.4 2.9 1-6.1-4.4-4.3 6.1-.9L12 3.2Z" fill="#000000" stroke="#000000"/>`,
	"book":        `<path d="M4 5.5A2.5 2.5 0 0 1 6.5 3H12v17H6.5A2.5 2.5 0 0 0 4 22Z"/><path d="M20 5.5A2.5 2.5 0 0 0 17.5 3H12v17h5.5a2.5 2.5 0 0 1 2.5 2Z"/>`,
	"keyboard":    `<rect x="2.5" y="6" width="19" height="12" rx="2.5"/><path d="M6.5 10h.5"/><path d="M10 10h.5"/><path d="M13.5 10h.5"/><path d="M17 10h.5"/><path d="M8 14h8"/>`,
	"volume":      `<path d="M11 5.5 6.5 9.2H3.5v5.6h3L11 18.5Z"/><path d="M15.2 8.8a4.5 4.5 0 0 1 0 6.4"/><path d="M18.2 6.2a8.2 8.2 0 0 1 0 11.6"/>`,
	"heart":       `<path d="M12 20.3S4 15.2 4 9.5A4.7 4.7 0 0 1 12 6.3a4.7 4.7 0 0 1 8 3.2c0 5.7-8 10.8-8 10.8Z"/>`,
}

var parsedGlyphs = sync.OnceValue(func() map[string]*ui.SVG {
	result := make(map[string]*ui.SVG, len(glyphPaths))
	for name, body := range glyphPaths {
		result[name] = ui.MustParseSVG([]byte(svgHeader + body + svgFooter))
	}
	return result
})

// Glyph returns a monochrome vector glyph by name for use with ui.Icon.
func Glyph(name string) *ui.SVG {
	return parsedGlyphs()[name]
}

// ForSettingsTab maps each of the 19 Settings tab IDs to its sidebar glyph.
func ForSettingsTab(tabID string) *ui.SVG {
	switch tabID {
	case "general":
		return Glyph("settings")
	case "permissions":
		return Glyph("shield")
	case "applications":
		return Glyph("apps")
	case "system-settings":
		return Glyph("sliders")
	case "system-actions":
		return Glyph("bolt")
	case "commands":
		return Glyph("terminal")
	case "quicklinks":
		return Glyph("link")
	case "ai":
		return Glyph("sparkles")
	case "quick-actions":
		return Glyph("wand")
	case "file-search":
		return Glyph("file-search")
	case "notes":
		return Glyph("note")
	case "snippets":
		return Glyph("snippet")
	case "window-management":
		return Glyph("window")
	case "clipboard":
		return Glyph("clipboard")
	case "emoji":
		return Glyph("emoji")
	case "calendar":
		return Glyph("calendar")
	case "extensions":
		return Glyph("puzzle")
	case "backup":
		return Glyph("archive")
	case "about":
		return Glyph("info")
	default:
		return Glyph("settings")
	}
}

// GlyphForFallback maps legacy text fallbacks (such as "TXT", "DIR", "AI", "=")
// to crisp monochrome glyphs so lists never fall back to colored letter avatars.
func GlyphForFallback(fallback string) *ui.SVG {
	switch strings.ToUpper(strings.TrimSpace(fallback)) {
	case "N", "NOTE":
		return Glyph("note")
	case "=":
		return Glyph("calculator")
	case "AI":
		return Glyph("sparkles")
	case "DIR", "FOLDER":
		return Glyph("folder")
	case "FILE":
		return Glyph("file")
	case "TXT", "TEXT":
		return Glyph("file-text")
	case "URL", "LINK":
		return Glyph("link")
	case "IMG", "IMAGE", "图", "图片":
		return Glyph("image")
	case "CAL", "MEET", "日程":
		return Glyph("calendar")
	case "EXT":
		return Glyph("puzzle")
	default:
		return nil
	}
}
