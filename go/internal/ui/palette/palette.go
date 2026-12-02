package palette

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/YYHCOPPOLO/wincast/go/internal/domain"
	domainai "github.com/YYHCOPPOLO/wincast/go/internal/domain/ai"
	domaincalc "github.com/YYHCOPPOLO/wincast/go/internal/domain/calculator"
	"github.com/YYHCOPPOLO/wincast/go/internal/domain/emoji"
	"github.com/YYHCOPPOLO/wincast/go/internal/domain/extension"
	filesearch "github.com/YYHCOPPOLO/wincast/go/internal/domain/filesearch"
	"github.com/YYHCOPPOLO/wincast/go/internal/domain/meeting"
	domainuninstall "github.com/YYHCOPPOLO/wincast/go/internal/domain/uninstall"
	"github.com/YYHCOPPOLO/wincast/go/internal/features/clipboard"
	files "github.com/YYHCOPPOLO/wincast/go/internal/features/filesearch"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/chat"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/components"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

type Mode uint8

const (
	ModeLauncher Mode = iota
	ModeDictionary
	ModeClipboard
	ModeCalculatorHistory
	ModeEmoji
	ModeArguments
	ModeFileSearch
	ModeSchedule
	ModeUninstall
	ModeAI
	ModeAIHistory
	ModeExtension
)

// Callbacks are the user's intent. The view never performs I/O and never
// holds a repository; the app decides what an action means.
type Callbacks struct {
	Open             func(domain.Application)
	Hide             func()
	Menu             func()
	AppMenu          func()
	CopyText         func(string, bool)
	Icon             func(domain.Application) *ui.Bitmap
	Filtered         func(time.Duration, int)
	Search           func(query string, showHidden bool) []domain.Application
	Favorite         func(byte)
	FavoriteSlot     func(byte) string
	ToggleFavorite   func()
	ToggleExpanded   func()
	ExpandedChanged  func()
	SaveAlias        func(domain.Application, string)
	SetHidden        func(domain.Application, bool)
	ToggleShowHidden func()

	ClipboardSearch    func(query string, filter clipboard.Filter) []clipboard.Item
	ClipboardPaste     func(clipboard.Item)
	ClipboardCopy      func(clipboard.Item)
	ClipboardPin       func(clipboard.Item)
	ClipboardDelete    func(clipboard.Item)
	ClipboardImage     func(clipboard.Item) (*ui.Bitmap, bool)
	ClipboardThumbnail func(clipboard.Item) (*ui.Bitmap, bool)
	ClipboardPinned    func(byte)
	SetClipboardFilter func(clipboard.Filter)

	Calculate             func(query string) *domaincalc.Result
	CalculatorHistory     func(query string) []domaincalc.HistoryEntry
	CopyCalculator        func(domaincalc.Result)
	CopyCalculatorHistory func(domaincalc.HistoryEntry)
	OpenCalculatorHistory func()

	EmojiSearch    func(query string, tone emoji.SkinTone) []emoji.Emoji
	EmojiPaste     func(string)
	CycleEmojiTone func() emoji.SkinTone
	SetEmojiTone   func(emoji.SkinTone)

	SubmitArguments          func(domain.Application, []string)
	SubmitExtensionArguments func(domain.Application, []string)
	ExtensionPickFiles       func(multiple, directories, files bool) []string
	ExtensionImage           func(url string) *ui.Bitmap

	FileSearch   func(query string)
	OpenFile     func(filesearch.Hit)
	RevealFile   func(filesearch.Hit)
	CopyFilePath func(filesearch.Hit)

	JoinMeeting     func(meeting.Event)
	CopyMeetingLink func(meeting.Event)

	ConfirmUninstall    func()
	CopyUninstallPath   func(string)
	RevealUninstallPath func(string)

	AISend      func(string)
	AICancel    func()
	AINew       func()
	AIHistory   func(string) []domainai.Conversation
	AIOpen      func(string)
	AIModelMenu func()
	AILeave     func(string)

	ApplyVolume func(float64)
	CloseVolume func()

	ExtensionStart       func(entryID string)
	ExtensionDispatch    func(session, handler, argsJSON string)
	ExtensionPop         func(session string) bool
	ExtensionLeave       func()
	ExtensionClose       func()
	ExtensionPreferences func(extensionName, commandName string)
}

// View is UI-thread-owned display state. Callbacks send user intent back to
// the app; no disk, SQL or shell work runs as the view is constructed.
type View struct {
	Query                  string
	Apps                   []domain.Application
	Results                []domain.Application
	Loading                bool
	Status                 string
	Shortcut               string
	ClipboardShortcut      string
	Chinese                bool
	Expanded               bool
	ShowHidden             bool
	ShowFavoritesInCompact bool
	CompactFavorites       []domain.Application
	Draggable              bool
	Chosen                 int
	Input                  ui.Handle
	inputText              *ui.TextBuffer
	list                   ui.ListState
	AliasOpen              bool
	AliasText              string
	AliasTarget            domain.Application
	aliasInput             ui.Handle
	callbacks              Callbacks
	Mode                   Mode
	launcherQuery          string
	DictionaryAvailable    bool
	DictionaryLoading      bool
	DictionaryError        string
	Definition             *Definition
	Suggestions            []string
	PendingToast           string
	dictionaryScroll       ui.ScrollState
	OnLookup               func(string)

	ClipboardItems     []clipboard.Item
	ClipboardFilter    clipboard.Filter
	ClipboardAvailable bool
	ClipboardError     string
	ClipboardChosen    int
	ClipboardZoomOpen  bool
	clipboardList      ui.ListState
	clipboardPreview   ui.ScrollState
	clipboardPreviewID string

	CalcResult      *domaincalc.Result
	CalcHistory     []domaincalc.HistoryEntry
	calcHistoryList ui.ListState

	EmojiItems  []emoji.Emoji
	EmojiTone   emoji.SkinTone
	EmojiChosen int
	emojiScroll ui.ScrollState
	emojiReveal bool

	Argument     *ArgumentForm
	argumentList ui.ListState

	FileSearchItems []filesearch.Hit
	FileSearchState files.State
	FileSearchError string
	fileSearchList  ui.ListState

	ScheduleEvents  []meeting.Event
	ScheduleItems   []meeting.Event
	ScheduleLoading bool
	ScheduleError   string
	scheduleList    ui.ListState

	UninstallTarget  string
	UninstallAll     []domainuninstall.Candidate
	UninstallItems   []domainuninstall.Candidate
	UninstallLoading bool
	UninstallError   string
	uninstallList    ui.ListState

	AIMessages      []domainai.ChatMessage
	AINotice        string
	AIThinking      bool
	AIStreaming     bool
	AIAvailable     bool
	AIModelLabel    string
	aiScroll        ui.ScrollState
	aiDraft         string
	AIHistoryItems  []domainai.Conversation
	AIHistoryChosen int
	aiHistoryList   ui.ListState

	ExtensionSession     string
	ExtensionTree        *extension.Tree
	ExtensionScreen      *ExtensionScreen
	ExtensionTitle       string
	ExtensionAssets      string
	ExtensionLoading     bool
	ExtensionError       string
	ExtensionNotice      string
	ExtensionChosen      int
	ExtensionActions     bool
	ExtensionActionAt    int
	ExtensionActionQuery string
	extensionList        ui.ListState
	extensionDetail      ui.ScrollState
	extensionForm        map[string]*extensionFieldState
	extensionIconCache   map[string]*ui.Bitmap
	extensionVectorCache map[string]*ui.SVG
	extensionSplit       float32
	extensionCloseSeen   string
	extensionClearSeen   string

	VolumeOpen  bool
	VolumeValue float64
}

func New(chinese bool, callbacks Callbacks) *View {
	return &View{Chinese: chinese, Expanded: true, Chosen: -1, ClipboardChosen: -1,
		inputText: ui.NewTextBuffer(""), callbacks: callbacks}
}

func (v *View) Text(zh, en string) string {
	if v.Chinese {
		return zh
	}
	return en
}

// FocusAlias moves the keyboard focus into the alias field after the modal
// has been built.
func (v *View) FocusAlias() { v.aliasInput.Focus() }

func (v *View) Render(c *ui.Context) {
	tokens := theme.ForContext(c)
	c.SetTheme(tokens.Theme())
	// ResultList scopes its widget theme with SetTheme, which also resets the
	// root background. Restore the window surface after every child is built.
	defer c.Root().Background(tokens.PanelBackground(c.Vibrancy()))
	c.OnShortcut(ui.Ctrl, ui.KeyK, v.extensionMenuRequest)
	c.OnShortcut(0, ui.KeyEscape, v.escape)
	c.OnShortcut(0, ui.KeyDown, func() { v.moveVertical(1) })
	c.OnShortcut(0, ui.KeyUp, func() { v.moveVertical(-1) })
	if v.Mode == ModeEmoji ||
		(v.Mode == ModeExtension && v.ExtensionScreen != nil && v.ExtensionScreen.Kind == extensionGrid) {
		c.OnShortcut(0, ui.KeyLeft, func() { v.moveHorizontal(-1) })
		c.OnShortcut(0, ui.KeyRight, func() { v.moveHorizontal(1) })
	}
	c.OnShortcut(0, ui.KeyEnter, v.open)
	if v.Mode == ModeAI && v.callbacks.AINew != nil {
		c.OnShortcut(ui.Ctrl, ui.KeyN, v.callbacks.AINew)
	}
	v.renderAlias(c, tokens)
	v.renderVolume(c, tokens)
	v.renderClipboardZoom(c, tokens)
	ui.Column(c).Fill().DrawOver(func(p *ui.Painter, r ui.Rect) {
		// Windows 11 frameless Acrylic windows clip to an 8 DIP DWM corner;
		// draw a crisp 1px outer rim and subtle top inner sheen so the panel
		// reads cleanly over both bright white and dark wallpapers.
		p.Stroke(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}, tokens.PanelBorder, 8, 1)
		p.Line(r.X+10, r.Y+1.5, r.X+r.W-10, r.Y+1.5, 1, tokens.PanelInnerHighlight)
	}).Children(func() {
		if v.Draggable && v.Mode == ModeLauncher {
			ui.Row(c).FillWidth().Height(theme.HeaderPadding).DragWindow()
		}
		// Header horizontal inset = SpaceMD*2 (16) + 26 icon slot + SpaceLG (10) = 52 DIP,
		// matching the exact X origin of every ResultRow's title column.
		ui.Row(c).Height(theme.HeaderHeight+2*theme.HeaderPadding).
			Padding(theme.HeaderPadding, theme.SpaceMD*2).Gap(theme.SpaceLG).AlignItems(ui.Center).Children(func() {
			if v.Mode == ModeLauncher {
				ui.Row(c).Size(theme.ResultRowIcon, theme.ResultRowIcon).Center().Role(ui.RoleNone).Children(func() {
					ui.Icon(c, icons.Glyph("search")).Size(18, 18).TextColor(tokens.TextSecondary)
				})
			} else {
				v.backButton(c, tokens)
			}
			placeholder := v.Text("搜索应用程序…", "Search applications…")
			switch v.Mode {
			case ModeDictionary:
				placeholder = v.Text("查询词典…", "Look up a word…")
			case ModeClipboard:
				placeholder = v.Text("搜索剪贴板…", "Search clipboard…")
			case ModeCalculatorHistory:
				placeholder = v.Text("搜索计算历史…", "Search calculator history…")
			case ModeEmoji:
				placeholder = v.Text("搜索 Emoji…", "Search emoji…")
			case ModeFileSearch:
				placeholder = v.Text("搜索文件和文件夹…", "Search files and folders…")
			case ModeSchedule:
				placeholder = v.Text("搜索日程…", "Search schedule…")
			case ModeUninstall:
				placeholder = v.Text("搜索卸载项…", "Search items…")
			case ModeAI:
				placeholder = v.Text("问点什么…", "Ask anything…")
			case ModeAIHistory:
				placeholder = v.Text("搜索对话…", "Search chats…")
			case ModeExtension:
				placeholder = v.extensionPlaceholder()
			case ModeArguments:
				if current := v.argumentCurrent(); current != nil {
					placeholder = current.Name
				} else {
					placeholder = v.Text("填写参数…", "Enter arguments…")
				}
			}
			field := ui.TextInputBufferBase(c, v.inputText).Bind(&v.Input).Grow(1).Height(theme.HeaderHeight).FontSize(theme.SearchFont).
				Placeholder(placeholder).Label(placeholder).OnTextKey(v.textKey)
			if v.Mode == ModeClipboard {
				// Keep arrow navigation with the focused search field even when
				// a single-line editor would otherwise leave the key unclaimed.
				field.OnShortcut(0, ui.KeyDown, func() { v.moveVertical(1) }).
					OnShortcut(0, ui.KeyUp, func() { v.moveVertical(-1) })
			}
			if field.Changed() {
				v.syncQuery(v.inputText.String())
			}
			if v.Mode == ModeLauncher {
				v.launcherTabHint(c, tokens)
			}
			if v.Mode == ModeClipboard && v.Expanded {
				v.clipboardFilterButton(c, tokens)
			}
			if v.Mode == ModeAI && v.Expanded {
				v.aiModelButton(c, tokens)
			}
			if v.Mode == ModeExtension && v.Expanded {
				v.extensionSearchAccessory(c, tokens)
			}
		})
		if !v.Expanded {
			if v.Mode == ModeLauncher && v.ShowFavoritesInCompact && len(v.CompactFavorites) > 0 {
				v.compactFavorites(c, tokens)
			}
			return
		}
		// No hard horizontal hairlines separating header/footer from the list;
		// EdgeFadeOverlay softly dissolves content approaching the floating bars.
		components.EdgeFadeOverlay(c, tokens, c.Vibrancy(), func() {
			switch v.Mode {
			case ModeDictionary:
				v.dictionaryBody(c, tokens)
			case ModeClipboard:
				v.clipboardBody(c, tokens)
			case ModeCalculatorHistory:
				v.calculatorHistoryBody(c, tokens)
			case ModeEmoji:
				v.emojiBody(c, tokens)
			case ModeFileSearch:
				v.fileSearchBody(c, tokens)
			case ModeSchedule:
				v.scheduleBody(c, tokens)
			case ModeUninstall:
				v.uninstallBody(c, tokens)
			case ModeAI:
				chat.Body(c, tokens, v.AIMessages, v.AINotice, v.AIThinking, v.AIStreaming, v.Chinese, &v.aiScroll, chat.BodyOptions{
					ModelLabel: v.AIModelLabel,
					OnCopy: func(text string) {
						if v.callbacks.CopyText != nil {
							v.callbacks.CopyText(text, false)
						}
					},
				})
			case ModeAIHistory:
				v.aiHistoryBody(c, tokens)
			case ModeArguments:
				v.argumentsBody(c, tokens)
			case ModeExtension:
				v.extensionBody(c, tokens)
				v.extensionFeedback(c, tokens)
			default:
				v.applications(c, tokens)
			}
		})
		status := v.Status
		if status == "" {
			status = v.defaultStatus()
		}
		primary, primaryEnabled, primaryDanger := v.primaryAction()
		showActions := v.callbacks.Menu != nil
		if v.Mode == ModeExtension {
			showActions = len(v.extensionVisibleActions()) > 0
		}
		components.PaletteFooter(c, tokens, components.PaletteFooterOptions{
			Status:         status,
			PrimaryLabel:   primary,
			PrimaryEnabled: primaryEnabled,
			PrimaryDanger:  primaryDanger,
			ActionsLabel:   v.Text("操作", "Actions"),
			ShowActions:    showActions,
			OnPrimary:      v.open,
			OnActions:      v.extensionMenuRequest,
			OnAppMenu:      v.callbacks.AppMenu,
		})
	})
	if v.Mode == ModeExtension && v.ExtensionActions {
		v.extensionActionsPanel(c, tokens)
	}
	if v.PendingToast != "" {
		c.Toast(v.PendingToast)
		v.PendingToast = ""
	}
}

