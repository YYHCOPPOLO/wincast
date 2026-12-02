// Package settings holds the pure settings-window model: the tab order and
// labels the original application used, plus copy that does not depend on UI
// or disk state.
package settings

import "strings"

// Tab is one page of the settings window. The order matches the original
// application so muscle memory and screenshots stay comparable.
type Tab uint8

const (
	General Tab = iota
	Applications
	SystemSettings
	SystemActions
	Commands
	Quicklinks
	AI
	QuickActions
	FileSearch
	Notes
	Snippets
	WindowManagement
	Clipboard
	Emoji
	Calendar
	Extensions
	Permissions
	Backup
	About
)

// TabCount is the number of settings pages.
const TabCount = int(About) + 1

// Section groups tabs in the sidebar.
type Section uint8

const (
	SectionGeneral Section = iota
	SectionLauncher
	SectionFeatures
	SectionAdvanced
)

// AllTabs lists every page in sidebar order.
func AllTabs() []Tab {
	tabs := make([]Tab, 0, TabCount)
	for tab := General; tab <= About; tab++ {
		tabs = append(tabs, tab)
	}
	return tabs
}

// Tabs returns the pages of one sidebar section.
func (s Section) Tabs() []Tab {
	switch s {
	case SectionGeneral:
		return []Tab{General, Permissions}
	case SectionLauncher:
		return []Tab{Applications, SystemSettings, SystemActions, Commands, Quicklinks}
	case SectionFeatures:
		return []Tab{AI, QuickActions, FileSearch, Notes, Snippets, WindowManagement, Clipboard, Emoji, Calendar, Extensions}
	default:
		return []Tab{Backup, About}
	}
}

// Title is the section header shown above its tabs.
func (s Section) Title(zh bool) string {
	if zh {
		switch s {
		case SectionGeneral:
			return "通用"
		case SectionLauncher:
			return "启动器"
		case SectionFeatures:
			return "功能"
		default:
			return "高级"
		}
	}
	switch s {
	case SectionGeneral:
		return "General"
	case SectionLauncher:
		return "Launcher"
	case SectionFeatures:
		return "Features"
	default:
		return "Advanced"
	}
}

// AllSections lists sidebar sections top to bottom.
func AllSections() []Section {
	return []Section{SectionGeneral, SectionLauncher, SectionFeatures, SectionAdvanced}
}

// ID is the stable identifier used by the sidebar widget and by persisted
// state; it never changes with the visible language.
func (t Tab) ID() string {
	switch t {
	case General:
		return "general"
	case Applications:
		return "applications"
	case SystemSettings:
		return "system-settings"
	case SystemActions:
		return "system-actions"
	case Commands:
		return "commands"
	case Quicklinks:
		return "quicklinks"
	case AI:
		return "ai"
	case QuickActions:
		return "quick-actions"
	case FileSearch:
		return "file-search"
	case Notes:
		return "notes"
	case Snippets:
		return "snippets"
	case WindowManagement:
		return "window-management"
	case Clipboard:
		return "clipboard"
	case Emoji:
		return "emoji"
	case Calendar:
		return "calendar"
	case Extensions:
		return "extensions"
	case Permissions:
		return "permissions"
	case Backup:
		return "backup"
	case About:
		return "about"
	}
	return ""
}

// TabFromID resolves a sidebar selection back to a page.
func TabFromID(id string) (Tab, bool) {
	for _, tab := range AllTabs() {
		if tab.ID() == id {
			return tab, true
		}
	}
	return General, false
}

