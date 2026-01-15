package screens

import (
	tea "github.com/charmbracelet/bubbletea"
	gss "github.com/charmbracelet/lipgloss"
	"github.com/moneronodo/sshui/internal/base"
)

var settings *Settings = &Settings{}

var (
	inPeerButton    *ScreenButton
	outPeerButton   *ScreenButton
	upSpeedButton   *ScreenButton
	downSpeedButton *ScreenButton
	rpcUserButton   *ScreenButton
	rpcPassButton   *ScreenButton

	boogToggle          *ScreenToggle
	dnsToggle           *ScreenToggle
	guixmrToggle        *ScreenToggle
	settingsDataPane    *ScreenPane
	settingsPrivacyPane *ScreenPane
	settingsBanlistPane *ScreenPane

	privateRPCToggle *ScreenToggle
)

type Settings struct {
	init    bool
	items   []ScreenItem
	current int
}

func NewSettings() *Settings {
	return settings
}

func newBanlistToggle(label, val string) *ScreenToggle {
	toggle := NewScreenToggle(label, gss.Color(base.CGreen),
		func(sb *ScreenToggle, toggled bool) tea.Cmd {
			base.SetBanlistConfig(val, toggled)
			return base.SaveConfigFile
		})
	toggle.toggled, _ = base.GetVal("banlists", val).(bool)
	return toggle
}

func (s *Settings) Init() tea.Msg {
	inPeerButton = newInputIntBtn("Incoming Peers", "in_peers")
	outPeerButton = newInputIntBtn("Outgoing Peers", "out_peers")
	upSpeedButton = newInputIntBtn("Upload Speed (kB/s)", "limit_rate_up")
	downSpeedButton = newInputIntBtn("Download Speed (kB/s)", "limit_rate_down")

	privateRPCToggle = newToggle("RPC Authentication", "rpc_enabled")
	rpcUserButton = newInputStrBtn("RPC Username", "rpcu", false)
	rpcPassButton = newInputStrBtn("RPC Password", "rpcp", true)

	boogToggle = newBanlistToggle("Boog900", "boog900")
	dnsToggle = newBanlistToggle("DNS", "dns")
	guixmrToggle = newBanlistToggle("gui.xmr.pm", "gui-xmr-pm")

	settingsDataPane = NewScreenPane(
		"Bandwidth",
		gss.Color(base.SData),
		inPeerButton,
		outPeerButton,
		upSpeedButton,
		downSpeedButton,
	)
	settingsBanlistPane = NewScreenPane(
		"Banlists",
		gss.Color(base.SData),
		boogToggle,
		dnsToggle,
		guixmrToggle,
	)
	settingsPrivacyPane = NewScreenPane(
		"Privacy",
		gss.Color(base.SData),
		privateRPCToggle,
		NewScreenHr(20, gss.Color(base.SHorRule)),
		rpcUserButton,
		rpcPassButton,
	)
	s.items = append(s.items, settingsDataPane, settingsPrivacyPane, settingsBanlistPane)
	s.init = true
	return nil
}

func (s *Settings) Update(msg tea.Msg, m tea.Model) tea.Cmd {
	return nil
}

func (s *Settings) View() {
	if !s.init {
		return
	}

}

func (s *Settings) Label() string {
	return "Settings"
}

func (s *Settings) Items() []ScreenItem {
	return s.items
}

func (s *Settings) Current() *int {
	return &s.current
}

func (s *Settings) Next() tea.Msg {
	return UpdateFocus(s, 1)
}

func (s *Settings) Prev() tea.Msg {
	return UpdateFocus(s, -1)
}

func (s *Settings) Interact(m tea.Model) tea.Cmd {
	return s.items[s.current].Interact(m)
}

func (s *Settings) PosVertical() gss.Position {
	return gss.Position(0.8)
}

func (s *Settings) PosHorizontal() gss.Position {
	return gss.Center
}

func (s *Settings) ItemWidth() int {
	return 4
}

func (s *Settings) Vertical() bool {
	return false
}