func (v *View) defaultStatus() string {
	switch v.Mode {
	case ModeClipboard:
		if v.ClipboardError != "" {
			return v.ClipboardError
		}
		if !v.ClipboardAvailable {
			return v.Text("剪贴板存储不可用", "Clipboard storage is unavailable")
		}
		return v.Text("剪贴板历史", "Clipboard history")
	case ModeDictionary:
		return v.Text("ECDICT 词典", "ECDICT dictionary")
	case ModeCalculatorHistory:
		return v.Text("计算历史", "Calculator history")
	case ModeEmoji:
		return v.Text("Emoji 与符号 · 肤色 "+v.EmojiTone.Label(), "Emoji & Symbols · "+v.EmojiTone.Label())
	case ModeFileSearch:
		if v.FileSearchError != "" {
			return v.FileSearchError
		}
		if v.FileSearchState == files.Failed {
			return v.Text("文件搜索不可用", "File search is unavailable")
		}
		return v.Text("文件搜索", "File search")
	case ModeSchedule:
		if v.ScheduleError != "" {
			return v.ScheduleError
		}
		if v.ScheduleLoading {
			return v.Text("正在读取日历…", "Loading calendar…")
		}
		return v.Text("我的日程", "My schedule")
	case ModeUninstall:
		if v.UninstallError != "" {
			return v.UninstallError
		}
		if v.UninstallLoading {
			return v.Text("正在查找应用文件…", "Finding application files…")
		}
		selected := domainuninstall.SelectedCount(v.UninstallAll)
		return fmt.Sprintf(v.Text("已选择 %d / %d 项", "%d of %d selected"), selected, len(v.UninstallAll))
	case ModeAI:
		if v.AINotice != "" {
			return v.AINotice
		}
		if v.AIStreaming {
			return v.Text("正在回复…", "Streaming…")
		}
		return v.Text("AI 对话", "AI Chat")
	case ModeAIHistory:
		return fmt.Sprintf(v.Text("%d 段对话", "%d chats"), len(v.AIHistoryItems))
	case ModeExtension:
		return v.extensionStatus()
	case ModeArguments:
		return v.Text("填写模板参数", "Template arguments")
	default:
		return v.Shortcut
	}
}

// primaryAction names the footer pill and whether the current selection can
// act. The set mirrors what Enter does in open(), so the pill and the key
// never disagree.
func (v *View) primaryAction() (label string, enabled, danger bool) {
	switch v.Mode {
	case ModeDictionary:
		return "", false, false
	case ModeClipboard:
		active := v.ClipboardChosen >= 0 && v.ClipboardChosen < len(v.ClipboardItems)
		return v.Text("粘回", "Paste"), active, false
	case ModeCalculatorHistory:
		if v.Chosen < 0 && v.CalcResult != nil {
			return v.Text("复制答案", "Copy Answer"), true, false
		}
		active := v.Chosen >= 0 && v.Chosen < len(v.CalcHistory)
		return v.Text("复制结果", "Copy Result"), active, false
	case ModeEmoji:
		active := v.EmojiChosen >= 0 && v.EmojiChosen < len(v.EmojiItems)
		return v.Text("粘回", "Paste"), active, false
	case ModeFileSearch:
		active := v.Chosen >= 0 && v.Chosen < len(v.FileSearchItems)
		return v.Text("打开", "Open"), active, false
	case ModeSchedule:
		active := v.Chosen >= 0 && v.Chosen < len(v.ScheduleItems)
		return v.Text("入会", "Join"), active, false
	case ModeUninstall:
		return v.Text("卸载", "Uninstall"), len(v.UninstallAll) > 0, true
	case ModeAI:
		if v.AIStreaming {
			return v.Text("停止", "Stop"), true, false
		}
		return v.Text("发送", "Send"), strings.TrimSpace(v.Query) != "", false
	case ModeAIHistory:
		active := v.AIHistoryChosen >= 0 && v.AIHistoryChosen < len(v.AIHistoryItems)
		return v.Text("打开", "Open"), active, false
	case ModeExtension:
		return v.extensionPrimary()
	case ModeArguments:
		return v.Text("确认", "Confirm"), true, false
	}
	if v.Chosen < 0 && v.CalcResult != nil {
		return v.Text("复制答案", "Copy Answer"), true, false
	}
	active := v.Chosen >= 0 && v.Chosen < len(v.Results)
	return v.Text("打开", "Open"), active, false
}

// launcherTabHint renders a quiet, clickable Tab destination hint on the right
// edge of the launcher header — only when pressing Tab actually jumps there.
func (v *View) launcherTabHint(c *ui.Context, tokens theme.Tokens) {
	var icon *ui.SVG
	var label string
	switch {
	case strings.TrimSpace(v.Query) != "" && v.DictionaryAvailable:
		icon = icons.Glyph("book")
		label = v.Text("词典", "Dictionary")
	case strings.TrimSpace(v.Query) == "" && v.AIAvailable:
		icon = icons.Glyph("sparkles")
		label = "Quick AI"
	default:
		return
	}
	btn := components.BarButton(c, tokens, components.BarButtonOptions{
		Chrome:  components.BarButtonRounded,
		Tooltip: label + " (Tab)",
		Label:   label,
	}, func() {
		ui.Icon(c, icon).Size(13, 13).TextColor(tokens.TextTertiary)
		ui.Text(c, label).FontSize(theme.TrailingFont).FontWeight(500).TextColor(tokens.TextSecondary).SingleLine()
		components.KeyCapChip(c, tokens, "Tab", components.KeyCapOutlined, components.KeyCapCompact)
	})
	if btn.Clicked() {
		v.tab(false)
	}
}

func (v *View) renderVolume(c *ui.Context, tokens theme.Tokens) {
	if !v.VolumeOpen {
		return
	}
	components.ActionDialog(c, tokens, &v.VolumeOpen, components.DialogSpec{
		Icon:    icons.Glyph("volume"),
		Tone:    components.DialogToneNeutral,
		Title:   v.Text("设置系统音量", "Set Volume"),
		Message: v.Text("拖动滑块调整当前系统输出音量。", "Adjust the system output volume."),
		Width:   theme.DialogCompactWidth,
		Accessory: func() {
			ui.Row(c).FillWidth().Gap(theme.SpaceLG).AlignItems(ui.Center).Children(func() {
				ui.Slider(c, &v.VolumeValue, 0, 1).Grow(1).Label(v.Text("音量", "Volume"))
				ui.Text(c, fmt.Sprintf("%.0f%%", v.VolumeValue*100)).
					Font(theme.MonospaceFont).FontSize(theme.TrailingFont).FontWeight(600).
					TextColor(tokens.TextSecondary).Width(theme.VolumeReadout).TextAlign(ui.End).SingleLine()
			})
		},
		Actions: []components.DialogAction{
			{
				Label: v.Text("取消", "Cancel"),
				Role:  components.DialogRoleCancel,
				OnClick: func() {
					v.VolumeOpen = false
					if v.callbacks.CloseVolume != nil {
						v.callbacks.CloseVolume()
					}
				},
			},
			{
				Label: v.Text("应用", "Apply"),
				Role:  components.DialogRolePrimary,
				OnClick: func() {
					if v.callbacks.ApplyVolume != nil {
						v.callbacks.ApplyVolume(v.VolumeValue)
					}
					v.VolumeOpen = false
				},
			},
		},
		OnDismiss: func() {
			if v.callbacks.CloseVolume != nil {
				v.callbacks.CloseVolume()
			}
		},
	})
}

func (v *View) renderAlias(c *ui.Context, tokens theme.Tokens) {
	if !v.AliasOpen {
		return
	}
	components.ActionDialog(c, tokens, &v.AliasOpen, components.DialogSpec{
		Icon:    icons.Glyph("edit"),
		Tone:    components.DialogToneNeutral,
		Title:   v.Text("设置别名", "Set Alias"),
		Message: v.AliasTarget.Name,
		Width:   theme.DialogWidth,
		Accessory: func() {
			ui.TextInput(c, &v.AliasText).Bind(&v.aliasInput).Label(v.Text("别名", "Alias")).
				Placeholder(v.Text("输入简短别名后保存，留空则清除", "Type a short alias, or leave empty to clear")).
				FillWidth().OnSubmit(func() {
				if v.callbacks.SaveAlias != nil {
					v.callbacks.SaveAlias(v.AliasTarget, v.AliasText)
				}
				v.AliasOpen = false
			})
		},
		Actions: []components.DialogAction{
			{
				Label: v.Text("取消", "Cancel"),
				Role:  components.DialogRoleCancel,
				OnClick: func() {
					v.AliasOpen = false
				},
			},
			{
				Label: v.Text("保存", "Save"),
				Role:  components.DialogRolePrimary,
				OnClick: func() {
					if v.callbacks.SaveAlias != nil {
						v.callbacks.SaveAlias(v.AliasTarget, v.AliasText)
					}
					v.AliasOpen = false
				},
			},
		},
	})
}

// compactFavorites pins the first favorite slots under the compact search
// field as sleek icon chips with numbered KeyCap badges.
func (v *View) compactFavorites(c *ui.Context, tokens theme.Tokens) {
	ui.Row(c).FillWidth().Padding(theme.SpaceXS, theme.SpaceMD*2, theme.SpaceLG, theme.SpaceMD*2).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
		for index, app := range v.CompactFavorites {
			if index >= 5 {
				break
			}
			digit := byte('1' + index)
			entry := app
			chip := ui.ButtonBase(c).
				Height(30).
				Padding(0, theme.SpaceMD).
				Gap(theme.SpaceSM).
				AlignItems(ui.Center).
				Radius(theme.BarControlRadius).
				Border(1, tokens.CardStroke).
				Tooltip(entry.Name).
				Label(entry.Name).
				Cursor(ui.CursorPointer)
			target := tokens.CardFill
			if chip.Pressed() {
				target = tokens.ControlPress
			} else if chip.Hovered() {
				target = tokens.ControlHover
			}
			chip.Background(chip.AnimateColor("cf-bg", target, theme.HoverAnim())).Children(func() {
				vectorIcon := icons.ForEntry(entry)
				var bitmap *ui.Bitmap
				if vectorIcon == nil && v.callbacks.Icon != nil {
					bitmap = v.callbacks.Icon(entry)
				}
				if vectorIcon != nil {
					ui.Image(c, vectorIcon).Size(16, 16).Fit(ui.Contain).Role(ui.RoleNone)
				} else if bitmap != nil {
					ui.Image(c, bitmap).Size(16, 16).Fit(ui.Contain).Role(ui.RoleNone)
				} else {
					ui.Box(c).Size(16, 16).Radius(4).Background(tokens.IconPlaceholder).Role(ui.RoleNone)
				}
				ui.Text(c, truncateLabel(entry.Name, 12)).FontSize(theme.TrailingFont).FontWeight(500).
					TextColor(tokens.Text).SingleLine()
				components.KeyCapCompactChip(c, tokens, string([]byte{digit}))
			})
			if chip.Clicked() && v.callbacks.Favorite != nil {
				v.callbacks.Favorite(digit)
			}
		}
	})
}

func truncateLabel(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit-1]) + "…"
}

func (v *View) launcherSectionTitle(app domain.Application) string {
	if strings.TrimSpace(v.Query) != "" {
		return v.Text("结果", "Results")
	}
	if v.favoriteDigit(app.ID) != 0 {
		return v.Text("收藏", "Favorites")
	}
	switch app.Kind {
	case domain.KindCommand, domain.KindQuickAction:
		return v.Text("命令", "Commands")
	case domain.KindSystemSettings:
		return v.Text("系统设置", "System Settings")
	case domain.KindSystemAction:
		return v.Text("系统操作", "System Actions")
	case domain.KindWindowCommand:
		return v.Text("窗口管理", "Window Management")
	case domain.KindQuicklink:
		return v.Text("快捷链接", "Quicklinks")
	case domain.KindSnippet:
		return v.Text("片段", "Snippets")
	case domain.KindExtension:
		return v.Text("扩展", "Extensions")
	default:
		if v.ShowHidden {
			return v.Text("应用程序（含隐藏）", "Applications (including hidden)")
		}
		return v.Text("应用程序", "Applications")
	}
}

