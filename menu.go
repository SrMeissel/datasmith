package main

import (
	"database/sql"
	"fmt"
	"strings"

	"charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type newChatMsg struct {}
type openChatMsg struct {
    chatID int
}
type closeMenuMsg struct{}

type menuModel struct {
   db *sql.DB
   
   projectID int
   chats []Chat
   cursor int

    styles Styles
    width int
    height int 
}

func newMenuModel(db *sql.DB, projectID int, styles Styles) *menuModel {

    chats, err := listChats(db, projectID)
    if err != nil {
	//damn
    }

    return &menuModel{
	db: db,
	projectID: projectID,
	chats: chats,
	styles: styles,
    }
}

func (m menuModel) Update(msg tea.Msg) (menuModel, tea.Cmd) {
    var cmds []tea.Cmd
    var cmd tea.Cmd

    switch msg := msg.(type) {

    case tea.KeyPressMsg:
	switch msg.String() {
	
	case "up", "k":
	    if m.cursor > 0 {
		m.cursor--
	    }
	case "down", "j":
	    if m.cursor < len(m.chats) - 1 {
		m.cursor++
	    }
	case "enter":
	    if len(m.chats) > 0 {
		chatID := m.chats[m.cursor].ID
		cmd = func() tea.Msg {return openChatMsg{chatID: chatID}}
		cmds = append(cmds, cmd)
		cmd = func() tea.Msg {return closeMenuMsg{}}
		cmds = append(cmds, cmd)
	    }
	case "n":
	    cmd = func() tea.Msg {return newChatMsg{}}
	    cmds = append(cmds, cmd)
	}
    }
    return m, tea.Batch(cmds...)
}

func (m *menuModel) render(styles Styles) string {
    const dialogWidth = 54

    // Subtract 6: 2 for left/right borders + 4 for Padding(1, 2) in renderTitledBox
    normalStyle := styles.ChatBoxStyle.Width(dialogWidth - 6)
    selectedStyle := normalStyle.Foreground(lipgloss.Color("#FFFFFF"))
    var b strings.Builder
    if len(m.chats) == 0 {
	b.WriteString(normalStyle.Render("No chats found."))
    } else {
	for i, c := range m.chats {
	    line := fmt.Sprintf(" #%d  %s", c.ID, c.Name)
	    if i == m.cursor {
		b.WriteString(selectedStyle.Render("▸" + line))
	    } else {
		b.WriteString(normalStyle.Render(" " + line))
	    }
	    // Avoid a trailing newline so top/bottom padding stays symmetrical
	    if i < len(m.chats)-1 {
		b.WriteString("\n")
	    }
	}
    }

    title := styles.AppStyle.Render("SELECT CHAT")
    footer := styles.AppStyle.Render("↑/↓ nav • enter • n new • esc")

    return renderTitledBox(
	styles,
	title,
	footer,
	b.String(),
	dialogWidth,
	)
}
