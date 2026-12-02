package app

import (
	domainai "github.com/YYHCOPPOLO/wincast/go/internal/domain/ai"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/components"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/editors"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

func (c *controller) aiSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	// Card 1: Basics & Default Model.
	components.SettingsCard(ctx, tokens, c.text("基础与默认模型", "Basics & Default Model"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("启用 AI 功能", "Enable AI"),
			Subtitle: c.text("默认关闭；开启后可使用 Quick AI 对话、历史与快捷操作", "Off by default; enables Quick AI chat, history, and Quick Actions"),
			Icon:     icons.Glyph("sparkles"),
			IconTint: tokens.Brand,
		}, func() {
			enabled := c.aiEnabled
			ui.Switch(ctx, &enabled).Label(c.text("启用 AI", "Enable AI"))
			if enabled != c.aiEnabled {
				c.setAIEnabled(enabled)
			}
		})
		if c.aiConfigError != "" {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceSM, 16).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
				ui.Icon(ctx, icons.Glyph("alert-triangle")).Size(14, 14).TextColor(tokens.Destructive)
				ui.Text(ctx, c.aiConfigError).FontSize(theme.TrailingFont).TextColor(tokens.Destructive).Grow(1)
			})
		}
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("默认模型", "Default model"),
			Subtitle: c.text("新建对话与 Quick AI 默认调用的模型", "Model used for new chats and Quick AI"),
			Disabled: !c.aiEnabled,
		}, func() {
			ui.MenuButton(ctx, c.aiModelLabel(), func(m *ui.Menu) {
				choices := c.aiModelChoices()
				if len(choices) == 0 {
					m.Item(c.text("请先在下方添加 API 连接…", "Add an API connection below…")).Disabled(true)
					return
				}
				for _, choice := range choices {
					selection := choice
					if m.Item(c.aiModelChoiceLabel(selection)).
						Checked(sameAISelection(c.aiDefaultModel, &selection)).Chosen() {
						c.setAIDefaultModel(&selection)
					}
				}
			})
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("联网搜索", "Web search"),
			Subtitle: c.text("使用 OpenRouter 连接时自动附带 web 搜索插件", "Enable the OpenRouter web search plugin when available"),
			Disabled: !c.aiEnabled,
		}, func() {
			enabled := c.aiWebSearch
			ui.Switch(ctx, &enabled).Label(c.text("联网搜索", "Web search"))
			if enabled != c.aiWebSearch {
				c.setAIWebSearch(enabled)
			}
		})
	})

	if !c.aiEnabled {
		return
	}

	// Card 2: API Connections management.
	components.SettingsCard(ctx, tokens, c.text("API 连接管理", "API Connections"), func() {
		if len(c.aiConnections) == 0 && c.aiConnEditing < 0 {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceXL, 16).Children(func() {
				ui.Text(ctx, c.text("尚未配置 API 连接。支持 OpenAI、Anthropic、Google Gemini、OpenRouter 及任意 OpenAI 兼容服务。",
					"No API connections configured yet. Supports OpenAI, Anthropic, Gemini, OpenRouter, and compatible endpoints.")).
					FontSize(theme.TrailingFont).TextColor(tokens.TextSecondary)
			})
		}
		for index, connection := range c.aiConnections {
			idx, conn := index, connection
			hasKey := c.aiConnectionKeySaved(idx)
			dotColor := tokens.Amber
			keyState := c.text("未配置密钥", "No API key")
			if hasKey {
				dotColor = tokens.Success
				keyState = c.text("密钥已保存", "Key saved")
			}
			row := ui.Row(ctx).FillWidth().Padding(theme.SpaceXL, 16).Gap(theme.SpaceLG).AlignItems(ui.Center)
			bg := ui.Transparent
			if row.Hovered() {
				bg = tokens.RowHover
			}
			row.Background(row.AnimateColor("ai-conn", bg, theme.HoverAnim())).Children(func() {
				ui.Box(ctx).Size(theme.ColorDot, theme.ColorDot).Radius(theme.ColorDot / 2).Background(dotColor)
				ui.Column(ctx).Grow(1).Gap(2).Children(func() {
					ui.Row(ctx).Gap(theme.SpaceSM).AlignItems(ui.Center).Children(func() {
						ui.Text(ctx, conn.Title()).FontSize(theme.RowFont).FontWeight(600).TextColor(tokens.Text).SingleLine()
						ui.Row(ctx).Padding(1, theme.SpaceSM).Radius(theme.KeyCapRadius).Background(tokens.ControlSurface).Children(func() {
							ui.Text(ctx, c.aiConnectionModel(conn)).Font(theme.MonospaceFont).FontSize(theme.KeyCapFont).
								TextColor(tokens.TextSecondary).SingleLine()
						})
					})
					ui.Text(ctx, conn.BaseURL+" · "+keyState).FontSize(theme.CaptionFont).
						TextColor(tokens.TextTertiary).SingleLine()
				})
				editTip := c.text("编辑连接", "Edit connection")
				if components.BarButton(ctx, tokens, components.BarButtonOptions{
					Chrome:  components.BarButtonRounded,
					Compact: true,
					Tooltip: editTip,
					Label:   editTip,
				}, func() {
					ui.Icon(ctx, icons.Glyph("edit")).Size(13, 13).TextColor(tokens.TextSecondary)
				}).Clicked() {
					c.editAIConnection(idx)
				}
				delTip := c.text("移除连接", "Remove connection")
				if components.BarButton(ctx, tokens, components.BarButtonOptions{
					Chrome:  components.BarButtonRounded,
					Compact: true,
					Tooltip: delTip,
					Label:   delTip,
				}, func() {
					ui.Icon(ctx, icons.Glyph("trash")).Size(13, 13).TextColor(tokens.Destructive)
				}).Clicked() {
					c.removeAIConnection(idx)
				}
			})
		}

		if c.aiConnEditing < 0 {
			ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Gap(theme.SpaceLG).AlignItems(ui.Center).Children(func() {
				if ui.PrimaryButton(ctx, c.text("添加 API 连接…", "Add API Connection…")).Clicked() {
					c.startNewAIConnection()
				}
				ui.Text(ctx, c.text("API 密钥通过 Windows DPAPI 加密存储在本地，永不进入备份", "Keys are encrypted locally via Windows DPAPI and excluded from backups")).
					FontSize(theme.CaptionFont).TextColor(tokens.TextTertiary).Grow(1)
			})
		}
	})

	// Dedicated form card when creating or editing a connection.
	if c.aiConnEditing >= 0 {
		title := c.text("新建 API 连接", "New API Connection")
		if c.aiConnEditing < len(c.aiConnections) {
			title = c.text("编辑 API 连接", "Edit API Connection")
		}
		components.SettingsCard(ctx, tokens, title, func() {
			components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
				Title:    c.text("服务商", "Provider"),
				Subtitle: c.text("选择兼容的 API 协议类型", "Select the provider API protocol"),
			}, func() {
				ui.MenuButton(ctx, c.aiConnDraftProvider.Title(), func(m *ui.Menu) {
					for _, provider := range domainai.Providers {
						if m.Item(provider.Title()).Checked(c.aiConnDraftProvider == provider).Chosen() {
							c.setAIConnectionProvider(provider)
						}
					}
				})
			})
			components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
				Title:    c.text("服务地址 (Base URL)", "Base URL"),
				Subtitle: c.text("需使用 HTTPS（本机 localhost 允许 HTTP）", "HTTPS required; localhost loopback may use HTTP"),
			}, func() {
				ui.TextInput(ctx, &c.aiConnDraftURL).Width(280).Label(c.text("服务地址", "Base URL"))
			})
			components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
				Title:    c.text("模型标识", "Model ID"),
				Subtitle: c.text("例如 gpt-4.1-mini、claude-sonnet-4-5", "For example gpt-4.1-mini or claude-sonnet-4-5"),
			}, func() {
				ui.TextInput(ctx, &c.aiConnDraftModel).Width(280).Label(c.text("模型", "Model"))
			})
			components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
				Title:    c.text("API 密钥", "API Key"),
				Subtitle: c.text("编辑时留空将保留已保存的密钥", "Leave empty while editing to keep the saved key"),
			}, func() {
				ui.TextInput(ctx, &c.aiConnDraftKey).Width(280).Password().Label(c.text("API 密钥", "API key"))
			})
			if c.aiConnDraftErr != "" {
				ui.Row(ctx).FillWidth().Padding(theme.SpaceSM, 16).Children(func() {
					ui.Text(ctx, c.aiConnDraftErr).FontSize(theme.TrailingFont).TextColor(tokens.Destructive)
				})
			}
			ui.Row(ctx).FillWidth().Padding(theme.SpaceMD, 16).Gap(theme.SpaceMD).Justify(ui.End).Children(func() {
				if ui.Button(ctx, c.text("取消", "Cancel")).Clicked() {
					c.cancelAIConnectionEdit()
				}
				if ui.PrimaryButton(ctx, c.text("保存连接", "Save Connection")).Clicked() {
					c.saveAIConnection()
				}
			})
		})
	}

	// Card 3: Prompt & Chat Behavior.
	components.SettingsCard(ctx, tokens, c.text("提示词与行为", "Prompt & Behavior"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("内置系统提示", "Built-in system prompt"),
			Subtitle: c.text("发送简洁的 Wincast 默认系统提示以优化回答格式", "Include the concise built-in Wincast system prompt"),
		}, func() {
			enabled := c.aiSystemPromptEnabled
			ui.Switch(ctx, &enabled).Label(c.text("系统提示", "System prompt"))
			if enabled != c.aiSystemPromptEnabled {
				c.setAISystemPromptEnabled(enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("自定义附加提示", "Custom prompt"),
			Subtitle: c.text("附加在系统提示之后，用于设定回答风格或语言", "Appended to the system prompt for tone or preferences"),
		}, func() {
			ui.TextInput(ctx, &c.aiSystemPromptDraft).Width(220).Label(c.text("提示文本", "Prompt text"))
			if ui.Button(ctx, c.text("应用", "Apply")).Clicked() {
				c.applyAISystemPrompt(c.aiSystemPromptDraft)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("打开时进入", "When opening AI"),
			Subtitle: c.text("选择重新呼出 AI 时继续上次对话或开启新对话", "Resume the recent chat or start fresh"),
		}, func() {
			ui.MenuButton(ctx, c.aiOpensToLabel(), func(m *ui.Menu) {
				for _, value := range []int64{0, 1} {
					if m.Item(c.aiOpensToChoiceLabel(value)).Checked(c.aiOpensTo == value).Chosen() {
						c.setAIOpensTo(value)
					}
				}
			})
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("对话历史保留", "History retention"),
			Subtitle: c.text("自动清理超过选定天数的本地对话记录", "Automatically expire saved local conversations"),
		}, func() {
			ui.MenuButton(ctx, c.aiRetentionLabel(), func(m *ui.Menu) {
				for _, days := range aiRetentionPresets {
					if m.Item(c.aiRetentionChoiceLabel(days)).Checked(c.aiRetention == days).Chosen() {
						c.setAIRetention(days)
					}
				}
			})
		})
	})

	c.builtinCommandsCard(ctx, tokens, "command:ai-chat")
}