func (v *View) entryKindLabel(kind domain.Kind) string {
	switch kind {
	case domain.KindCommand:
		return v.Text("命令", "Command")
	case domain.KindQuickAction:
		return v.Text("快捷操作", "Quick Action")
	case domain.KindSystemSettings:
		return v.Text("系统设置", "System Settings")
	case domain.KindSystemAction:
		return v.Text("系统操作", "System Action")
	case domain.KindWindowCommand:
		return v.Text("窗口", "Window")
	case domain.KindQuicklink:
		return v.Text("快捷链接", "Quicklink")
	case domain.KindSnippet:
		return v.Text("片段", "Snippet")
	case domain.KindExtension:
		return v.Text("扩展", "Extension")
	default:
		return v.Text("应用", "Application")
	}
}

func (v *View) applications(c *ui.Context, tokens theme.Tokens) {
	v.calcCard(c, tokens)
	if len(v.Results) == 0 && v.CalcResult == nil {
		title := v.Text("没有匹配的应用程序", "No matching applications")
		subtitle := v.Text("尝试换一个关键词，或按 Tab 切换词典与 AI", "Try another search term, or press Tab for Dictionary / Quick AI")
		if v.Loading {
			title = v.Text("正在读取应用程序…", "Loading applications…")
			subtitle = ""
		}
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:     icons.Glyph("search"),
			Title:    title,
			Subtitle: subtitle,
		})
		return
	}
	v.list.Selected = &v.Chosen
	v.list.Label = func(i int) string { return v.Results[i].Name }
	list := components.ResultList(c, tokens, &v.list, len(v.Results), func(i int) {
		section := v.launcherSectionTitle(v.Results[i])
		showHeader := i == 0 || section != v.launcherSectionTitle(v.Results[i-1])
		if showHeader {
			ui.Column(c).FillWidth().Children(func() {
				components.SectionHeader(c, tokens, section, i == 0)
				v.row(c, i, tokens)
			})
			return
		}
		v.row(c, i, tokens)
	}).Grow(1).Padding(0, theme.SpaceMD).
		Label(v.Text("应用程序搜索结果", "Application search results"))
	if list.Submitted() {
		v.open()
	}
}

// calcCard mirrors the original CalculatorCard: expression and answer as two
// equal columns around a crisp vector arrow, each with its own pill, framed by
// subtle CardStroke with distinct selected vs hovered surfaces.
func (v *View) calcCard(c *ui.Context, tokens theme.Tokens) {
	if v.CalcResult == nil {
		return
	}
	result := v.CalcResult
	selected := v.Chosen < 0
	gap := float32(theme.SpaceMD)
	ui.Row(c).FillWidth().Padding(theme.CalcCardGapY, theme.CalcCardInset).Children(func() {
		card := ui.Row(c).FillWidth().
			Padding(theme.CalcCardPaddingY, theme.CalcCardPaddingX).
			Gap(gap).AlignItems(ui.Center).Radius(theme.CalcCardRadius).Cursor(ui.CursorPointer)
		target := tokens.CardFill
		border := tokens.CardStroke
		switch {
		case selected:
			target = tokens.Selection
			border = tokens.Border
		case card.Hovered():
			target = tokens.CardHover
		}
		card.Background(card.AnimateColor("calc-card", target, theme.HoverAnim())).
			Border(1, border).
			Children(func() {
				if result.IsError() {
					ui.Icon(c, icons.Glyph("alert-triangle")).Size(16, 16).TextColor(tokens.Amber)
					ui.Text(c, result.Display).FontSize(theme.RowFont).TextColor(tokens.TextSecondary).
						SingleLine().Grow(1)
					return
				}
				v.calcColumn(c, tokens, result.Expression, result.SourceBadge, 500)
				ui.Icon(c, icons.Glyph("arrow-right")).Size(16, 16).TextColor(tokens.TextTertiary)
				v.calcColumn(c, tokens, result.Display, result.TargetBadge, 600)
			})
		if card.Clicked() {
			v.choose(-1)
		}
	})
}

// calcColumn is one side of the answer card: the value with its connectors
// dimmed, and the word-name pill beneath it.
func (v *View) calcColumn(c *ui.Context, tokens theme.Tokens, text, badge string, weight int) {
	ui.Column(c).Grow(1).Basis(0).MinWidth(0).Padding(0, theme.CalcColumnPadding).
		Gap(theme.CalcColumnGap).AlignItems(ui.Center).Children(func() {
		ui.RichText(c, calcTextSpans(text, tokens)...).Font(theme.MonospaceFont).FontSize(theme.CalcResultFont).
			FontWeight(weight).TextColor(tokens.Text).TextAlign(ui.Center).
			SingleLine().FillWidth()
		if badge == "" {
			return
		}
		ui.Row(c).Padding(theme.CalcBadgePadY, theme.CalcBadgePadX+2).
			Radius(theme.CalcBadgeRadius).Background(tokens.ControlSurface).Children(func() {
			ui.Text(c, badge).FontSize(theme.CalcBadgeFont).FontWeight(500).
				TextColor(tokens.TextSecondary).SingleLine()
		})
	})
}

// calcConnectors are the words and operators the original dims, so the values
// they join read first.
var calcConnectors = map[string]bool{
	"to": true, "of": true, "off": true, "on": true, "as": true, "from": true,
	"ago": true, "at": true, "tip": true, "ratio": true, "average": true,
	"avg": true, "mean": true, "sum": true, "total": true, "round": true,
	"nearest": true, "and": true, "is": true, "what": true, "the": true,
	"next": true, "last": true, "+": true, "-": true, "×": true, "÷": true,
	"^": true, "→": true, "->": true, "mod": true,
}

// calcTextSpans builds one styled paragraph, dimming connectors. `in` is a
// unit after a value, so only the joining `in` in `10 in in cm` counts.
func calcTextSpans(text string, tokens theme.Tokens) []ui.Span {
	words := strings.Split(text, " ")
	spans := make([]ui.Span, 0, len(words)*2)
	for index, word := range words {
		if index > 0 {
			spans = append(spans, ui.Span{Text: " "})
		}
		color := tokens.Text
		if calcConnector(word, index, words) {
			color = tokens.TextTertiary
		}
		spans = append(spans, ui.Span{Text: word, Color: color})
	}
	return spans
}

func calcConnector(word string, index int, words []string) bool {
	lowered := strings.ToLower(word)
	if calcConnectors[lowered] {
		return true
	}
	if lowered != "in" || index == 0 || index+1 >= len(words) {
		return false
	}
	return strings.ToLower(words[index+1]) != "in"
}

func (v *View) calculatorHistoryBody(c *ui.Context, tokens theme.Tokens) {
	v.calcCard(c, tokens)
	if len(v.CalcHistory) == 0 && v.CalcResult == nil {
		title := v.Text("没有计算历史", "No calculator history")
		subtitle := v.Text("在启动器中输入算式或单位换算即可自动记录", "Evaluate expressions or conversions in the launcher to build history")
		if v.Query != "" {
			title = v.Text("没有匹配的计算", "No matching calculations")
			subtitle = ""
		}
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:     icons.Glyph("calculator"),
			Title:    title,
			Subtitle: subtitle,
		})
		return
	}
	v.calcHistoryList.Selected = &v.Chosen
	v.calcHistoryList.Label = func(i int) string { return v.CalcHistory[i].Expression }
	list := components.ResultList(c, tokens, &v.calcHistoryList, len(v.CalcHistory), func(i int) {
		entry := v.CalcHistory[i]
		renderRow := func() {
			components.ResultRow(c, tokens, components.Row{
				GlyphIcon: icons.Glyph("calculator"),
				Title:     entry.Expression,
				Subtitle:  "= " + entry.Result,
				Badge:     entry.Result,
				Selected:  i == v.Chosen,
			})
		}
		if i == 0 {
			ui.Column(c).FillWidth().Children(func() {
				components.SectionHeader(c, tokens, v.Text("最近计算", "Recent Calculations"), true)
				renderRow()
			})
			return
		}
		renderRow()
	}).Grow(1).Padding(0, theme.SpaceMD).Label(v.Text("计算历史", "Calculator history"))
	if list.Submitted() {
		v.open()
	}
}

func (v *View) emojiBody(c *ui.Context, tokens theme.Tokens) {
	ui.Row(c).Padding(theme.SpaceXS, theme.SpaceMD*2).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
		ui.Text(c, v.Text("Emoji 与符号", "Emoji & Symbols")).FontSize(theme.SectionFont).FontWeight(500).
			TextColor(tokens.TextSecondary).Grow(1).Role(ui.RoleHeading)
		toneBtn := components.BarButton(c, tokens, components.BarButtonOptions{
			Chrome:  components.BarButtonRounded,
			Tooltip: v.Text("切换肤色 (Ctrl+T)", "Skin tone (Ctrl+T)"),
			Label:   v.Text("肤色", "Skin tone"),
		}, func() {
			ui.Icon(c, icons.Glyph("emoji")).Size(13, 13).TextColor(tokens.TextSecondary)
			ui.Text(c, v.EmojiTone.Label()).FontSize(theme.TrailingFont).FontWeight(500).TextColor(tokens.TextSecondary).SingleLine()
			ui.Icon(c, icons.Glyph("chevron-down")).Size(11, 11).TextColor(tokens.TextTertiary)
		})
		toneBtn.Menu(func(m *ui.Menu) {
			for _, tone := range emoji.AllTones {
				if m.Item(tone.Label()).Checked(v.EmojiTone == tone).Chosen() {
					v.setEmojiTone(tone)
				}
			}
		})
	})
	if len(v.EmojiItems) == 0 {
		title := v.Text("没有匹配的 Emoji", "No matching emoji")
		if v.Query == "" {
			title = v.Text("正在载入 Emoji…", "Loading emoji…")
		}
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:  icons.Glyph("emoji"),
			Title: title,
		})
		v.emojiReveal = false
		return
	}
	ui.Scroll(c).Grow(1).TrackScroll(&v.emojiScroll).Children(func() {
		ui.Column(c).FillWidth().Padding(theme.SpaceXS, theme.EmojiGridInset, theme.SpaceXL, theme.EmojiGridInset).Gap(theme.SpaceSM).Children(func() {
			for secIdx, section := range emoji.Sections(v.EmojiItems) {
				topPad := theme.EmojiSectionSpacing
				if secIdx == 0 {
					topPad = theme.SpaceXS
				}
				ui.Text(c, section.Group).FontSize(theme.SectionFont).FontWeight(500).
					TextColor(tokens.TextSecondary).Padding(topPad, 0, theme.SpaceXS, 0).Role(ui.RoleHeading)
				for start := section.Start; start < section.Start+section.Count; start += emoji.GridColumns {
					end := min(start+emoji.GridColumns, section.Start+section.Count)
					ui.Grid(c).FillWidth().Columns(emoji.GridColumns).Gap(theme.SpaceSM).Children(func() {
						for index := start; index < end; index++ {
							v.emojiCell(c, index, tokens)
						}
						// Empty cells retain the columns of a partial category row.
						for missing := end - start; missing < emoji.GridColumns; missing++ {
							ui.Spacer(c).Height(emoji.CellDip)
						}
					})
				}
			}
		})
	})
	// Bottom selected Emoji name & category preview strip.
	if v.EmojiChosen >= 0 && v.EmojiChosen < len(v.EmojiItems) {
		sel := v.EmojiItems[v.EmojiChosen]
		ui.Row(c).FillWidth().Padding(theme.SpaceSM, theme.SpaceMD*2).Gap(theme.SpaceMD).
			AlignItems(ui.Center).BorderWidth(1, 0, 0, 0).BorderColor(tokens.Line2).Children(func() {
			ui.Text(c, sel.Glyph).FontSize(18).SingleLine()
			ui.Text(c, sel.Name).FontSize(theme.TrailingFont).FontWeight(500).TextColor(tokens.Text).Grow(1).SingleLine()
			if sel.Group != "" {
				ui.Row(c).Padding(theme.SpaceXXS, theme.SpaceSM).Radius(theme.KeyCapRadius).
					Background(tokens.ControlSurface).Children(func() {
					ui.Text(c, sel.Group).FontSize(theme.KeyCapFont).TextColor(tokens.TextSecondary).SingleLine()
				})
			}
		})
	}
	v.emojiReveal = false
}

func (v *View) emojiCell(c *ui.Context, index int, tokens theme.Tokens) {
	item := v.EmojiItems[index]
	selected := index == v.EmojiChosen
	cell := ui.Text(c, item.Glyph).FontSize(30).Height(emoji.CellDip).TextAlign(ui.Center).
		Radius(theme.EmojiCellRadius).Label(item.Name).Role(ui.RoleButton).Cursor(ui.CursorPointer).
		OnClick(func() { v.choose(index) })
	fill, outerBorder := tokens.EmojiCell, ui.Transparent
	switch {
	case selected:
		fill, outerBorder = tokens.Selection, tokens.EmojiSelected
	case cell.Hovered():
		fill, outerBorder = tokens.RowHover, tokens.EmojiHover
	}
	cell.Background(cell.AnimateColor("em-bg", fill, theme.HoverAnim()))
	if outerBorder.A > 0 {
		cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, outerBorder, theme.EmojiCellRadius, 2)
			if selected {
				p.Stroke(ui.Rect{X: r.X + 3, Y: r.Y + 3, W: r.W - 6, H: r.H - 6}, tokens.EmojiInnerBorder, theme.EmojiCellRadius-2, 1)
			}
		})
	}
	if v.emojiReveal && selected {
		sections := emoji.Sections(v.EmojiItems)
		if len(sections) > 0 && index >= min(emoji.GridColumns, sections[0].Count) {
			cell.ScrollIntoView()
		}
	}
}

