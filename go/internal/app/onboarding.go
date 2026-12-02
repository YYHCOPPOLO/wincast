package app

import (
	"log"
	"os"
	"path/filepath"

	"github.com/YYHCOPPOLO/wincast/go/internal/brand"
	"github.com/YYHCOPPOLO/wincast/go/internal/features/settings"
	"github.com/YYHCOPPOLO/wincast/go/internal/storage"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/components"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const onboardingDoneFile = "onboarding-done"

func (c *controller) onboardingDonePath() string {
	return filepath.Join(c.profile.settings, onboardingDoneFile)
}

// showOnboardingIfNeeded opens the first-run window once per profile. The
// legacy app used the same marker file, so an upgraded profile does not see it
// again.
func (c *controller) showOnboardingIfNeeded() {
	if _, err := os.Stat(c.onboardingDonePath()); err == nil {
		return
	}
	if legacy, err := os.UserConfigDir(); err == nil {
		if _, err := os.Stat(filepath.Join(legacy, storage.LegacyID, onboardingDoneFile)); err == nil {
			c.finishOnboarding()
			return
		}
	}
	c.showOnboarding()
}

func (c *controller) showOnboarding() {
	if c.onboarding != nil {
		showWindow(c.onboarding)
		return
	}
	c.onboardingStep = 0
	c.onboarding = c.newMaterialWindow(mygo.WindowOptions{
		Title: c.text("欢迎使用 Wincast", "Welcome to Wincast"),
		Width: 540, Height: 440, Hidden: true, DisableResize: true,
		BackgroundColor: "light-dark(#f4f4f6, #1a1a1e)",
		Content:         ui.View(c.onboardingView),
	})
	c.onboarding.OnClosed(func() {
		c.cancelCommandShortcutRecording()
		c.finishOnboarding()
		c.onboarding = nil
	})
	c.onboarding.Center()
	showWindow(c.onboarding)
}

func (c *controller) onboardingView(ctx *ui.Context) {
	tokens := theme.ForContext(ctx)
	ctx.SetTheme(tokens.Theme())
	defer ctx.Root().Background(tokens.PageBackground(ctx.Vibrancy()))
	zh := c.language == "zh"
	const onboardHotkeyID = "onboarding-launcher"

	ui.Column(ctx).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
		p.FillGradient(
			ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 150},
			ui.LinearGradient{Angle: 180, From: tokens.Sheen, To: tokens.Sheen.Alpha(0)},
			0,
		)
	}).Padding(28, 34).Gap(18).Children(func() {
		// Brand header.
		ui.Column(ctx).FillWidth().AlignItems(ui.Center).Gap(theme.SpaceMD).Children(func() {
			ui.Image(ctx, brand.IconBitmap()).Size(52, 52).Radius(14).Role(ui.RoleNone)
			ui.Text(ctx, onboardingTitle(c.onboardingStep, zh)).FontSize(22).FontWeight(700).
				TextColor(tokens.Text).TextAlign(ui.Center).Role(ui.RoleHeading)
			ui.Text(ctx, onboardingSubtitle(c.onboardingStep, zh)).FontSize(theme.TrailingFont).
				TextColor(tokens.TextSecondary).TextAlign(ui.Center)
		})

		// Step content card.
		ui.Column(ctx).FillWidth().Grow(1).Justify(ui.Center).Children(func() {
			components.SettingsCard(ctx, tokens, "", func() {
				switch c.onboardingStep {
				case 0:
					components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
						Title:    c.text("全局呼出热键", "Global Hotkey"),
						Subtitle: c.text("点击右侧按钮并按下你习惯的组合键（如 Alt+Space）", "Click to record your preferred shortcut (e.g. Alt+Space)"),
						Icon:     icons.Glyph("keyboard"),
					}, func() {
						components.ShortcutRecorder(ctx, tokens, components.ShortcutRecorderOptions{
							Key:           onboardHotkeyID,
							Value:         c.hotkey,
							Recording:     c.commandShortcutRecording == onboardHotkeyID,
							Placeholder:   c.text("点击录制", "Record"),
							RecordingHint: c.text("按下组合键…", "Type chord…"),
							OnStart:       func() { c.beginCommandShortcutRecording(onboardHotkeyID) },
							OnCancel:      func() { c.cancelCommandShortcutRecording() },
							OnCapture: func(accel string) {
								c.setHotkey(accel)
								c.hotkeyDraft = c.hotkey
								c.endCommandShortcutRecording()
							},
						})
					})
				case 1:
					components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
						Title:    c.text("UI Automation 粘贴恢复", "UI Automation Pasting"),
						Subtitle: c.text("用于将剪贴板条目、Emoji 和片段直接粘回上一个活动窗口", "Restores focus and pastes clips, emoji, and snippets into your active app"),
						Icon:     icons.Glyph("shield"),
					}, func() {
						if ui.Button(ctx, c.text("权限设置", "Permissions")).Clicked() {
							c.openPermissionSettings("ms-settings:privacy-general")
						}
					})
				case 2:
					components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
						Title:    c.text("从 Raycast 导入数据", "Import from Raycast"),
						Subtitle: c.text("可导入设置与片段；API 密钥与自动能力默认保持关闭", "Import settings and snippets; API keys and capability grants stay opt-in"),
						Icon:     icons.Glyph("archive"),
					}, func() {
						if ui.Button(ctx, c.text("前往备份页", "Open Backup")).Clicked() {
							c.settingsTab = settings.Backup
							if c.onboarding != nil {
								c.onboarding.Hide()
							}
							c.openSettings()
						}
					})
				default:
					ui.Row(ctx).FillWidth().Padding(theme.SpaceXL, 18).Gap(theme.SpaceLG).AlignItems(ui.Center).Children(func() {
						components.SettingsTabIcon(ctx, icons.Glyph("check-circle"), tokens.Success, 34)
						ui.Column(ctx).Grow(1).Gap(2).Children(func() {
							ui.Text(ctx, c.text("准备就绪", "Ready to launch")).FontSize(theme.RowFont).FontWeight(600).TextColor(tokens.Text)
							ui.Row(ctx).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
								ui.Text(ctx, c.text("随时按下", "Press")).FontSize(theme.CaptionFont).TextColor(tokens.TextSecondary)
								components.KeyCapShortcut(ctx, tokens, c.hotkey, components.KeyCapFilled, components.KeyCapCompact)
								ui.Text(ctx, c.text("呼出命令面板", "anytime to open Wincast")).FontSize(theme.CaptionFont).TextColor(tokens.TextSecondary)
							})
						})
					})
				}
			})
		})

		// Navigation footer: Back button, progress dots, Continue / Get Started button.
		ui.Row(ctx).FillWidth().AlignItems(ui.Center).Gap(theme.SpaceMD).Children(func() {
			ui.Row(ctx).Width(100).AlignItems(ui.Center).Children(func() {
				if c.onboardingStep > 0 {
					if ui.Button(ctx, c.text("上一步", "Back")).Clicked() {
						c.cancelCommandShortcutRecording()
						c.onboardingStep--
					}
				}
			})

			ui.Row(ctx).Grow(1).Justify(ui.Center).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
				for i := range 4 {
					w := float32(7)
					col := tokens.ControlSurface
					if i == c.onboardingStep {
						w = 20
						col = tokens.Accent
					} else if i < c.onboardingStep {
						col = tokens.Accent.Alpha(0.45)
					}
					ui.Box(ctx).Width(w).Height(7).Radius(3.5).Background(col)
				}
			})

			ui.Row(ctx).Width(100).Justify(ui.End).AlignItems(ui.Center).Children(func() {
				label := c.text("继续", "Continue")
				if c.onboardingStep == 3 {
					label = c.text("开始使用", "Get Started")
				}
				if ui.PrimaryButton(ctx, label).Clicked() {
					c.cancelCommandShortcutRecording()
					if c.onboardingStep >= 3 {
						c.finishOnboarding()
						if c.onboarding != nil {
							c.onboarding.Hide()
						}
						return
					}
					c.onboardingStep++
				}
			})
		})
	})
}

