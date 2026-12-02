package app

import (
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/YYHCOPPOLO/wincast/go/internal/diagnostics"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/components"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/icons"
	"github.com/YYHCOPPOLO/wincast/go/internal/ui/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (c *controller) openDiagnostics() {
	if c.closing {
		return
	}
	c.refreshDiagnostics()
	if c.diagnostic == nil {
		c.diagnostic = c.newMaterialWindow(mygo.WindowOptions{
			Title: "Wincast — Diagnostics", Width: 760, Height: 640,
			Hidden: true, Content: ui.View(c.diagnosticsView),
		})
		// A diagnostic window has no unsaved user document. Closing releases
		// its native surface/GPU resources; only the launcher stays resident.
		c.diagnostic.OnClosed(func() { c.diagnostic = nil })
	}
	showWindow(c.diagnostic)
}

func (c *controller) refreshDiagnostics() {
	snapshot, err := diagnostics.ReadProcess()
	if err != nil {
		log.Printf("process diagnostics failed: %v", err)
		return
	}
	if !c.snapshot.At.IsZero() {
		elapsed := snapshot.At.Sub(c.snapshot.At)
		if elapsed > 0 {
			c.cpuPercent = float64(snapshot.CPU-c.snapshot.CPU) / float64(elapsed) * 100
			c.cpuMeasured = true
		}
	}
	c.snapshot = snapshot
	if exe, err := os.Executable(); err == nil {
		if info, err := os.Stat(exe); err == nil {
			c.exeBytes = info.Size()
		}
	}
	log.Printf("process ws_bytes=%d private_bytes=%d heap_bytes=%d handles=%d goroutines=%d cpu_total_ms=%d", snapshot.WorkingSet, snapshot.PrivateBytes, snapshot.HeapBytes, snapshot.Handles, snapshot.Goroutines, snapshot.CPU.Milliseconds())
}