func (v *View) fileSearchBody(c *ui.Context, tokens theme.Tokens) {
	if len(v.FileSearchItems) == 0 {
		if v.FileSearchState == files.Searching {
			ui.Column(c).Grow(1).Fill().Center().Gap(theme.SpaceMD).Children(func() {
				ui.Spinner(c).Size(18, 18)
				ui.Text(c, v.Text("正在搜索文件…", "Searching files…")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary)
			})
			return
		}
		title := v.Text("搜索文件和文件夹", "Search files and folders")
		subtitle := v.Text("输入文件名关键字以快速定位本地文件", "Type a filename to locate files and folders on this PC")
		switch {
		case v.FileSearchState == files.Failed:
			title = v.Text("文件搜索不可用", "File search is unavailable")
			subtitle = v.FileSearchError
		case strings.TrimSpace(v.Query) != "":
			title = v.Text("没有找到文件", "No files found")
			subtitle = v.Text("尝试缩短关键字或在设置中检查搜索目录", "Try a shorter term or check search scopes in Settings")
		}
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:     icons.Glyph("file-search"),
			Title:    title,
			Subtitle: subtitle,
		})
		return
	}
	v.fileSearchList.Selected = &v.Chosen
	v.fileSearchList.Label = func(i int) string { return v.FileSearchItems[i].Name }
	list := components.ResultList(c, tokens, &v.fileSearchList, len(v.FileSearchItems), func(i int) {
		hit := v.FileSearchItems[i]
		glyph := icons.Glyph("file")
		kind := strings.ToUpper(strings.TrimPrefix(filepath.Ext(hit.Name), "."))
		if hit.IsDirectory {
			glyph = icons.Glyph("folder")
			kind = v.Text("文件夹", "Folder")
		}
		renderRow := func() {
			components.ResultRow(c, tokens, components.Row{
				GlyphIcon: glyph,
				Title:     hit.Name,
				Subtitle:  hit.Parent,
				Trailing:  kind,
				Selected:  i == v.Chosen,
			})
		}
		if i == 0 {
			ui.Column(c).FillWidth().Children(func() {
				ui.Row(c).FillWidth().Padding(theme.SpaceXS, theme.SpaceMD, theme.SectionHeaderBottom, theme.SpaceMD).
					Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
					ui.Text(c, v.Text("文件与文件夹", "Files & Folders")).FontSize(theme.SectionFont).FontWeight(500).
						TextColor(tokens.TextSecondary).Grow(1).Role(ui.RoleHeading)
					if v.FileSearchState == files.Searching {
						ui.Spinner(c).Size(12, 12)
					}
				})
				renderRow()
			})
			return
		}
		renderRow()
	}).Grow(1).Padding(0, theme.SpaceMD).Label(v.Text("文件搜索结果", "File search results"))
	if list.Submitted() {
		v.open()
	}
}

func calendarAccentColor(id, name string) ui.Color {
	palette := []ui.Color{
		ui.Hex("#3b82f6"),
		ui.Hex("#10b981"),
		ui.Hex("#8b5cf6"),
		ui.Hex("#f59e0b"),
		ui.Hex("#ec4899"),
		ui.Hex("#06b6d4"),
	}
	key := id
	if key == "" {
		key = name
	}
	var sum uint32
	for i := 0; i < len(key); i++ {
		sum = sum*31 + uint32(key[i])
	}
	return palette[int(sum)%len(palette)]
}

func formatMeetingRange(start, end int64, calName string) string {
	s := time.Unix(start, 0).Format("15:04")
	e := time.Unix(end, 0).Format("15:04")
	span := s + " – " + e
	if strings.TrimSpace(calName) != "" {
		return span + " · " + calName
	}
	return span
}

func (v *View) scheduleBody(c *ui.Context, tokens theme.Tokens) {
	if len(v.ScheduleItems) == 0 {
		if v.ScheduleLoading {
			ui.Column(c).Grow(1).Fill().Center().Gap(theme.SpaceMD).Children(func() {
				ui.Spinner(c).Size(18, 18)
				ui.Text(c, v.Text("正在读取日历…", "Loading calendar…")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary)
			})
			return
		}
		title := v.Text("没有即将开始的日程", "No upcoming events")
		subtitle := v.Text("近期日历事件与会议链接会在此展示", "Upcoming meetings and join links appear here")
		switch {
		case v.ScheduleError != "":
			title = v.Text("无法读取日程", "Calendar unavailable")
			subtitle = v.ScheduleError
		case strings.TrimSpace(v.Query) != "":
			title = v.Text("没有匹配的日程", "No matching events")
			subtitle = ""
		}
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:     icons.Glyph("calendar"),
			Title:    title,
			Subtitle: subtitle,
		})
		return
	}
	v.scheduleList.Selected = &v.Chosen
	v.scheduleList.Label = func(i int) string { return v.ScheduleItems[i].Title }
	list := components.ResultList(c, tokens, &v.scheduleList, len(v.ScheduleItems), func(i int) {
		event := v.ScheduleItems[i]
		title := event.Title
		if title == "" {
			title = v.Text("(无标题)", "(Untitled)")
		}
		barColor := calendarAccentColor(event.CalendarID, event.CalendarName)
		renderRow := func() {
			components.ResultRow(c, tokens, components.Row{
				GlyphIcon: icons.Glyph("calendar"),
				AccentBar: barColor,
				Title:     title,
				Subtitle:  formatMeetingRange(event.Start, event.End, event.CalendarName),
				Badge:     v.scheduleCountdown(event.Start),
				Selected:  i == v.Chosen,
			})
		}
		if i == 0 {
			ui.Column(c).FillWidth().Children(func() {
				components.SectionHeader(c, tokens, v.Text("即将开始的日程", "Upcoming Schedule"), true)
				renderRow()
			})
			return
		}
		renderRow()
	}).Grow(1).Padding(0, theme.SpaceMD).Label(v.Text("日程列表", "Schedule"))
	if list.Submitted() {
		v.open()
	}
}

func (v *View) scheduleCountdown(start int64) string {
	now := time.Now().Unix()
	delta := start - now
	if delta > 0 {
		return fmt.Sprintf(v.Text("%d 分钟后", "in %d min"), (delta+59)/60)
	}
	elapsed := -delta / 60
	if elapsed == 0 {
		return v.Text("现在", "now")
	}
	return fmt.Sprintf(v.Text("%d 分钟前", "%d min ago"), elapsed)
}

// SetScheduleEvents replaces the snapshot and filters it again. A selection
// is kept by event ID so a minute tick does not jump the highlight.
func (v *View) SetScheduleEvents(events []meeting.Event, errText string) {
	v.ScheduleEvents = events
	v.ScheduleError = errText
	v.ScheduleLoading = false
	v.filterSchedule(false)
}

func (v *View) filterSchedule(reset bool) {
	selected := ""
	if !reset && v.Chosen >= 0 && v.Chosen < len(v.ScheduleItems) {
		selected = v.ScheduleItems[v.Chosen].ID
	}
	query := strings.ToLower(strings.TrimSpace(v.Query))
	items := make([]meeting.Event, 0, len(v.ScheduleEvents))
	for _, event := range v.ScheduleEvents {
		if query != "" && !strings.Contains(strings.ToLower(event.Title), query) &&
			!strings.Contains(strings.ToLower(event.CalendarName), query) {
			continue
		}
		items = append(items, event)
	}
	v.ScheduleItems = items
	v.Chosen = -1
	if selected != "" {
		for index, event := range items {
			if event.ID == selected {
				v.Chosen = index
				break
			}
		}
	}
	if v.Chosen < 0 && len(items) > 0 {
		v.Chosen = 0
	}
	if v.Chosen >= 0 {
		v.scheduleList.ScrollIntoView(v.Chosen)
	}
}

func uninstallKindLabel(kind domainuninstall.Kind, zh bool) string {
	switch kind {
	case domainuninstall.KindInstall:
		if zh {
			return "安装目录"
		}
		return "Install"
	case domainuninstall.KindAppData:
		return "AppData"
	case domainuninstall.KindLocalAppData:
		return "LocalAppData"
	case domainuninstall.KindProgramData:
		return "ProgramData"
	default:
		return ""
	}
}

func (v *View) uninstallBody(c *ui.Context, tokens theme.Tokens) {
	if len(v.UninstallItems) == 0 {
		if v.UninstallLoading {
			ui.Column(c).Grow(1).Fill().Center().Gap(theme.SpaceMD).Children(func() {
				ui.Spinner(c).Size(18, 18)
				ui.Text(c, v.Text("正在扫描应用文件…", "Scanning application files…")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary)
			})
			return
		}
		title := v.Text("没有可卸载的项目", "Nothing to remove")
		subtitle := ""
		switch {
		case v.UninstallError != "":
			title = v.Text("扫描失败", "Scan failed")
			subtitle = v.UninstallError
		case strings.TrimSpace(v.Query) != "":
			title = v.Text("没有匹配的项目", "No matching items")
		}
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:     icons.Glyph("trash"),
			Title:    title,
			Subtitle: subtitle,
		})
		return
	}
	selectedCount := domainuninstall.SelectedCount(v.UninstallAll)
	ui.Row(c).Padding(theme.SpaceXS, theme.SpaceMD*2).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
		label := v.Text("卸载关联文件", "Uninstall")
		if v.UninstallTarget != "" {
			label += " · " + v.UninstallTarget
		}
		ui.Text(c, label).FontSize(theme.SectionFont).FontWeight(500).
			TextColor(tokens.TextSecondary).Grow(1).SingleLine().Role(ui.RoleHeading)
		if v.UninstallLoading {
			ui.Spinner(c).Size(12, 12)
		} else {
			ui.Row(c).Padding(theme.SpaceXXS, theme.SpaceMD).Radius(theme.BarButtonHeight / 2).
				Background(tokens.DestructiveSoft).Children(func() {
				ui.Text(c, fmt.Sprintf(v.Text("已选 %d / %d 项", "%d / %d selected"), selectedCount, len(v.UninstallAll))).
					FontSize(theme.KeyCapFont).FontWeight(600).TextColor(tokens.Destructive).SingleLine()
			})
		}
	})
	v.uninstallList.Selected = &v.Chosen
	v.uninstallList.Label = func(i int) string { return v.UninstallItems[i].Name }
	list := components.ResultList(c, tokens, &v.uninstallList, len(v.UninstallItems), func(i int) {
		item := v.UninstallItems[i]
		idx := i
		reason := item.Error
		if reason == "" {
			reason = item.LockReason
		}
		// Center the 16pt checkbox inside the shared 26pt icon slot so the
		// title column never jogs sideways relative to other palette modes.
		row := ui.Row(c).Height(theme.RowHeight).Padding(theme.SpaceSM, theme.SpaceMD).Gap(theme.SpaceLG).
			AlignItems(ui.Center).Radius(theme.RowRadius)
		target := ui.Transparent
		switch {
		case i == v.Chosen:
			target = tokens.Selection
		case row.Hovered():
			target = tokens.RowHover
		}
		row.Background(row.AnimateColor("uninst-row", target, theme.HoverAnim())).Children(func() {
			ui.Row(c).Size(theme.ResultRowIcon, theme.ResultRowIcon).Center().Children(func() {
				box := ui.Box(c).Size(theme.CheckboxSize, theme.CheckboxSize).Radius(theme.RecorderKeyCapRadius).Shrink(0)
				if item.Removable {
					box.Cursor(ui.CursorPointer)
				}
				if item.Selected {
					box.Background(tokens.Destructive).DrawOver(func(p *ui.Painter, r ui.Rect) {
						var check ui.Path
						check.MoveTo(r.X+r.W*0.20, r.Y+r.H*0.52).
							LineTo(r.X+r.W*0.42, r.Y+r.H*0.74).
							LineTo(r.X+r.W*0.80, r.Y+r.H*0.28)
						p.StrokePath(&check, 1.8, ui.RGB(255, 255, 255))
					})
				} else {
					border := tokens.Border
					if !item.Removable {
						border = tokens.Line2
					}
					box.Background(tokens.ControlSurface).Border(1, border)
				}
				if item.Removable {
					box.OnClick(func() { v.setUninstallSelected(idx, !item.Selected) })
				}
			})
			ui.Column(c).Grow(1).Gap(1).Children(func() {
				color := tokens.Text
				if !item.Removable {
					color = tokens.TextTertiary
				}
				ui.Text(c, item.Name).FontSize(theme.RowFont).TextColor(color).SingleLine()
				ui.Text(c, item.DisplayPath).FontSize(theme.TrailingFont).TextColor(tokens.TextTertiary).SingleLine()
			})
			if reason != "" {
				ui.Row(c).Padding(theme.SpaceXXS, theme.SpaceSM).Radius(theme.KeyCapRadius).
					Background(tokens.DestructiveSoft).Children(func() {
					ui.Text(c, reason).FontSize(theme.KeyCapFont).FontWeight(500).TextColor(tokens.Destructive).SingleLine()
				})
			} else if kind := uninstallKindLabel(item.Kind, v.Chinese); kind != "" {
				ui.Row(c).Padding(theme.SpaceXXS, theme.SpaceSM).Radius(theme.KeyCapRadius).
					Background(tokens.ControlSurface).Children(func() {
					ui.Text(c, kind).FontSize(theme.KeyCapFont).TextColor(tokens.TextSecondary).SingleLine()
				})
			}
		})
		if row.RowDoubleClicked() {
			v.setUninstallSelected(idx, !item.Selected)
		}
	}).Grow(1).Padding(0, theme.SpaceMD).Label(v.Text("卸载项目", "Uninstall items"))
	if list.Submitted() {
		if v.callbacks.ConfirmUninstall != nil {
			v.callbacks.ConfirmUninstall()
		}
	}
}

func (v *View) ToggleUninstall(index int) {
	if index < 0 || index >= len(v.UninstallItems) {
		return
	}
	v.setUninstallSelected(index, !v.UninstallItems[index].Selected)
}

func (v *View) setUninstallSelected(index int, selected bool) {
	if index < 0 || index >= len(v.UninstallItems) || !v.UninstallItems[index].Removable {
		return
	}
	id := v.UninstallItems[index].ID
	v.UninstallItems[index].Selected = selected
	for i := range v.UninstallAll {
		if v.UninstallAll[i].ID == id {
			v.UninstallAll[i].Selected = selected
		}
	}
}