// Title is the localized page heading.
func (t Tab) Title(zh bool) string {
	if zh {
		switch t {
		case General:
			return "通用"
		case Applications:
			return "应用"
		case SystemSettings:
			return "系统设置"
		case SystemActions:
			return "系统操作"
		case Commands:
			return "命令"
		case Quicklinks:
			return "快捷链接"
		case AI:
			return "AI"
		case QuickActions:
			return "快捷操作"
		case FileSearch:
			return "文件搜索"
		case Notes:
			return "笔记"
		case Snippets:
			return "片段"
		case WindowManagement:
			return "窗口管理"
		case Clipboard:
			return "剪贴板"
		case Emoji:
			return "表情与符号"
		case Calendar:
			return "日历"
		case Extensions:
			return "扩展"
		case Permissions:
			return "权限"
		case Backup:
			return "备份"
		case About:
			return "关于"
		}
		return ""
	}
	switch t {
	case General:
		return "General"
	case Applications:
		return "Applications"
	case SystemSettings:
		return "System Settings"
	case SystemActions:
		return "System Actions"
	case Commands:
		return "Commands"
	case Quicklinks:
		return "Quicklinks"
	case AI:
		return "AI"
	case QuickActions:
		return "Quick Actions"
	case FileSearch:
		return "File Search"
	case Notes:
		return "Notes"
	case Snippets:
		return "Snippets"
	case WindowManagement:
		return "Window Management"
	case Clipboard:
		return "Clipboard"
	case Emoji:
		return "Emoji & Symbols"
	case Calendar:
		return "Calendar"
	case Extensions:
		return "Extensions"
	case Permissions:
		return "Permissions"
	case Backup:
		return "Backup"
	case About:
		return "About"
	}
	return ""
}

// Subtitle describes a settings page beneath its heading.
func (t Tab) Subtitle(zh bool) string {
	if zh {
		switch t {
		case General:
			return "全局快捷键、外观主题、窗口行为与开机启动"
		case Permissions:
			return "查看 Wincast 所需的 Windows 系统权限与快捷入口"
		case Applications:
			return "管理已索引应用的收藏、显示状态与搜索别名"
		case SystemSettings:
			return "控制 Windows 系统设置入口的可见性与别名"
		case SystemActions:
			return "管理系统电源、音量与桌面操作的可见性与别名"
		case Commands:
			return "创建并管理自定义命令行动作与全局快捷键"
		case Quicklinks:
			return "配置支持动态占位符的网址与文件路径快捷入口"
		case AI:
			return "配置 AI 服务商连接、默认模型、系统提示词与对话保留策略"
		case QuickActions:
			return "配置针对选中文本的 AI 润色、翻译与摘要行为"
		case FileSearch:
			return "自定义本地文件搜索目录范围与忽略规则"
		case Notes:
			return "启用浮动笔记窗口并配置全局呼出快捷键"
		case Snippets:
			return "管理全局关键词展开文本片段与动态模板"
		case WindowManagement:
			return "自定义前台窗口分屏布局、间距与循环半屏行为"
		case Clipboard:
			return "管理剪贴板历史监听、保留周期与排除应用列表"
		case Emoji:
			return "设置默认 Emoji 肤色与快速打开快捷键"
		case Calendar:
			return "连接本地日历以查看即将开始的会议并一键入会"
		case Extensions:
			return "安装、配置并管理 Raycast 兼容扩展及其命令快捷键"
		case Backup:
			return "导出或导入 .wincast 备份、Raycast 数据与旧版配置"
		case About:
			return "版本信息、项目主页与支持选项"
		}
		return ""
	}
	switch t {
	case General:
		return "Global hotkeys, appearance, palette behavior, and startup"
	case Permissions:
		return "Windows permissions used by Wincast features"
	case Applications:
		return "Manage favorites, visibility, and aliases for indexed apps"
	case SystemSettings:
		return "Control launcher visibility and aliases for Windows Settings"
	case SystemActions:
		return "Manage power, volume, and desktop system actions"
	case Commands:
		return "Create custom shell commands and global command shortcuts"
	case Quicklinks:
		return "Configure reusable URLs and paths with dynamic placeholders"
	case AI:
		return "Configure API connections, default model, prompts, and history"
	case QuickActions:
		return "Configure AI rewrite, grammar, summary, and translation actions"
	case FileSearch:
		return "Customize local search directories and ignore patterns"
	case Notes:
		return "Enable the floating notes panel and manage its shortcut"
	case Snippets:
		return "Manage keyword-triggered text snippets and templates"
	case WindowManagement:
		return "Configure window tiling gaps, repeat cycling, and visibility"
	case Clipboard:
		return "Configure history capture, retention, and excluded apps"
	case Emoji:
		return "Choose default emoji skin tone and picker shortcut"
	case Calendar:
		return "Read local calendars for upcoming events and quick join"
	case Extensions:
		return "Install and configure Raycast-compatible extensions"
	case Backup:
		return "Export or restore .wincast backups, Raycast exports, and legacy data"
	case About:
		return "Version details, project links, and support"
	}
	return ""
}

