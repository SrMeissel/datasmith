package main

import (
    "fmt"
    "strings"
    "bytes"
    "encoding/json"
    "io"
    "net/http"
    "os"
    "database/sql"
)

import "github.com/charmbracelet/lipgloss"
import "github.com/charmbracelet/glamour"
import "github.com/charmbracelet/bubbles/viewport"
import "github.com/charmbracelet/bubbles/textinput"
import "github.com/charmbracelet/bubbletea"

//====================================custom bubbletea messages===============

type streamStartMsg struct {
    reader io.ReadCloser
    decoder *json.Decoder
    err error
}

type streamNextMsg struct {
    content string
    done bool
    reader io.ReadCloser
    decoder *json.Decoder
}

//============================================================================

type Message struct {
    Role string `json:"role"`
    Content string `json:"content"`
}

type chatModel struct {
    messages []Message
    db *sql.DB
    currentChat int

    input textinput.Model
    chatBox viewport.Model

    width int 
    height int

    styles Styles
}

func newChatModel(db *sql.DB, chatID int, styles Styles) chatModel {
    messages := loadChat(db, chatID)

    ti := textinput.New()
    ti.Placeholder = "Start Typing..."
    ti.Focus()
    ti.CharLimit = 500

    vp := viewport.New(0, 0)
    vp.Style = styles.ChatBoxStyle

    return chatModel{
    messages: messages,
    db: db,
    currentChat: chatID,
    input: ti,
    chatBox: vp,
    styles: styles,
    }
}

func (m chatModel) resize(width int, height int) {
	m.input.Width = width - 4
	m.chatBox.Width = width

	inputHeight := lipgloss.Height(m.styles.InputStyle.Render(m.input.View()))
	m.chatBox.Height = height - inputHeight// - 1
	
	m.chatBox.SetContent(constructChat(m, m.width)) 
}

func (m chatModel) Update(msg tea.Msg) (chatModel, tea.Cmd) {
    var cmds []tea.Cmd

    switch msg := msg.(type) {

    case tea.KeyMsg:
	switch msg.Type {
	
	case tea.KeyEnter:
	    if m.input.Value() != "" {
		message := Message{Role: "user", Content: m.input.Value() }
		m.messages = append(m.messages, message)
		m.input.Reset()

		saveMessage(m.db, m.currentChat, message)
		m.chatBox.SetContent(constructChat(m, m.width))
		m.chatBox.GotoBottom()
		//cmds = append(cmds, fetchAIResponse(m.messages))
		cmds = append(cmds, startOllamaStream(m.messages))
	    }	

	}
    case streamStartMsg:
	if msg.err != nil {
	    errorText := fmt.Sprintf("Error connecting to ollama: %v", msg.err)
	    m.messages = append(m.messages, Message{Role: "assistant", Content: errorText})
	    m.chatBox.SetContent(constructChat(m, m.width))
	    break
	}
	m.messages = append(m.messages, Message{Role:"assistant", Content: ""})
	cmds = append(cmds, readNextChunk(msg.reader, msg.decoder))

    case streamNextMsg:
	if msg.done{
	    saveMessage(m.db, m.currentChat, m.messages[len(m.messages) - 1])
	    break
	}

	lastIdx := len(m.messages) -1
	m.messages[lastIdx].Content += msg.content

	m.chatBox.SetContent(constructChat(m, m.width))
	m.chatBox.GotoBottom()

	cmds = append(cmds, readNextChunk(msg.reader, msg.decoder))
    }

    //===========================================bubble update==========================================
    var ipcmd, vpcmd tea.Cmd
    m.input, ipcmd = m.input.Update(msg)
    m.chatBox, vpcmd = m.chatBox.Update(msg)
    cmds = append(cmds,ipcmd, vpcmd)

    return m, tea.Batch(cmds...)
}

func (m chatModel) render() string {
    if m.width == 0 || m.height == 0 {
	return "wait."
    }

    inputView := m.styles.InputStyle.Render(m.input.View())

    return m.styles.AppStyle.Render(lipgloss.JoinVertical(lipgloss.Left, m.chatBox.View(), inputView))
}

//=================================================================================================

func startOllamaStream(messages []Message) tea.Cmd {
    return func() tea.Msg {
	reqBody, _ := json.Marshal(map[string]any{
	    "model": "flint",
	    "messages": messages,
	})

	API := os.Getenv("API")
	if API == "" {
	    API = "http://ollama:11434/api/chat"
	}

	resp, err := http.Post(API, "application/json", bytes.NewReader(reqBody))
	if err != nil {
	    return streamStartMsg{err: err}
	}
	return streamStartMsg{ reader: resp.Body, decoder: json.NewDecoder(resp.Body) }
    }
}

func readNextChunk(reader io.ReadCloser, decoder *json.Decoder) tea.Cmd {
    return func() tea.Msg {
	var chunk struct {
	    Message Message `json:"message"`
	    Done bool `json:"done"`
	}
	err := decoder.Decode(&chunk)
	if err != nil || chunk.Done {
	    reader.Close()
	    return streamNextMsg{done: true}
	}

	return streamNextMsg{
	    content: chunk.Message.Content,
	    reader: reader,
	    decoder: decoder,
	}
    }
}

//=============================================================================================================

func constructChat(m chatModel, width int) string {
    userStyle := m.styles.UserTextStyle.Width(width)
    //responseStyle := m.styles.ResponseTextStyle.Width(width)

    renderer, _ := glamour.NewTermRenderer(
        glamour.WithStylesFromJSONBytes([]byte(MarkdownTheme)),
        glamour.WithWordWrap(width),
    )

    var chatBuilder strings.Builder
    for _, msg := range m.messages {
	if msg.Role == "user" {
	    message := "user:\n" + msg.Content
	    chatBuilder.WriteString(userStyle.Render(message))
	    chatBuilder.WriteString("\n\n")
	} else {
	    message := "AI:\n" + msg.Content
	    mdContent, err := renderer.Render(message)
            if err != nil {
                mdContent = message
            }
	    chatBuilder.WriteString(mdContent)
	    chatBuilder.WriteString("\n\n")
	}
    }
    return chatBuilder.String()
}