// UninstallSelection returns the checked rows from the unfiltered snapshot.
func (v *View) UninstallSelection() []domainuninstall.Candidate {
	return domainuninstall.Selected(v.UninstallAll)
}

func (v *View) filterUninstall(reset bool) {
	selected := ""
	if !reset && v.Chosen >= 0 && v.Chosen < len(v.UninstallItems) {
		selected = v.UninstallItems[v.Chosen].ID
	}
	items := domainuninstall.Filter(v.UninstallAll, v.Query)
	v.UninstallItems = items
	v.Chosen = -1
	if selected != "" {
		for index, item := range items {
			if item.ID == selected {
				v.Chosen = index
				break
			}
		}
	}
	if v.Chosen < 0 && len(items) > 0 {
		v.Chosen = 0
	}
	if v.Chosen >= 0 {
		v.uninstallList.ScrollIntoView(v.Chosen)
	}
}

func (v *View) SetModeUninstall(target string) {
	v.SetExpanded(true)
	if v.Mode == ModeUninstall {
		v.Input.Focus()
		return
	}
	if v.Mode == ModeLauncher {
		v.launcherQuery = v.Query
	}
	v.Mode = ModeUninstall
	v.Query = ""
	v.inputText.Set("")
	v.Chosen = -1
	v.CalcResult = nil
	v.CalcHistory = nil
	v.EmojiItems = nil
	v.FileSearchItems = nil
	v.ScheduleItems = nil
	v.UninstallTarget = target
	v.UninstallAll = nil
	v.UninstallItems = nil
	v.UninstallError = ""
	v.UninstallLoading = true
	v.Status = ""
	v.Filter()
	v.Input.Focus()
}

func (v *View) SetUninstallResults(items []domainuninstall.Candidate, errText string) {
	v.UninstallAll = items
	v.UninstallError = errText
	v.UninstallLoading = false
	v.filterUninstall(true)
}

func (v *View) setEmojiTone(tone emoji.SkinTone) {
	if v.callbacks.SetEmojiTone == nil || v.EmojiTone == tone {
		return
	}
	v.callbacks.SetEmojiTone(tone)
	v.EmojiTone = tone
	v.Filter()
}

func (v *View) cycleEmojiTone() {
	if v.callbacks.CycleEmojiTone == nil {
		return
	}
	v.EmojiTone = v.callbacks.CycleEmojiTone()
	v.Filter()
}

func (v *View) row(c *ui.Context, i int, tokens theme.Tokens) {
	application := v.Results[i]
	vectorIcon := icons.ForEntry(application)
	var bitmap *ui.Bitmap
	if vectorIcon == nil {
		bitmap = v.callbacks.Icon(application)
	}
	favDigit := v.favoriteDigit(application.ID)
	trailing := v.entryKindLabel(application.Kind)
	trailingKeys := ""
	if favDigit != 0 {
		trailingKeys = "Ctrl+" + string([]byte{favDigit})
	}
	components.ResultRow(c, tokens, components.Row{
		Icon:         bitmap,
		VectorIcon:   vectorIcon,
		IconLoading:  vectorIcon == nil && bitmap == nil && application.IconSymbol == "" && application.Kind == domain.KindApplication,
		Fallback:     v.entryFallback(application),
		Title:        application.Name,
		Symbol:       extensionSymbolGlyph(application.IconSymbol),
		Tint:         extensionTintColor(application.IconTint),
		Trailing:     trailing,
		TrailingKeys: trailingKeys,
		Selected:     i == v.Chosen,
	})
}

// entryFallback is the avatar text for a row without an icon. Feature rows
// name their feature instead of repeating the entry name.
func (v *View) entryFallback(application domain.Application) string {
	switch application.Kind {
	case domain.KindCommand:
		return v.Text("命令", "CMD")
	case domain.KindQuicklink:
		return v.Text("链接", "LINK")
	case domain.KindSnippet:
		return v.Text("片段", "SNIP")
	case domain.KindSystemAction:
		return v.Text("系统", "SYS")
	case domain.KindWindowCommand:
		return v.Text("窗口", "WIN")
	case domain.KindExtension:
		return v.Text("扩展", "EXT")
	}
	return application.Name
}

func (v *View) favoriteDigit(id string) byte {
	if v.callbacks.FavoriteSlot == nil {
		return 0
	}
	for digit := byte('1'); digit <= '9'; digit++ {
		if v.callbacks.FavoriteSlot(digit) == id {
			return digit
		}
	}
	if v.callbacks.FavoriteSlot('0') == id {
		return '0'
	}
	return 0
}

func (v *View) textKey(key ui.TextKey) bool {
	// MyGo gives composition keys to the IME before OnTextKey. Read Text here
	// because a rapid Enter may arrive before the next view has bound Query.
	if v.Mode == ModeArguments {
		if key.Mods == 0 {
			switch key.Key {
			case ui.KeyEnter, ui.KeyTab:
				v.argumentCommit()
				return true
			case ui.KeyEscape:
				v.cancelArguments()
				return true
			case ui.KeyBackspace:
				if v.Query == "" {
					v.argumentStepBack()
					return true
				}
			case ui.KeyDown:
				v.argumentMoveChoice(1)
				return true
			case ui.KeyUp:
				v.argumentMoveChoice(-1)
				return true
			}
		}
		return false
	}
	if key.Key == ui.KeyTab && (key.Mods == 0 || key.Mods == ui.Shift) {
		v.syncQuery(key.Text())
		v.tab(key.Mods == ui.Shift)
		return true
	}
	if v.Mode == ModeEmoji && key.Mods == 0 {
		switch key.Key {
		case ui.KeyLeft:
			v.moveHorizontal(-1)
			return true
		case ui.KeyRight:
			v.moveHorizontal(1)
			return true
		}
	}
	if v.Mode == ModeClipboard {
		if key.Mods == ui.Ctrl && key.Key == ui.KeyC {
			v.copySelectedClipboard()
			return true
		}
		if key.Mods == ui.Ctrl|ui.Shift && key.Key == ui.KeyEnter {
			v.pasteSelectedClipboard()
			return true
		}
		if key.Mods == 0 && key.Key == ui.KeyDelete {
			v.deleteSelectedClipboard()
			return true
		}
	}
	if key.Mods == ui.Ctrl|ui.Shift && key.Key == ui.KeyC && v.Mode == ModeFileSearch {
		if v.Chosen >= 0 && v.Chosen < len(v.FileSearchItems) && v.callbacks.CopyFilePath != nil {
			v.callbacks.CopyFilePath(v.FileSearchItems[v.Chosen])
		}
		return true
	}
	if key.Mods == ui.Ctrl|ui.Shift && key.Key == ui.KeyC && v.Mode == ModeSchedule {
		if v.Chosen >= 0 && v.Chosen < len(v.ScheduleItems) && v.callbacks.CopyMeetingLink != nil {
			v.callbacks.CopyMeetingLink(v.ScheduleItems[v.Chosen])
		}
		return true
	}
	if key.Mods == ui.Ctrl|ui.Shift && key.Key == ui.KeyC && v.Mode == ModeUninstall {
		if v.Chosen >= 0 && v.Chosen < len(v.UninstallItems) && v.callbacks.CopyUninstallPath != nil {
			v.callbacks.CopyUninstallPath(v.UninstallItems[v.Chosen].Path)
		}
		return true
	}
	if key.Mods == ui.Ctrl|ui.Shift && (key.Key == ui.KeyEnter || key.Key == ui.KeyC) {
		v.syncQuery(key.Text())
		v.callbacks.CopyText(v.CopyText(), key.Key == ui.KeyEnter)
		return true
	}
	if key.Mods == ui.Ctrl {
		if v.Mode == ModeUninstall && key.Key == ui.KeyEnter {
			v.ToggleUninstall(v.Chosen)
			return true
		}
		if v.Mode == ModeClipboard {
			switch key.Key {
			case ui.KeyP:
				v.CycleClipboardFilter()
				return true
			case ui.KeyPeriod:
				v.pinSelectedClipboard()
				return true
			}
			if digit, ok := digitKey(key.Key); ok {
				v.pastePinned(digit)
				return true
			}
		}
		if digit, ok := digitKey(key.Key); ok {
			if v.Mode == ModeLauncher && v.callbacks.Favorite != nil {
				v.callbacks.Favorite(digit)
			}
			return true
		}
		switch key.Key {
		case ui.KeyD:
			if v.Mode == ModeLauncher && v.callbacks.ToggleFavorite != nil {
				v.callbacks.ToggleFavorite()
			}
			return true
		case ui.KeyE:
			if v.callbacks.ToggleExpanded != nil {
				v.callbacks.ToggleExpanded()
			}
			return true
		case ui.KeyT:
			if v.Mode == ModeEmoji {
				v.cycleEmojiTone()
				return true
			}
		}
	}
	if key.Mods != 0 {
		return false
	}
	switch key.Key {
	case ui.KeyEnter:
		v.syncQuery(key.Text())
		v.open()
	case ui.KeyEscape:
		v.escape()
	case ui.KeyDown:
		v.moveVertical(1)
	case ui.KeyUp:
		v.moveVertical(-1)
	default:
		return false
	}
	return true
}

func (v *View) tab(backward bool) {
	if v.Mode == ModeExtension {
		return
	}
	if v.Mode == ModeLauncher {
		if !backward && strings.TrimSpace(v.Query) != "" && v.DictionaryAvailable {
			v.ToggleDictionary()
			return
		}
		if !backward && strings.TrimSpace(v.Query) == "" && v.AIAvailable {
			if v.callbacks.AILeave != nil {
				v.callbacks.AILeave(v.Query)
			}
			v.SetModeAI("")
		}
		// Clipboard history has its own configurable shortcut and stays out of
		// the ring, so Tab on an empty launcher leaves the list as it is.
		return
	}
	if v.Mode == ModeAI || v.Mode == ModeAIHistory {
		v.SetModeLauncher()
		return
	}
	query := v.Query
	v.SetModeLauncher()
	v.SetQuery(query)
}

func digitKey(key ui.Key) (byte, bool) {
	switch key {
	case ui.Key1:
		return '1', true
	case ui.Key2:
		return '2', true
	case ui.Key3:
		return '3', true
	case ui.Key4:
		return '4', true
	case ui.Key5:
		return '5', true
	case ui.Key6:
		return '6', true
	case ui.Key7:
		return '7', true
	case ui.Key8:
		return '8', true
	case ui.Key9:
		return '9', true
	case ui.Key0:
		return '0', true
	}
	return 0, false
}

func (v *View) escape() {
	if v.Mode == ModeExtension && v.extensionEscape() {
		return
	}
	if v.Mode == ModeArguments {
		v.cancelArguments()
		return
	}
	if v.Query == "" {
		switch v.Mode {
		case ModeAIHistory:
			v.back()
			return
		case ModeAI:
			v.back()
			return
		case ModeClipboard, ModeDictionary, ModeCalculatorHistory, ModeEmoji, ModeFileSearch, ModeSchedule, ModeUninstall:
			v.SetModeLauncher()
			return
		}
		v.callbacks.Hide()
		return
	}
	v.SetQuery("")
	v.Input.Focus()
}

// SetQuery updates the actual input as well as its derived search state.
// The persistent buffer also lets native menu actions read committed input
// between frames without keeping an Element or a Context alive.
func (v *View) SetQuery(text string) {
	if v.inputText.String() != text {
		v.inputText.Set(text)
	}
	v.Query = text
	if strings.TrimSpace(text) != "" {
		v.SetExpanded(true)
	}
	if v.Mode == ModeExtension {
		v.extensionSearchChanged(text)
		return
	}
	v.Filter()
}

func (v *View) syncQuery(text string) {
	if v.Query != text {
		v.Query = text
		if strings.TrimSpace(text) != "" {
			v.SetExpanded(true)
		}
		if v.Mode == ModeExtension {
			v.extensionSearchChanged(text)
			return
		}
		v.Filter()
	}
}

func (v *View) open() {
	if v.Mode == ModeExtension {
		v.extensionOpen()
		return
	}
	if v.Mode == ModeArguments {
		v.argumentCommit()
		return
	}
	if !v.Expanded {
		v.SetExpanded(true)
		return
	}
	switch v.Mode {
	case ModeDictionary:
		return
	case ModeClipboard:
		v.pasteSelectedClipboard()
		return
	case ModeCalculatorHistory:
		if v.Chosen < 0 && v.CalcResult != nil {
			v.copyCalculator()
			return
		}
		if v.Chosen >= 0 && v.Chosen < len(v.CalcHistory) && v.callbacks.CopyCalculatorHistory != nil {
			v.callbacks.CopyCalculatorHistory(v.CalcHistory[v.Chosen])
		}
		return
	case ModeEmoji:
		if v.EmojiChosen >= 0 && v.EmojiChosen < len(v.EmojiItems) && v.callbacks.EmojiPaste != nil {
			v.callbacks.EmojiPaste(v.EmojiItems[v.EmojiChosen].Glyph)
		}
		return
	case ModeFileSearch:
		if v.Chosen >= 0 && v.Chosen < len(v.FileSearchItems) && v.callbacks.OpenFile != nil {
			v.callbacks.OpenFile(v.FileSearchItems[v.Chosen])
		}
		return
	case ModeSchedule:
		if v.Chosen >= 0 && v.Chosen < len(v.ScheduleItems) && v.callbacks.JoinMeeting != nil {
			v.callbacks.JoinMeeting(v.ScheduleItems[v.Chosen])
		}
		return
	case ModeUninstall:
		if v.callbacks.ConfirmUninstall != nil {
			v.callbacks.ConfirmUninstall()
		}
		return
	case ModeAI:
		if v.AIStreaming {
			if v.callbacks.AICancel != nil {
				v.callbacks.AICancel()
			}
			return
		}
		if strings.TrimSpace(v.Query) != "" && v.callbacks.AISend != nil {
			v.callbacks.AISend(v.Query)
		}
		return
	case ModeAIHistory:
		if v.AIHistoryChosen >= 0 && v.AIHistoryChosen < len(v.AIHistoryItems) &&
			v.callbacks.AIOpen != nil {
			v.callbacks.AIOpen(v.AIHistoryItems[v.AIHistoryChosen].ID)
		}
		return
	}
	if v.Chosen < 0 && v.CalcResult != nil {
		v.copyCalculator()
		return
	}
	if v.Chosen >= 0 && v.Chosen < len(v.Results) {
		v.callbacks.Open(v.Results[v.Chosen])
	}
}