func (c *controller) finishOnboarding() {
	if err := storage.WriteFileAtomic(c.onboardingDonePath(), []byte("1\n"), 0o600); err != nil {
		log.Printf("onboarding marker failed: %v", err)
	}
}

func onboardingTitle(step int, zh bool) string {
	if zh {
		switch step {
		case 0:
			return "欢迎使用 Wincast"
		case 1:
			return "允许粘贴回前台应用"
		case 2:
			return "迁移既有配置"
		default:
			return "一切就绪"
		}
	}
	switch step {
	case 0:
		return "Welcome to Wincast"
	case 1:
		return "Enable Pasting"
	case 2:
		return "Import from Raycast"
	default:
		return "You're All Set"
	}
}

func onboardingSubtitle(step int, zh bool) string {
	if zh {
		switch step {
		case 0:
			return "设置一个趁手的全局快捷键，随时呼出命令面板。"
		case 1:
			return "允许 Wincast 将内容无缝粘回你正在使用的窗口。"
		case 2:
			return "可将 Raycast 设置与片段快速带入 Wincast。"
		default:
			return "现在可以按下快捷键体验全新的桌面效率工作流。"
		}
	}
	switch step {
	case 0:
		return "Choose a global shortcut to summon the launcher from anywhere."
	case 1:
		return "Let Wincast paste clips and snippets back into your previous app."
	case 2:
		return "Bring over your settings and snippets in one step."
	default:
		return "Wincast is ready. Press your hotkey anytime to get started."
	}
}