func (c *controller) quickActionsSettingsPage(ctx *ui.Context, tokens theme.Tokens, zh bool) {
	components.SettingsCard(ctx, tokens, c.text("快捷操作设置", "Quick Actions"), func() {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("启用 AI 快捷操作", "Enable Quick Actions"),
			Subtitle: c.text("针对其他应用中选中的文本一键执行润色、翻译、改写或摘要", "Run AI grammar, rewrite, translate, and summarize on selected text"),
			Icon:     icons.Glyph("wand"),
			IconTint: tokens.Brand,
		}, func() {
			enabled := c.quickActionsEnabled
			ui.Switch(ctx, &enabled).Label(c.text("启用", "Enable"))
			if enabled != c.quickActionsEnabled {
				c.setQuickActionsEnabled(enabled)
			}
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("目标翻译语言", "Translate to"),
			Subtitle: c.text("执行“翻译选中文本”时的默认输出语言", "Default output language for the Translate Quick Action"),
			Disabled: !c.quickActionsEnabled,
		}, func() {
			ui.MenuButton(ctx, c.quickActionLanguageLabel(), func(m *ui.Menu) {
				for _, language := range quickActionLanguages {
					if m.Item(c.quickActionLanguageChoiceLabel(language)).
						Checked(c.quickActionLanguage == language).Chosen() {
						c.setQuickActionLanguage(language)
					}
				}
			})
		})
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    c.text("专用模型", "Model"),
			Subtitle: c.text("可单独指定更轻快的模型，默认跟随 AI 主模型", "Optional dedicated model override; defaults to AI default model"),
			Disabled: !c.quickActionsEnabled,
		}, func() {
			ui.MenuButton(ctx, c.quickActionModelLabel(), func(m *ui.Menu) {
				if m.Item(c.text("使用默认模型", "Use default model")).
					Checked(c.quickActionModel == nil).Chosen() {
					c.setQuickActionModel(nil)
				}
				m.Separator()
				for _, choice := range c.aiModelChoices() {
					selection := choice
					if m.Item(c.aiModelChoiceLabel(selection)).
						Checked(sameAISelection(c.quickActionModel, &selection)).Chosen() {
						c.setQuickActionModel(&selection)
					}
				}
			})
		})
	})
}

func (c *controller) renderWorkflowForm(ctx *ui.Context, tokens theme.Tokens) {
	if c.formModel == nil || !c.formModel.Open {
		return
	}
	editors.Render(ctx, tokens, c.formModel, c.language == "zh", editors.Callbacks{
		Save:   c.saveWorkflowForm,
		Cancel: c.cancelWorkflowForm,
		Delete: c.deleteWorkflowForm,
		SetRecording: func(recording bool) {
			c.formModel.Recording = recording
			c.formModel.Error = ""
			c.settings.Update(func() {})
		},
		Captured: func(accelerator string) {
			c.formModel.Hotkey = accelerator
			c.formModel.Recording = false
			c.formModel.Dirty = true
			c.settings.Update(func() {})
		},
	})
}