func (v *View) copyCalculator() {
	if v.CalcResult != nil && v.callbacks.CopyCalculator != nil {
		v.callbacks.CopyCalculator(*v.CalcResult)
	}
}

func (v *View) currentChosen() int {
	switch v.Mode {
	case ModeClipboard:
		return v.ClipboardChosen
	case ModeEmoji:
		return v.EmojiChosen
	case ModeAIHistory:
		return v.AIHistoryChosen
	}
	return v.Chosen
}

func (v *View) moveVertical(step int) {
	if v.Mode == ModeExtension {
		v.extensionMove(step)
		return
	}
	if v.Mode == ModeArguments {
		v.argumentMoveChoice(step)
		return
	}
	if !v.Expanded {
		v.SetExpanded(true)
		return
	}
	if v.Mode == ModeEmoji {
		v.choose(emoji.VerticalSelection(v.EmojiItems, v.EmojiChosen, step))
		return
	}
	if v.Mode == ModeAI {
		v.aiScroll.Y = max(0, v.aiScroll.Y+float32(step)*theme.RowHeight*2)
		return
	}
	v.choose(v.currentChosen() + step)
}

func (v *View) moveHorizontal(step int) {
	if v.Mode == ModeEmoji {
		v.choose(v.EmojiChosen + step)
		return
	}
	if v.Mode == ModeExtension {
		v.extensionMoveHorizontal(step)
	}
}

func (v *View) choose(i int) {
	switch v.Mode {
	case ModeDictionary:
		return
	case ModeAI:
		return
	case ModeClipboard:
		v.chooseClipboard(i, false)
		return
	case ModeCalculatorHistory:
		minimum := 0
		if v.CalcResult != nil {
			minimum = -1
		}
		maximum := len(v.CalcHistory) - 1
		if maximum < minimum {
			v.Chosen = -1
			return
		}
		v.Chosen = max(minimum, min(i, maximum))
		if v.Chosen >= 0 {
			v.calcHistoryList.ScrollIntoView(v.Chosen)
		}
		return
	case ModeEmoji:
		if len(v.EmojiItems) == 0 {
			v.EmojiChosen = -1
			return
		}
		chosen := max(0, min(i, len(v.EmojiItems)-1))
		if chosen != v.EmojiChosen {
			v.emojiReveal = true
		}
		sections := emoji.Sections(v.EmojiItems)
		if len(sections) > 0 && chosen < min(emoji.GridColumns, sections[0].Count) {
			v.emojiScroll.X, v.emojiScroll.Y = 0, 0
		}
		v.EmojiChosen = chosen
		return
	case ModeFileSearch:
		if len(v.FileSearchItems) == 0 {
			v.Chosen = -1
			return
		}
		v.Chosen = max(0, min(i, len(v.FileSearchItems)-1))
		v.fileSearchList.ScrollIntoView(v.Chosen)
		return
	case ModeSchedule:
		if len(v.ScheduleItems) == 0 {
			v.Chosen = -1
			return
		}
		v.Chosen = max(0, min(i, len(v.ScheduleItems)-1))
		v.scheduleList.ScrollIntoView(v.Chosen)
		return
	case ModeUninstall:
		if len(v.UninstallItems) == 0 {
			v.Chosen = -1
			return
		}
		v.Chosen = max(0, min(i, len(v.UninstallItems)-1))
		v.uninstallList.ScrollIntoView(v.Chosen)
		return
	case ModeAIHistory:
		if len(v.AIHistoryItems) == 0 {
			v.AIHistoryChosen = -1
			return
		}
		v.AIHistoryChosen = max(0, min(i, len(v.AIHistoryItems)-1))
		v.aiHistoryList.ScrollIntoView(v.AIHistoryChosen)
		return
	}
	minimum := 0
	if v.CalcResult != nil {
		minimum = -1
	}
	if len(v.Results) == 0 {
		v.Chosen = minimum
		return
	}
	v.Chosen = max(minimum, min(i, len(v.Results)-1))
	if v.Chosen >= 0 {
		v.list.ScrollIntoView(v.Chosen)
	}
}

func (v *View) Filter() {
	if v.Mode == ModeArguments {
		return
	}
	switch v.Mode {
	case ModeDictionary:
		v.CalcResult = nil
		v.CalcHistory = nil
		v.Definition = nil
		v.Suggestions = nil
		v.DictionaryError = ""
		v.dictionaryScroll.X, v.dictionaryScroll.Y = 0, 0
		if v.OnLookup != nil {
			v.OnLookup(v.Query)
		}
		return
	case ModeClipboard:
		v.CalcResult = nil
		v.CalcHistory = nil
		v.filterClipboard(true)
		return
	case ModeCalculatorHistory:
		if v.callbacks.Calculate != nil {
			v.CalcResult = v.callbacks.Calculate(v.Query)
		}
		if v.callbacks.CalculatorHistory != nil {
			v.CalcHistory = v.callbacks.CalculatorHistory(v.Query)
		}
		if v.CalcResult != nil {
			v.choose(-1)
		} else {
			v.choose(0)
		}
		return
	case ModeEmoji:
		v.CalcResult = nil
		v.CalcHistory = nil
		if v.callbacks.EmojiSearch != nil {
			v.EmojiItems = v.callbacks.EmojiSearch(v.Query, v.EmojiTone)
		} else {
			v.EmojiItems = nil
		}
		v.emojiScroll.X, v.emojiScroll.Y = 0, 0
		v.emojiReveal = true
		v.choose(0)
		return
	case ModeFileSearch:
		v.CalcResult = nil
		v.CalcHistory = nil
		v.EmojiItems = nil
		v.FileSearchError = ""
		if strings.TrimSpace(v.Query) == "" {
			v.FileSearchState = files.Idle
			v.FileSearchItems = nil
			v.Chosen = -1
		}
		if v.callbacks.FileSearch != nil {
			v.callbacks.FileSearch(v.Query)
		}
		return
	case ModeSchedule:
		v.CalcResult = nil
		v.CalcHistory = nil
		v.EmojiItems = nil
		v.FileSearchItems = nil
		v.filterSchedule(true)
		return
	case ModeUninstall:
		v.CalcResult = nil
		v.CalcHistory = nil
		v.EmojiItems = nil
		v.FileSearchItems = nil
		v.ScheduleItems = nil
		v.filterUninstall(true)
		return
	case ModeAI:
		return
	case ModeAIHistory:
		v.filterAIHistory()
		return
	}
	if v.OnLookup != nil {
		v.OnLookup("") // cancel a lookup after returning to Applications
	}
	if v.callbacks.Calculate != nil {
		v.CalcResult = v.callbacks.Calculate(v.Query)
	}
	started := time.Now()
	if v.callbacks.Search != nil {
		v.Results = v.callbacks.Search(v.Query, v.ShowHidden)
	} else {
		v.Results = domain.Filter(v.Apps, v.Query)
	}
	if v.CalcResult != nil {
		v.choose(-1)
	} else {
		v.choose(0)
	}
	if v.callbacks.Filtered != nil {
		v.callbacks.Filtered(time.Since(started), len(v.Results))
	}
}

func (v *View) CountStatus() string {
	return fmt.Sprintf(v.Text("%d 个应用程序", "%d applications"), len(v.Apps))
}

func (v *View) SetModeLauncher() {
	if v.Mode == ModeAI && v.callbacks.AILeave != nil {
		v.callbacks.AILeave(v.Query)
	}
	v.Mode = ModeLauncher
	v.Argument = nil
	v.Query = v.launcherQuery
	v.inputText.Set(v.launcherQuery)
	v.launcherQuery = ""
	v.Chosen, v.ClipboardChosen, v.EmojiChosen = -1, -1, -1
	v.ClipboardZoomOpen = false
	v.CalcHistory = nil
	v.EmojiItems = nil
	v.Filter()
	v.Input.Focus()
}

// ResetLauncher applies the summon preference without persisting temporary
// expansion caused by a query or by entering a feature.
func (v *View) ResetLauncher(expanded bool) {
	v.launcherQuery = ""
	v.Argument = nil
	v.SetModeLauncher()
	v.Status = ""
	v.AliasOpen = false
	v.SetExpanded(expanded)
}

func (v *View) SetExpanded(expanded bool) {
	if v.Expanded == expanded {
		return
	}
	v.Expanded = expanded
	if v.callbacks.ExpandedChanged != nil {
		v.callbacks.ExpandedChanged()
	}
}

func (v *View) SetModeEmoji() {
	v.SetExpanded(true)
	if v.Mode == ModeEmoji {
		v.Input.Focus()
		return
	}
	if v.Mode == ModeLauncher {
		v.launcherQuery = v.Query
	}
	v.Mode = ModeEmoji
	v.Query = ""
	v.inputText.Set("")
	v.EmojiChosen = -1
	v.Filter()
	v.Input.Focus()
}

func (v *View) SetModeCalculatorHistory() {
	v.SetExpanded(true)
	if v.Mode == ModeCalculatorHistory {
		v.Input.Focus()
		return
	}
	if v.Mode == ModeLauncher {
		v.launcherQuery = v.Query
	}
	v.Mode = ModeCalculatorHistory
	v.Query = ""
	v.inputText.Set("")
	v.Chosen = -1
	v.EmojiItems = nil
	v.Filter()
	v.Input.Focus()
}

func (v *View) SetModeFileSearch() {
	v.SetExpanded(true)
	if v.Mode == ModeFileSearch {
		v.Input.Focus()
		return
	}
	if v.Mode == ModeLauncher {
		v.launcherQuery = v.Query
	}
	v.Mode = ModeFileSearch
	v.Query = ""
	v.inputText.Set("")
	v.Chosen = -1
	v.CalcResult = nil
	v.CalcHistory = nil
	v.EmojiItems = nil
	v.Filter()
	v.Input.Focus()
}

func (v *View) SetFileSearchResults(state files.State, hits []filesearch.Hit, errText string) {
	if state == files.Searching {
		v.FileSearchState = state
		return
	}
	v.FileSearchState = state
	v.FileSearchItems = hits
	v.FileSearchError = errText
	v.fileSearchList.ScrollIntoView(0)
	v.choose(0)
}

func (v *View) SetModeSchedule() {
	v.SetExpanded(true)
	if v.Mode == ModeSchedule {
		v.Input.Focus()
		return
	}
	if v.Mode == ModeLauncher {
		v.launcherQuery = v.Query
	}
	v.Mode = ModeSchedule
	v.Query = ""
	v.inputText.Set("")
	v.Chosen = -1
	v.CalcResult = nil
	v.CalcHistory = nil
	v.EmojiItems = nil
	v.FileSearchItems = nil
	v.Status = ""
	v.Filter()
	v.Input.Focus()
}

func (v *View) SetModeAI(draft string) {
	v.SetExpanded(true)
	if v.Mode == ModeAI {
		v.Input.Focus()
		return
	}
	if v.Mode == ModeLauncher {
		v.launcherQuery = v.Query
	}
	v.Mode = ModeAI
	v.Query = draft
	v.inputText.Set(draft)
	v.Chosen, v.ClipboardChosen, v.EmojiChosen, v.AIHistoryChosen = -1, -1, -1, -1
	v.CalcResult = nil
	v.CalcHistory = nil
	v.EmojiItems = nil
	v.FileSearchItems = nil
	v.ScheduleItems = nil
	v.UninstallItems = nil
	v.Input.Focus()
}

func (v *View) SetModeAIHistory() {
	v.SetExpanded(true)
	if v.Mode == ModeAIHistory {
		v.Input.Focus()
		return
	}
	if v.Mode == ModeLauncher {
		v.launcherQuery = v.Query
	}
	if v.Mode == ModeAI {
		v.aiDraft = v.Query
	}
	v.Mode = ModeAIHistory
	v.Query = ""
	v.inputText.Set("")
	v.AIHistoryChosen = -1
	v.CalcResult = nil
	v.CalcHistory = nil
	v.EmojiItems = nil
	v.FileSearchItems = nil
	v.ScheduleItems = nil
	v.UninstallItems = nil
	v.Filter()
	v.Input.Focus()
}

// SetAIChat replaces the transcript snapshot. Messages are shared with the
// controller; the last assistant text grows in place while streaming.
func (v *View) SetAIChat(messages []domainai.ChatMessage, notice string, thinking, streaming bool) {
	v.AIMessages = messages
	v.AINotice = notice
	v.AIThinking = thinking
	v.AIStreaming = streaming
}

func (v *View) SetAIStreaming(streaming bool) {
	v.AIStreaming = streaming
}

// ClearAIComposer empties the input after a message was sent. The transcript
// keeps the turn; only the composer is cleared.
func (v *View) ClearAIComposer() {
	v.Query = ""
	v.inputText.Set("")
	v.Input.Focus()
}

func (v *View) SetAIHistory(items []domainai.Conversation) {
	v.AIHistoryItems = items
	selected := ""
	if v.AIHistoryChosen >= 0 && v.AIHistoryChosen < len(items) {
		selected = items[v.AIHistoryChosen].ID
	}
	v.AIHistoryChosen = -1
	if selected != "" {
		for index, item := range items {
			if item.ID == selected {
				v.AIHistoryChosen = index
				break
			}
		}
	}
	if v.AIHistoryChosen < 0 && len(items) > 0 {
		v.AIHistoryChosen = 0
	}
	if v.AIHistoryChosen >= 0 {
		v.aiHistoryList.ScrollIntoView(v.AIHistoryChosen)
	}
}