// SearchHit represents one matched Settings page or item for sidebar search.
type SearchHit struct {
	Tab        Tab
	Title      string
	Breadcrumb string
}

type searchEntry struct {
	tab      Tab
	zhTitle  string
	enTitle  string
	keywords string
}

var searchCatalog = []searchEntry{
	{General, "全局快捷键", "Global shortcut / Hotkey", "hotkey shortcut 快捷键 热键 alt space"},
	{General, "外观与主题", "Appearance & Theme", "dark light system 主题 浅色 深色 外观"},
	{General, "毛玻璃背景", "Glass background", "acrylic mica vibrancy blur 毛玻璃 透明 背景"},
	{General, "界面语言", "Language", "chinese english 中文 英文 语言"},
	{General, "紧凑模式", "Compact mode", "compact favorites 紧凑 收藏"},
	{General, "开机启动与托盘", "Launch at login & Tray", "startup login tray 开机 启动 托盘"},
	{General, "双击修饰键", "Double-tap modifier", "double tap ctrl alt shift 双击 修饰键"},
	{General, "应用目录与排序", "App directories & Ranking", "directories ranking reset 目录 排序 重置"},
	{Permissions, "系统权限", "Permissions", "uiautomation accessibility keyboard calendar 权限 辅助功能 钩子"},
	{Applications, "应用程序列表", "Applications list", "apps favorites alias hide 应用 收藏 别名 隐藏"},
	{SystemSettings, "Windows 系统设置", "Windows System Settings", "settings pane 系统设置"},
	{SystemActions, "系统操作", "System Actions", "sleep restart shutdown volume trash 关机 重启 音量 回收站"},
	{Commands, "自定义命令", "Custom Commands", "shell script terminal command 命令 终端 脚本"},
	{Quicklinks, "快捷链接", "Quicklinks", "url link placeholder 链接 网址 占位符"},
	{AI, "AI 模型与 API 连接", "AI Models & API Connections", "openai anthropic gemini openrouter key model 模型 密钥 提示词"},
	{QuickActions, "AI 快捷操作", "AI Quick Actions", "grammar rewrite summarize translate 润色 翻译 摘要"},
	{FileSearch, "文件搜索范围与忽略规则", "File Search scopes & ignores", "files folders scopes ignore 文件 搜索 目录 忽略"},
	{Notes, "浮动笔记", "Floating Notes", "notes markdown 笔记"},
	{Snippets, "文本片段展开", "Text Snippets", "snippets keyword expand 片段 关键词 展开"},
	{WindowManagement, "窗口管理与间距", "Window Management & Gap", "window tile half gap 窗口 分屏 间距"},
	{Clipboard, "剪贴板历史与排除应用", "Clipboard history & Exclusions", "clipboard retention exclude clear 剪贴板 保留 排除 清空"},
	{Emoji, "表情与肤色", "Emoji & Skin tone", "emoji tone symbols 表情 肤色 符号"},
	{Calendar, "日历与自动入会", "Calendar & Auto join", "calendar meeting zoom teams 日历 会议 入会"},
	{Extensions, "扩展商店与管理", "Extensions & Store", "raycast extension store install 扩展 商店 安装 插件"},
	{Backup, "导出导入与旧版迁移", "Backup, Raycast & Legacy migration", "export import backup raycast migrate snapshot 备份 导出 导入 迁移 快照"},
	{About, "关于 Wincast", "About Wincast", "version github support 关于 版本 支持"},
}

