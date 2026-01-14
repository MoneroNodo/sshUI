package base

import (
	gss "github.com/charmbracelet/lipgloss"
)

const (
	CBlack        = "0"
	CBrightBlack  = "8"
	CRed          = "1"
	CBrightRed    = "9"
	CGreen        = "2"
	CBrightGreen  = "10"
	CYellow       = "3"
	CBrightYellow = "11"
	CBlue         = "4"
	CBrightBlue   = "12"
	CPurple       = "5"
	CBrightPurple = "13"
	CAqua         = "6"
	CBrightAqua   = "14"
	CGray         = "7"
	CWhite        = "15"
)

const (
	SAddr = CGray // Monero addresses
	SUri = CBrightRed // generic URLs/URIs
	SBorderUnsel = CGray
	SBorderSel = CWhite
	STitle = CWhite
	SData = CGray
	SInputSel = CRed
	SInputUnsel = CGray
	SButton = CBrightRed
	SToggle = SButton
	SDisabled = CGray
	SDashboardLabels = CWhite
	SDashboardData = CGray
	SHorRule = CGray
)

type Styles struct {
	Border      gss.Color
	TabArea     gss.Style // tabs area
	Tabs        gss.Style // tab
	TabsHg      gss.Style // highlighted tab
	ContentArea gss.Style
	ContentItem gss.Style
	Label       gss.Style
}

func InitStyles(size, w, h, items float64) *Styles {
	var st = new(Styles)
	if w <= 0 {
		w = 1
	}
	if h <= 0 {
		h = 1
	}
	st.Border = gss.Color(SHorRule)
	st.Tabs = gss.NewStyle().Foreground(gss.Color(CWhite))
	st.TabsHg = gss.NewStyle().Foreground(gss.Color(CBlack)).Background(gss.Color(CGray))
	st.TabArea = gss.NewStyle().PaddingRight(2)
	st.ContentArea = gss.NewStyle().
		Padding(1).BorderStyle(gss.NormalBorder())
	st.ContentItem = gss.NewStyle().
		Padding(
			int((h/items)*size * 0.01),
			int((w/items)*size * 0.01),
		).
		Margin(
			int((h/items)*size * 0.008),
			int((w/items)*size * 0.008),
		).BorderStyle(gss.NormalBorder())
	st.Label = gss.NewStyle().Margin(1)
	return st
}