func (v *View) filterAIHistory() {
	selected := ""
	if v.AIHistoryChosen >= 0 && v.AIHistoryChosen < len(v.AIHistoryItems) {
		selected = v.AIHistoryItems[v.AIHistoryChosen].ID
	}
	if v.callbacks.AIHistory != nil {
		v.AIHistoryItems = v.callbacks.AIHistory(v.Query)
	} else {
		query := strings.ToLower(strings.TrimSpace(v.Query))
		items := make([]domainai.Conversation, 0, len(v.AIHistoryItems))
		for _, item := range v.AIHistoryItems {
			if query != "" && !strings.Contains(strings.ToLower(item.Title), query) &&
				!strings.Contains(strings.ToLower(item.Preview), query) {
				continue
			}
			items = append(items, item)
		}
		v.AIHistoryItems = items
	}
	v.AIHistoryChosen = -1
	if selected != "" {
		for index, item := range v.AIHistoryItems {
			if item.ID == selected {
				v.AIHistoryChosen = index
				break
			}
		}
	}
	if v.AIHistoryChosen < 0 && len(v.AIHistoryItems) > 0 {
		v.AIHistoryChosen = 0
	}
	if v.AIHistoryChosen >= 0 {
		v.aiHistoryList.ScrollIntoView(v.AIHistoryChosen)
	}
}

func formatRelativeTime(unixSec int64, zh bool) string {
	if unixSec <= 0 {
		return ""
	}
	t := time.Unix(unixSec, 0)
	now := time.Now()
	diff := now.Sub(t)
	switch {
	case diff < time.Minute:
		if zh {
			return "刚刚"
		}
		return "Just now"
	case diff < time.Hour:
		m := int(diff.Minutes())
		if zh {
			return fmt.Sprintf("%d 分钟前", m)
		}
		return fmt.Sprintf("%dm ago", m)
	case t.Year() == now.Year() && t.YearDay() == now.YearDay():
		return t.Format("15:04")
	default:
		return t.Format("01-02")
	}
}

func (v *View) aiHistoryBody(c *ui.Context, tokens theme.Tokens) {
	if len(v.AIHistoryItems) == 0 {
		title := v.Text("还没有对话", "No chats yet")
		subtitle := v.Text("在 Quick AI 中发送消息后，对话记录会自动保存在这里", "Start a conversation in Quick AI to see chat history here")
		if strings.TrimSpace(v.Query) != "" {
			title = v.Text("没有匹配的对话", "No matching chats")
			subtitle = ""
		}
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:     icons.Glyph("sparkles"),
			Title:    title,
			Subtitle: subtitle,
		})
		return
	}
	v.aiHistoryList.Selected = &v.AIHistoryChosen
	v.aiHistoryList.Label = func(i int) string { return v.AIHistoryItems[i].Title }
	list := components.ResultList(c, tokens, &v.aiHistoryList, len(v.AIHistoryItems), func(i int) {
		item := v.AIHistoryItems[i]
		badge := fmt.Sprintf(v.Text("%d 条", "%d msgs"), item.MessageCount)
		renderRow := func() {
			components.ResultRow(c, tokens, components.Row{
				GlyphIcon:  icons.Glyph("sparkles"),
				Tint:       tokens.Brand.Alpha(0.16),
				GlyphColor: tokens.Brand,
				Title:      item.Title,
				Subtitle:   item.Preview,
				Badge:      badge,
				Trailing:   formatRelativeTime(item.UpdatedAt, v.Chinese),
				Selected:   i == v.AIHistoryChosen,
			})
		}
		if i == 0 {
			ui.Column(c).FillWidth().Children(func() {
				components.SectionHeader(c, tokens, v.Text("对话历史", "Chat History"), true)
				renderRow()
			})
			return
		}
		renderRow()
	}).Grow(1).Padding(0, theme.SpaceMD).Label(v.Text("对话历史", "Chat history"))
	if list.Submitted() {
		v.open()
	}
}

// FollowAITail pins the transcript to its newest turn. The scroll container
// clamps the sentinel to the real end on the next layout.
func (v *View) FollowAITail() {
	v.aiScroll.Y = math.MaxFloat32
}

func (v *View) SetModeClipboard() {
	v.SetExpanded(true)
	if v.Mode == ModeClipboard {
		v.Input.Focus()
		return
	}
	if v.Mode == ModeAI && v.callbacks.AILeave != nil {
		v.callbacks.AILeave(v.Query)
	}
	if v.Mode == ModeLauncher {
		v.launcherQuery = v.Query
	}
	v.Mode = ModeClipboard
	v.Query = ""
	v.inputText.Set("")
	v.ClipboardChosen = -1
	v.ClipboardZoomOpen = false
	v.CalcResult = nil
	v.CalcHistory = nil
	v.EmojiItems = nil
	v.Filter()
	v.Input.Focus()
}

func (v *View) Clipboard() bool { return v.Mode == ModeClipboard }

func (v *View) InDictionary() bool { return v.Mode == ModeDictionary }

// ChooseClipboard moves the clipboard selection after a store mutation.
func (v *View) ChooseClipboard(index int) {
	if index < 0 || index >= len(v.ClipboardItems) {
		return
	}
	v.chooseClipboard(index, false)
}

// RefreshClipboard retains the selected business ID when capture or a store
// mutation changes row order. Only a new query/filter intentionally starts at
// the first row; deletion chooses the nearest surviving row.
func (v *View) RefreshClipboard() {
	if v.Mode == ModeClipboard {
		v.filterClipboard(false)
	}
}

func (v *View) selectedClipboardID() string {
	if v.ClipboardChosen >= 0 && v.ClipboardChosen < len(v.ClipboardItems) {
		return v.ClipboardItems[v.ClipboardChosen].ID
	}
	return ""
}

func (v *View) chooseClipboard(index int, reveal bool) {
	previous := v.selectedClipboardID()
	if len(v.ClipboardItems) == 0 {
		v.ClipboardChosen = -1
		return
	}
	v.ClipboardChosen = max(0, min(index, len(v.ClipboardItems)-1))
	if reveal || v.selectedClipboardID() != previous {
		v.clipboardList.ScrollIntoView(v.ClipboardChosen)
	}
}

func (v *View) filterClipboard(reset bool) {
	previous, index := v.selectedClipboardID(), v.ClipboardChosen
	if v.callbacks.ClipboardSearch != nil {
		v.ClipboardItems = v.callbacks.ClipboardSearch(v.Query, v.ClipboardFilter)
	} else {
		v.ClipboardItems = nil
	}
	if reset {
		index = 0
	} else {
		for candidate, item := range v.ClipboardItems {
			if item.ID == previous {
				index = candidate
				break
			}
		}
	}
	if len(v.ClipboardItems) == 0 {
		v.ClipboardChosen = -1
		return
	}
	v.ClipboardChosen = max(0, min(index, len(v.ClipboardItems)-1))
	if reset || v.selectedClipboardID() != previous {
		v.clipboardList.ScrollIntoView(v.ClipboardChosen)
	}
}

func (v *View) ToggleDictionary() {
	if v.Mode == ModeDictionary {
		v.SetModeLauncher()
		return
	}
	if !v.DictionaryAvailable {
		v.Status = v.Text("词典库不可用", "Dictionary database unavailable")
		return
	}
	v.SetExpanded(true)
	v.launcherQuery = v.inputText.String()
	v.Query = v.inputText.String()
	v.Mode = ModeDictionary
	v.CalcResult = nil
	v.CalcHistory = nil
	v.EmojiItems = nil
	v.dictionaryScroll.X, v.dictionaryScroll.Y = 0, 0
	v.Filter()
	v.Input.Focus()
}

// backButton is the header's return control on every non-launcher screen:
// centered in the exact 26x26 leading slot so the search field never shifts.
func (v *View) backButton(c *ui.Context, tokens theme.Tokens) {
	button := ui.ButtonBase(c).Size(theme.ResultRowIcon, theme.ResultRowIcon).
		Center().Radius(theme.BarControlRadius).
		Tooltip(v.Text("返回 (Esc)", "Back (Esc)")).
		Label(v.Text("返回", "Back")).
		Cursor(ui.CursorPointer)
	target := ui.Transparent
	switch {
	case button.Pressed():
		target = tokens.ControlPress
	case button.Hovered():
		target = tokens.RowHover
	}
	color := tokens.TextSecondary
	if button.Hovered() {
		color = tokens.Text
	}
	button.Background(button.AnimateColor("back-bg", target, theme.HoverAnim())).Children(func() {
		ui.Icon(c, icons.Glyph("chevron-left")).Size(16, 16).TextColor(color)
	})
	if button.Clicked() {
		v.back()
	}
}

// back leaves history to the chat and any other mode to the launcher. Leaving
// chat remembers its draft before the mode changes.
func (v *View) back() {
	if v.Mode == ModeExtension {
		v.extensionEscape()
		return
	}
	switch v.Mode {
	case ModeAIHistory:
		v.SetModeAI(v.aiDraft)
	case ModeAI:
		v.SetModeLauncher()
	default:
		v.SetModeLauncher()
	}
}

// clipboardFilterButton states the active type filter in the header using the
// shared BarButton control and opens the type menu.
func (v *View) clipboardFilterButton(c *ui.Context, tokens theme.Tokens) {
	button := components.BarButton(c, tokens, components.BarButtonOptions{
		Chrome:   components.BarButtonRounded,
		Selected: v.ClipboardFilter != clipboard.FilterAll,
		Tooltip:  v.Text("按类型筛选 (Ctrl+P)", "Filter by type (Ctrl+P)"),
		Label:    v.Text("筛选类型", "Filter type"),
	}, func() {
		ui.Icon(c, icons.Glyph("filter")).Size(13, 13).TextColor(tokens.TextSecondary)
		ui.Text(c, clipboardFilterLabel(v.Chinese, v.ClipboardFilter)).
			FontSize(theme.BarFont).FontWeight(500).TextColor(tokens.TextSecondary).SingleLine()
		ui.Icon(c, icons.Glyph("chevron-down")).Size(11, 11).TextColor(tokens.TextTertiary)
	})
	button.Menu(func(m *ui.Menu) {
		for _, option := range clipboardFilterOptions {
			if m.Item(v.Text(option.zh, option.en)).Checked(v.ClipboardFilter == option.filter).Chosen() {
				v.SetClipboardFilter(option.filter)
			}
		}
	})
}

// aiModelButton shows the current default model using the shared BarButton and
// opens the controller's model menu.
func (v *View) aiModelButton(c *ui.Context, tokens theme.Tokens) {
	label := v.AIModelLabel
	if label == "" {
		label = v.Text("选择模型", "Choose model")
	}
	button := components.BarButton(c, tokens, components.BarButtonOptions{
		Chrome:  components.BarButtonRounded,
		Tooltip: v.Text("选择 AI 模型", "Choose AI model"),
		Label:   v.Text("选择 AI 模型", "Choose AI model"),
	}, func() {
		ui.Icon(c, icons.Glyph("sparkles")).Size(13, 13).TextColor(tokens.Brand)
		ui.Text(c, truncateLabel(label, 28)).FontSize(theme.BarFont).FontWeight(500).
			TextColor(tokens.TextSecondary).SingleLine()
		ui.Icon(c, icons.Glyph("chevron-down")).Size(11, 11).TextColor(tokens.TextTertiary)
	})
	if button.Clicked() && v.callbacks.AIModelMenu != nil {
		v.callbacks.AIModelMenu()
	}
}

func clipboardBucketTitle(item clipboard.Item, now time.Time, zh bool) string {
	if item.Pinned() {
		if zh {
			return "置顶"
		}
		return "Pinned"
	}
	t := time.Unix(item.CreatedAt, 0)
	y1, m1, d1 := now.Date()
	y2, m2, d2 := t.Date()
	if y1 == y2 && m1 == m2 && d1 == d2 {
		if zh {
			return "今天"
		}
		return "Today"
	}
	yesterday := now.AddDate(0, 0, -1)
	yy, ym, yd := yesterday.Date()
	if yy == y2 && ym == m2 && yd == d2 {
		if zh {
			return "昨天"
		}
		return "Yesterday"
	}
	if zh {
		return "更早"
	}
	return "Earlier"
}

func isClipboardLink(text string) bool {
	s := strings.TrimSpace(text)
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

func (v *View) clipboardBody(c *ui.Context, tokens theme.Tokens) {
	if len(v.ClipboardItems) == 0 {
		title := clipboardEmptyLabel(v.Chinese, v.ClipboardFilter)
		subtitle := v.Text("复制文本、链接或图片后会自动保存在这里", "Copied text, links, and images appear here automatically")
		if !v.ClipboardAvailable {
			title = v.Text("剪贴板存储不可用", "Clipboard storage unavailable")
			subtitle = v.Text("已有历史记录已保留", "Existing history is preserved")
		}
		if v.ClipboardError != "" {
			subtitle = v.ClipboardError
		}
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:     icons.Glyph("clipboard"),
			Title:    title,
			Subtitle: subtitle,
		})
		return
	}
	now := time.Now()
	ui.Row(c).FillWidth().Grow(1).Children(func() {
		ui.Column(c).Width(theme.ClipboardListWidth).FillHeight().Children(func() {
			v.clipboardList.Selected = &v.ClipboardChosen
			v.clipboardList.Label = func(i int) string { return clipboardRowTitle(v.ClipboardItems[i], v.Chinese) }
			list := components.ResultList(c, tokens, &v.clipboardList, len(v.ClipboardItems), func(i int) {
				bucket := clipboardBucketTitle(v.ClipboardItems[i], now, v.Chinese)
				showHeader := i == 0 || bucket != clipboardBucketTitle(v.ClipboardItems[i-1], now, v.Chinese)
				if showHeader {
					ui.Column(c).FillWidth().Children(func() {
						components.SectionHeader(c, tokens, bucket, i == 0)
						v.clipboardRow(c, i, tokens)
					})
					return
				}
				v.clipboardRow(c, i, tokens)
			}).Grow(1).Padding(0, theme.SpaceMD).Label(v.Text("剪贴板历史", "Clipboard history"))
			if list.Submitted() {
				v.open()
			}
		})
		// Deliberate single vertical hairline separating list from preview pane.
		components.VerticalHairline(c, tokens)
		v.clipboardPreviewBody(c, tokens)
	})
}