// Search filters Settings tabs and key items against a free-text query.
func Search(query string, zh bool) []SearchHit {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	terms := strings.Fields(q)
	seen := make(map[Tab]bool, TabCount)
	hits := make([]SearchHit, 0, 10)
	matchesAll := func(haystack string) bool {
		lower := strings.ToLower(haystack)
		for _, term := range terms {
			if !strings.Contains(lower, term) {
				return false
			}
		}
		return true
	}
	// First rank exact/title tab matches.
	for _, tab := range AllTabs() {
		hay := tab.Title(true) + " " + tab.Title(false) + " " + tab.Subtitle(true) + " " + tab.Subtitle(false)
		if matchesAll(hay) {
			seen[tab] = true
			hits = append(hits, SearchHit{
				Tab:        tab,
				Title:      tab.Title(zh),
				Breadcrumb: tab.Subtitle(zh),
			})
		}
	}
	// Then include sub-setting matches whose tab was not already listed.
	for _, entry := range searchCatalog {
		if seen[entry.tab] {
			continue
		}
		hay := entry.zhTitle + " " + entry.enTitle + " " + entry.keywords
		if matchesAll(hay) {
			seen[entry.tab] = true
			title := entry.enTitle
			if zh {
				title = entry.zhTitle
			}
			hits = append(hits, SearchHit{
				Tab:        entry.tab,
				Title:      title,
				Breadcrumb: entry.tab.Title(zh),
			})
		}
	}
	return hits
}

// Permission is one Windows permission row. The original app never prompts at
// launch; each row opens the matching Settings page.
type Permission struct {
	Title    string
	Subtitle string
	URI      string
}

// Permissions lists the capabilities this build actually uses.
func PermissionRows(zh bool) []Permission {
	if zh {
		return []Permission{
			{"辅助功能", "用于把内容粘贴到前台应用。", "ms-settings:privacy-general"},
			{"低级键盘钩子", "片段、双击修饰键和全局快捷键。启动时不提示。", "ms-settings:privacy"},
			{"日历", "未授予日历权限前，会议列表为空。", "ms-settings:privacy-calendar"},
		}
	}
	return []Permission{
		{"UI Automation", "Used to paste into the frontmost app.", "ms-settings:privacy-general"},
		{"Low-level keyboard hook", "Snippets, double-tap and global shortcuts. Not prompted at launch.", "ms-settings:privacy"},
		{"Calendar", "Meetings stay empty until Calendar access is granted.", "ms-settings:privacy-calendar"},
	}
}

// BackupAction identifies one row on the Backup page.
type BackupAction uint8

const (
	BackupExport BackupAction = iota
	BackupImport
	BackupRaycast
	BackupMigrate
)

// BackupActions lists the Backup page rows in the original order.
func BackupActions() []BackupAction {
	return []BackupAction{BackupExport, BackupImport, BackupRaycast, BackupMigrate}
}

// Title is the localized Backup row label.
func (a BackupAction) Title(zh bool) string {
	if zh {
		switch a {
		case BackupExport:
			return "导出设置…"
		case BackupImport:
			return "导入设置…"
		case BackupRaycast:
			return "从 Raycast 导入…"
		default:
			return "迁移旧版数据…"
		}
	}
	switch a {
	case BackupExport:
		return "Export Settings…"
	case BackupImport:
		return "Import Settings…"
	case BackupRaycast:
		return "Import from Raycast…"
	default:
		return "Migrate Legacy Data…"
	}
}

// LaunchAtLoginKey is the HKCU Run value name this build owns.
const LaunchAtLoginKey = "Wincast"

// LegacyLaunchAtLoginKey is the HKCU Run value name the retired Windows
// application owned; it is read only to carry that preference into this build.
const LegacyLaunchAtLoginKey = "Tinycast"
