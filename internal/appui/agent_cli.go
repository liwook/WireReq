package appui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/liwook/WireReq/internal/cli"
	"github.com/liwook/WireReq/locales"
)

const agentRuleFileName = "wirereq-agent.md"

var agentCommands = []shortcutRow{
	{"list", locales.Msg0506()},
	{"get <id>", locales.Msg0507()},
	{"schema <id>", locales.Msg0508()},
	{"send <id>", locales.Msg0509()},
	{"help", locales.Msg0510()},
}

var (
	agentHeroStyle = s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Padding(10, 14), s.Radius(10),
		s.Background(accentTint), s.BorderWidth(1), s.BorderColor(accentStrong.Alpha(0.3)),
	)
	agentHeroTextStyle = s.Of(s.FontSize(12), s.TextColor(s.Palette.Text))
	agentStepStyle     = s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Padding(10, 12), s.Radius(10), s.Gap(6),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	agentCommandRowStyle = s.Of(
		s.Width(s.Fill), s.Padding(3, 8), s.Align(s.Center), s.Gap(12),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	agentStepBadgeStyle = s.Of(
		s.Width(20), s.Height(20), s.Radius(10), s.Align(s.Center), s.Justify(s.Center),
		s.Background(accentTint), s.NoShrink(true),
	)
	agentStepBadgeTextStyle = s.Of(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(accentStrong))
	agentPathStyle          = s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Padding(8, 10), s.Radius(radiusSm),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Font("monospace"), fontSize(fontSizeSmall), s.LineHeight(1.4),
	)
	agentNoteStyle = s.Of(
		s.Width(s.Fill), s.MinWidth(0), s.Padding(8, 10), s.Radius(8), s.Gap(4),
		s.Background(s.Palette.Surface),
	)
)

func (a *App) agentStepHeader(step string, title func() string, actions func()) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Box().Style(agentStepBadgeStyle).Children(func() {
			ui.Text(step).Style(agentStepBadgeTextStyle)
		})
		ui.Text(title).Style(settingsRowTitleStyle)
		ui.Spacer()
		if actions != nil {
			ui.Box().Style(settingsControlStyle).Children(actions)
		}
	})
}

func (a *App) settingsAgentPage() {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
		ui.Column().Style(agentHeroStyle).Children(func() {
			ui.Text(locales.Msg0491()).Style(agentHeroTextStyle)
		})

		ui.Column().Style(agentStepStyle).Children(func() {
			a.agentStepHeader("1", locales.Msg0492, func() {
				ui.Button(locales.Msg0493()).OnClick(func() {
					a.copyAgentText(a.executable)
				}).Style(settingsCompactButtonStyle)
			})
			ui.Text(a.executable).Style(agentPathStyle).Selectable()
		})

		ui.Column().Style(agentStepStyle).Children(func() {
			a.agentStepHeader("2", locales.Msg0505, func() {
				ui.Button(locales.Msg0495()).OnClick(func() {
					a.copyAgentText(cli.AgentRule(a.executable))
				}).Style(settingsCompactButtonStyle)
				ui.Button(locales.Msg0496()).OnClick(func() {
					a.saveAgentText(agentRuleFileName, cli.AgentRule(a.executable), locales.Msg0502())
				}).Style(settingsCompactButtonStyle)
			})
			ui.Text(locales.Msg0494()).Style(settingsHintStyle)
		})

		ui.Text(locales.Msg0498()).Style(fieldLabelStyle)
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0)).Children(func() {
			for _, row := range agentCommands {
				r := row
				ui.Row().Style(agentCommandRowStyle).Children(func() {
					ui.Text(r.keys).Style(shortcutKeyStyle)
					ui.Text(r.action).Style(s.Grow(1), s.MinWidth(0), fontSize(12))
				})
			}
		})

		ui.Column().Style(agentNoteStyle).Children(func() {
			ui.Text(locales.Msg0499()).Style(settingsHintStyle)
			ui.Text(locales.Msg0500()).Style(settingsHintStyle)
		})
	})
}

func (a *App) copyAgentText(text string) {
	if err := a.writeClipboard(text); err != nil {
		a.notice.Set(locales.Msg0043() + err.Error())
		return
	}
	a.notice.Set(locales.Msg0501())
}

func (a *App) saveAgentText(name, text, successPrefix string) {
	if a.saveFile == nil {
		a.notice.Set(locales.Msg0045())
		return
	}
	c := ui.Current()
	data := []byte(text)
	go func() {
		path, err := a.saveFile(name, data)
		c.Post(func() {
			switch {
			case err != nil:
				a.logger.Error("save agent file failed", "name", name, "err", err)
				a.notice.Set(locales.Msg0046() + err.Error())
			case path != "":
				a.notice.Set(successPrefix + path)
			}
		})
	}()
}