func (v *View) clipboardPreviewBody(c *ui.Context, tokens theme.Tokens) {
	id := v.selectedClipboardID()
	if id != v.clipboardPreviewID {
		v.clipboardPreviewID = id
		v.clipboardPreview.X, v.clipboardPreview.Y = 0, 0
	}
	if id == "" {
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:     icons.Glyph("clipboard"),
			Title:    v.Text("未选择条目", "Nothing selected"),
			Subtitle: v.Text("选择左侧一条记录以查看完整内容与元信息", "Select an entry on the left to inspect its full contents"),
		})
		return
	}
	item := v.ClipboardItems[v.ClipboardChosen]
	var imgW, imgH int
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		if item.Kind == clipboard.KindImage {
			imgW, imgH = v.clipboardImagePreview(c, tokens, item)
		} else {
			ui.Scroll(c).Grow(1).FillWidth().TrackScroll(&v.clipboardPreview).Children(func() {
				ui.Column(c).FillWidth().Padding(theme.SpaceXL, theme.SpaceXXL).Gap(theme.SpaceMD).Children(func() {
					ui.Text(c, item.Text).FillWidth().FontSize(theme.RowFont).TextColor(tokens.NoteText).Selectable()
				})
			})
		}
		// Refined bottom metadata bar (kind, stats/dimensions, time, quick pin).
		ui.Row(c).FillWidth().Padding(theme.SpaceMD, theme.SpaceXL).Gap(theme.SpaceLG).
			AlignItems(ui.Center).BorderWidth(1, 0, 0, 0).BorderColor(tokens.Line2).
			Children(func() {
				kindLabel := v.Text("纯文本", "Text")
				if item.Kind == clipboard.KindImage {
					kindLabel = v.Text("图片", "Image")
				} else if isClipboardLink(item.Text) {
					kindLabel = v.Text("链接", "Link")
				}
				ui.Row(c).Padding(theme.SpaceXXS, theme.SpaceSM).Radius(theme.KeyCapRadius).
					Background(tokens.ControlSurface).Children(func() {
					ui.Text(c, kindLabel).FontSize(theme.KeyCapFont).FontWeight(500).TextColor(tokens.TextSecondary).SingleLine()
				})
				if item.Kind == clipboard.KindImage {
					if imgW > 0 && imgH > 0 {
						ui.Text(c, fmt.Sprintf("%d × %d px", imgW, imgH)).
							Font(theme.MonospaceFont).FontSize(theme.CaptionFont).TextColor(tokens.TextTertiary).SingleLine()
					}
				} else {
					chars := utf8.RuneCountInString(item.Text)
					words := len(strings.Fields(item.Text))
					stats := fmt.Sprintf(v.Text("%d 字符 · %d 词", "%d chars · %d words"), chars, words)
					ui.Text(c, stats).FontSize(theme.CaptionFont).TextColor(tokens.TextTertiary).SingleLine()
				}
				ui.Spacer(c).Grow(1)
				if item.CreatedAt > 0 {
					ui.Text(c, time.Unix(item.CreatedAt, 0).Format("01-02 15:04")).
						Font(theme.MonospaceFont).FontSize(theme.CaptionFont).TextColor(tokens.TextTertiary).SingleLine()
				}
				pinTip := v.Text("置顶 (Ctrl+.)", "Pin (Ctrl+.)")
				if item.Pinned() {
					pinTip = v.Text("取消置顶 (Ctrl+.)", "Unpin (Ctrl+.)")
				}
				pinBtn := components.BarButton(c, tokens, components.BarButtonOptions{
					Chrome:   components.BarButtonRounded,
					Selected: item.Pinned(),
					Compact:  true,
					Tooltip:  pinTip,
					Label:    pinTip,
				}, func() {
					tint := tokens.TextTertiary
					if item.Pinned() {
						tint = tokens.PrimaryAction
					}
					ui.Icon(c, icons.Glyph("pin")).Size(13, 13).TextColor(tint)
				})
				if pinBtn.Clicked() {
					v.pinSelectedClipboard()
				}
			})
	})
}

// clipboardImagePreview gives the image the preview stage with rounded corners
// and click-to-zoom, returning its loaded pixel dimensions for the metadata bar.
func (v *View) clipboardImagePreview(c *ui.Context, tokens theme.Tokens, item clipboard.Item) (int, int) {
	var w, h int
	ui.Column(c).Grow(1).FillWidth().Padding(theme.SpaceXL).Center().Children(func() {
		var bitmap *ui.Bitmap
		loading := false
		if v.callbacks.ClipboardImage != nil {
			bitmap, loading = v.callbacks.ClipboardImage(item)
		}
		if bitmap != nil {
			w, h = bitmap.Size()
			ui.Image(c, bitmap).FillWidth().Grow(1).Fit(ui.Contain).
				Radius(theme.CardRadius).Cursor(ui.CursorPointer).
				Tooltip(v.Text("点击放大预览", "Click to zoom")).
				Label(v.Text("剪贴板图片预览", "Clipboard image preview")).
				OnClick(func() { v.ClipboardZoomOpen = true })
			return
		}
		if loading {
			ui.Column(c).Center().Gap(theme.SpaceMD).Children(func() {
				ui.Spinner(c).Size(18, 18)
				ui.Text(c, v.Text("正在加载图片预览…", "Loading image preview…")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextTertiary).Role(ui.RoleStatus)
			})
			return
		}
		components.EmptyState(c, tokens, components.EmptyStateOptions{
			Icon:  icons.Glyph("image"),
			Title: v.Text("无法加载图片预览", "Image preview unavailable"),
		})
	})
	return w, h
}

// renderClipboardZoom presents the enlarged clipboard image inside an elevated
// DialogBase modal with dimmed backdrop and a quiet Esc close hint.
func (v *View) renderClipboardZoom(c *ui.Context, tokens theme.Tokens) {
	if !v.ClipboardZoomOpen || v.Mode != ModeClipboard {
		return
	}
	id := v.selectedClipboardID()
	if id == "" {
		v.ClipboardZoomOpen = false
		return
	}
	item := v.ClipboardItems[v.ClipboardChosen]
	if item.Kind != clipboard.KindImage {
		v.ClipboardZoomOpen = false
		return
	}
	var bitmap *ui.Bitmap
	loading := false
	if v.callbacks.ClipboardImage != nil {
		bitmap, loading = v.callbacks.ClipboardImage(item)
	}
	ui.DialogBase(c, &v.ClipboardZoomOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(tokens.DialogDimming)
		panel.Padding(theme.SpaceXL).
			Radius(theme.DialogRadius).
			Background(tokens.PopoverSurface).
			Border(1, tokens.PopoverBorder).
			Shadow(0, 18, 44, 0, tokens.PopoverShadow).
			Children(func() {
				ui.Column(c).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
					if bitmap != nil {
						w, h := bitmap.Size()
						ui.Image(c, bitmap).Size(theme.PanelWidth-120, theme.PanelHeight-160).
							Fit(ui.Contain).Radius(theme.CardRadius).
							Label(v.Text("剪贴板图片预览", "Clipboard image preview"))
						ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(theme.SpaceMD).Children(func() {
							ui.Text(c, fmt.Sprintf("%d × %d px", w, h)).
								Font(theme.MonospaceFont).FontSize(theme.CaptionFont).TextColor(tokens.TextTertiary)
							ui.Spacer(c).Grow(1)
							components.KeyCapChip(c, tokens, "Esc", components.KeyCapOutlined, components.KeyCapCompact)
							ui.Text(c, v.Text("关闭", "Close")).FontSize(theme.CaptionFont).TextColor(tokens.TextSecondary)
						})
						return
					}
					if loading {
						ui.Spinner(c).Size(18, 18)
					} else {
						ui.Text(c, v.Text("无法加载图片预览", "Image preview unavailable")).
							FontSize(theme.TrailingFont).TextColor(tokens.TextTertiary)
					}
				})
			})
	})
}

func (v *View) clipboardRow(c *ui.Context, i int, tokens theme.Tokens) {
	item := v.ClipboardItems[i]
	var thumbnail *ui.Bitmap
	var glyph *ui.SVG
	if item.Kind == clipboard.KindImage {
		if v.callbacks.ClipboardThumbnail != nil {
			thumbnail, _ = v.callbacks.ClipboardThumbnail(item)
		}
		if thumbnail == nil {
			glyph = icons.Glyph("image")
		}
	} else if isClipboardLink(item.Text) {
		glyph = icons.Glyph("link")
	} else {
		glyph = icons.Glyph("file-text")
	}
	badge := ""
	if item.Pinned() {
		badge = v.Text("置顶", "Pin")
	}
	components.ResultRow(c, tokens, components.Row{
		Icon:       thumbnail,
		GlyphIcon:  glyph,
		IconRadius: theme.ThumbnailRadius,
		IconFit:    ui.Cover,
		Title:      clipboardRowTitle(item, v.Chinese),
		Badge:      badge,
		Selected:   i == v.ClipboardChosen,
	})
}

func clipboardRowTitle(item clipboard.Item, chinese bool) string {
	if item.Kind == clipboard.KindImage {
		if chinese {
			return "[图片]"
		}
		return "[Image]"
	}
	return collapseClipboardText(item.Text, 200)
}

func clipboardRowFallback(item clipboard.Item, chinese bool) string {
	if item.Kind == clipboard.KindImage {
		if chinese {
			return "图"
		}
		return "IMG"
	}
	return "TXT"
}

func collapseClipboardText(text string, maxChars int) string {
	var builder strings.Builder
	chars := 0
	lastSpace := false
	for _, r := range text {
		if chars == maxChars {
			break
		}
		if r == '\n' || r == '\r' || r == '\t' || r == ' ' {
			if builder.Len() > 0 && !lastSpace {
				builder.WriteByte(' ')
				chars++
				lastSpace = true
			}
			continue
		}
		builder.WriteRune(r)
		chars++
		lastSpace = false
	}
	return strings.TrimRight(builder.String(), " ")
}

func (v *View) CycleClipboardFilter() {
	next := (int(v.ClipboardFilter) + 1) % len(clipboardFilterOptions)
	v.SetClipboardFilter(clipboard.Filter(next))
}

// SetClipboardFilter applies one type filter and starts the list over, so a
// menu choice and the Ctrl+P cycle share the same reset and reload.
func (v *View) SetClipboardFilter(filter clipboard.Filter) {
	if v.ClipboardFilter == filter {
		return
	}
	v.ClipboardFilter = filter
	if v.callbacks.SetClipboardFilter != nil {
		v.callbacks.SetClipboardFilter(filter)
	}
	v.ClipboardChosen = -1
	v.Filter()
}

func (v *View) pinSelectedClipboard() {
	if v.ClipboardChosen < 0 || v.ClipboardChosen >= len(v.ClipboardItems) {
		return
	}
	item := v.ClipboardItems[v.ClipboardChosen]
	if v.callbacks.ClipboardPin != nil {
		v.callbacks.ClipboardPin(item)
	}
}

func (v *View) pasteSelectedClipboard() {
	if !v.Expanded {
		v.SetExpanded(true)
		return
	}
	if v.ClipboardChosen < 0 || v.ClipboardChosen >= len(v.ClipboardItems) {
		return
	}
	item := v.ClipboardItems[v.ClipboardChosen]
	if v.callbacks.ClipboardPaste != nil {
		v.callbacks.ClipboardPaste(item)
	}
}

func (v *View) copySelectedClipboard() {
	if v.ClipboardChosen < 0 || v.ClipboardChosen >= len(v.ClipboardItems) {
		return
	}
	item := v.ClipboardItems[v.ClipboardChosen]
	if v.callbacks.ClipboardCopy != nil {
		v.callbacks.ClipboardCopy(item)
	}
}

func (v *View) deleteSelectedClipboard() {
	if v.ClipboardChosen < 0 || v.ClipboardChosen >= len(v.ClipboardItems) {
		return
	}
	item := v.ClipboardItems[v.ClipboardChosen]
	if v.callbacks.ClipboardDelete != nil {
		v.callbacks.ClipboardDelete(item)
	}
}

func (v *View) pastePinned(digit byte) {
	if v.callbacks.ClipboardPinned != nil {
		v.callbacks.ClipboardPinned(digit)
	}
}

// clipboardFilterOptions is the menu order, and the order Ctrl+P cycles.
var clipboardFilterOptions = [...]struct {
	filter clipboard.Filter
	zh     string
	en     string
}{
	{clipboard.FilterAll, "全部类型", "All Types"},
	{clipboard.FilterText, "仅文本", "Text Only"},
	{clipboard.FilterImages, "仅图片", "Images Only"},
	{clipboard.FilterLinks, "仅链接", "Links Only"},
	{clipboard.FilterEmails, "仅邮箱", "Emails Only"},
}

func clipboardFilterLabel(chinese bool, filter clipboard.Filter) string {
	for _, option := range clipboardFilterOptions {
		if option.filter == filter {
			if chinese {
				return option.zh
			}
			return option.en
		}
	}
	if chinese {
		return "全部类型"
	}
	return "All Types"
}

func clipboardEmptyLabel(chinese bool, filter clipboard.Filter) string {
	if chinese {
		switch filter {
		case clipboard.FilterText:
			return "剪贴板历史中没有文本"
		case clipboard.FilterImages:
			return "剪贴板历史中没有图片"
		case clipboard.FilterLinks:
			return "剪贴板历史中没有链接"
		case clipboard.FilterEmails:
			return "剪贴板历史中没有邮箱"
		default:
			return "剪贴板历史为空"
		}
	}
	switch filter {
	case clipboard.FilterText:
		return "No text in clipboard history"
	case clipboard.FilterImages:
		return "No images in clipboard history"
	case clipboard.FilterLinks:
		return "No links in clipboard history"
	case clipboard.FilterEmails:
		return "No email addresses in clipboard history"
	default:
		return "Clipboard history is empty"
	}
}