func (c *controller) diagnosticsView(ctx *ui.Context) {
	tokens := theme.ForContext(ctx)
	ctx.SetTheme(tokens.Theme())
	defer ctx.Root().Background(tokens.PageBackground(ctx.Vibrancy()))

	kvRow := func(label, value string) {
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title: label,
		}, func() {
			ui.Text(ctx, value).Font(theme.MonospaceFont).FontSize(theme.TrailingFont).
				TextColor(tokens.TextSecondary).TextAlign(ui.End).Selectable()
		})
	}
	pathRow := func(label, path string) {
		p := path
		components.SettingsRow(ctx, tokens, components.SettingsRowOptions{
			Title:    label,
			Subtitle: p,
		}, func() {
			copyTip := c.view.Text("复制路径", "Copy path")
			if components.BarButton(ctx, tokens, components.BarButtonOptions{
				Chrome:  components.BarButtonRounded,
				Compact: true,
				Tooltip: copyTip,
				Label:   copyTip,
			}, func() {
				ui.Icon(ctx, icons.Glyph("copy")).Size(13, 13).TextColor(tokens.TextSecondary)
			}).Clicked() {
				c.copyText(p, false)
			}
			openTip := c.view.Text("打开目录", "Open folder")
			if components.BarButton(ctx, tokens, components.BarButtonOptions{
				Chrome:  components.BarButtonRounded,
				Compact: true,
				Tooltip: openTip,
				Label:   openTip,
			}, func() {
				ui.Icon(ctx, icons.Glyph("folder")).Size(13, 13).TextColor(tokens.TextSecondary)
			}).Clicked() {
				_ = mygo.Shell.OpenPath(p)
			}
		})
	}

	ui.Column(ctx).Fill().Children(func() {
		ui.Row(ctx).Padding(18, 24).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
			ui.Column(ctx).Grow(1).Gap(2).Children(func() {
				ui.Text(ctx, c.view.Text("Wincast 诊断", "Wincast Diagnostics")).
					FontSize(theme.PageTitleFont).FontWeight(600).TextColor(tokens.Text).Role(ui.RoleHeading)
				ui.Text(ctx, c.view.Text("运行时状态、进程资源占用与本地存储路径", "Runtime health, process metrics, and local data paths")).
					FontSize(theme.PageSubtitleFont).TextColor(tokens.TextSecondary)
			})
			if ui.Button(ctx, c.view.Text("打开命令面板", "Open Palette")).Clicked() {
				c.show()
			}
			if ui.PrimaryButton(ctx, c.view.Text("刷新采样", "Refresh")).Clicked() {
				c.refreshDiagnostics()
			}
		})
		components.Hairline(ctx, tokens)

		ui.Scroll(ctx).Grow(1).Children(func() {
			ui.Column(ctx).FillWidth().Padding(20, 24).Gap(16).Selectable().Children(func() {
				components.SettingsCard(ctx, tokens, c.view.Text("运行环境", "Runtime Environment"), func() {
					kvRow(c.view.Text("版本与平台", "Versions"), fmt.Sprintf("%s · MyGo %s · %s/%s", runtime.Version(), mygo.Version, runtime.GOOS, runtime.GOARCH))
					kvRow(c.view.Text("最近采样时间", "Sampled at"), c.snapshot.At.Format("2006-01-02 15:04:05"))
					kvRow(c.view.Text("可执行文件大小", "Executable size"), fmt.Sprintf("%.2f MiB (%d bytes)", float64(c.exeBytes)/(1024*1024), c.exeBytes))
				})

				components.SettingsCard(ctx, tokens, c.view.Text("进程资源", "Process Resources"), func() {
					cpu := c.view.Text("尚无区间采样", "Not sampled yet")
					if c.cpuMeasured {
						cpu = fmt.Sprintf("%.3f%% (1 core)", c.cpuPercent)
					}
					kvRow(c.view.Text("工作集 / 私有内存", "Working Set / Private"), fmt.Sprintf("%s / %s", diagnostics.MiB(c.snapshot.WorkingSet), diagnostics.MiB(c.snapshot.PrivateBytes)))
					kvRow(c.view.Text("Go 堆内存", "Go Heap"), diagnostics.MiB(c.snapshot.HeapBytes))
					kvRow(c.view.Text("句柄 / Goroutines", "Handles / Goroutines"), fmt.Sprintf("%d / %d", c.snapshot.Handles, c.snapshot.Goroutines))
					kvRow("CPU", cpu)
				})

				if len(c.displaySummary) > 0 {
					components.SettingsCard(ctx, tokens, c.view.Text("显示器配置", "Displays"), func() {
						for idx, display := range c.displaySummary {
							kvRow(fmt.Sprintf(c.view.Text("显示器 %d", "Display %d"), idx+1), display)
						}
					})
				}

				components.SettingsCard(ctx, tokens, c.view.Text("索引与词典", "Index & Dictionary"), func() {
					kvRow(c.view.Text("应用程序索引", "Application index"), fmt.Sprintf("%s · %d apps", c.storeStatus, c.catalogInfo.Count))
					kvRow(c.view.Text("词典状态", "Dictionary"), c.dictionaryStatus)
					lookup := c.view.Text("尚无查询", "No lookup yet")
					if c.lookupCount > 0 {
						lookup = fmt.Sprintf("%d µs · canceled %d", c.lookupElapsed.Microseconds(), c.lookupCanceled)
					}
					kvRow(c.view.Text("词典最近耗时", "Last lookup"), lookup)
				})

				components.SettingsCard(ctx, tokens, c.view.Text("本地目录", "Local Paths"), func() {
					pathRow(c.view.Text("设置目录", "Settings folder"), c.profile.settings)
					pathRow(c.view.Text("缓存目录", "Cache folder"), c.profile.cache)
					pathRow(c.view.Text("日志目录", "Logs folder"), c.profile.logs)
				})
			})
		})

		components.Hairline(ctx, tokens)
		ui.Row(ctx).Padding(12, 24).Gap(theme.SpaceMD).AlignItems(ui.Center).Children(func() {
			components.KeyCapShortcut(ctx, tokens, c.hotkey, components.KeyCapFilled, components.KeyCapCompact)
			ui.Text(ctx, c.view.Text("呼出命令面板", "Summon palette")).FontSize(theme.CaptionFont).TextColor(tokens.TextTertiary)
			ui.Spacer(ctx).Grow(1)
			quitBtn := components.ModalActionButton(ctx, tokens, components.DialogAction{
				Label: c.view.Text("退出 Wincast", "Quit Wincast"),
				Role:  components.DialogRoleDestructive,
			}, false)
			if quitBtn.Clicked() {
				mygo.App.Quit()
			}
		})
	})
}
