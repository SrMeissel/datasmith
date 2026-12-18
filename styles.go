package main

import (
	"strings"

	"charm.land/lipgloss/v2"
)

var (
    BgColor   = lipgloss.Color("#111111")
    FgColor   = lipgloss.Color("#FFA000")

    MarkdownTheme = 
	`{
	"document": {
	    "color": "#FFA000",
	    "block_prefix": "\n",
	    "block_suffix": "\n",
	    "background_color": "#111111"
	},
	"block_quote": {
	    "color": "#FFA500",
	    "indent": 2,
	    "indent_token": "│ "
	},
	"paragraph": {
	    "color": "#FFA000"
	},
	"heading": {
	    "color": "#FFFFFF",
	    "background_color": "#FF8C00",
	    "bold": true,
	    "block_suffix": "\n"
	},
	"strong": {
	    "color": "#FF8C00",
	    "bold": true
	},
	"emph": {
	    "color": "#FFA500",
	    "italic": true
	},
	"code": {
	    "color": "#FFFFFF",
	    "background_color": "#8B4500"
	},
	"code_block": {
	    "color": "#FFD700",
	    "background_color": "#1e1e1e",
	    "margin": 2
	},
	"link": {
	    "color": "#FF8C00",
	    "underline": true
	},
	"list": {
	    "level_indent": 2
	},
	"item": {
	    "block_prefix": "• "
	}
	}`
)

type Styles struct {
    AppStyle lipgloss.Style

    BorderStyle lipgloss.Style

    InputStyle lipgloss.Style
    ChatBoxStyle lipgloss.Style

    UserTextStyle lipgloss.Style
    ResponseTextStyle lipgloss.Style
}

func BuildStyles() Styles {
    
    borderStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderBackground(BgColor).Background(BgColor).BorderForeground(FgColor).Padding(0, 1)

    return Styles{
	AppStyle: lipgloss.NewStyle().Background(BgColor).Foreground(FgColor),
	BorderStyle: borderStyle,
	InputStyle: lipgloss.NewStyle().Background(BgColor).Foreground(FgColor).Inherit(borderStyle),
	ChatBoxStyle: lipgloss.NewStyle().Background(BgColor).Foreground(FgColor),
	UserTextStyle: lipgloss.NewStyle().Align(lipgloss.Right),
	ResponseTextStyle: lipgloss.NewStyle().Align(lipgloss.Left),
    }
}

//assuming title, footer, and content are already rendered
func renderTitledBox(styles Styles, title, footer, content string, width int) string {

    border := lipgloss.NormalBorder()

    // 1. Wrap pre-rendered content with left/right borders only
    bodyStyle := styles.BorderStyle.
	Width(width - 2).
	Border(lipgloss.RoundedBorder(), false, true, false, true).
	Padding(1, 2)

    body := bodyStyle.Render(content)
    innerWidth := lipgloss.Width(body) - 2

    // 2. Top border: ┌─<title>─────────┐
    topPrefix := ""
    if title != "" {
	topPrefix = styles.AppStyle.Render(border.Top) + title
    }
    topFill := max(0, innerWidth-lipgloss.Width(topPrefix))
    topLine :=
	styles.AppStyle.Render(border.TopLeft) +
	topPrefix +
	styles.AppStyle.Render(strings.Repeat(border.Top, topFill) +
	border.TopRight)

    // 3. Bottom border: └─────────<footer >─┘
    bottomSuffix := ""
    if footer != "" {
	bottomSuffix = footer + styles.AppStyle.Render(border.Bottom)
    }
    bottomFill := max(0, innerWidth-lipgloss.Width(bottomSuffix))
    bottomLine := styles.AppStyle.Render(border.BottomLeft+strings.Repeat(border.Bottom, bottomFill)) +
	bottomSuffix +
	styles.AppStyle.Render(border.BottomRight)

	return lipgloss.JoinVertical(lipgloss.Left, topLine, body, bottomLine)
}
