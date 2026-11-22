package main

import (
    "context"
    "errors"
    "fmt"
    "strings"
    "bytes"
    "encoding/json"
    "io"
    "net/http"
    "net"
    "os"
    "os/signal"
    "time"
    "syscall"
    "database/sql"
)

// fails to autodetect terminal capablities, uses termenv to force to ANSI
import "github.com/muesli/termenv"

import "github.com/charmbracelet/lipgloss"
import "github.com/charmbracelet/glamour"
import "github.com/charmbracelet/bubbles/viewport"
import "github.com/charmbracelet/bubbles/textinput"
import "github.com/charmbracelet/bubbletea"

import "github.com/charmbracelet/ssh"
import "github.com/charmbracelet/wish"
import "github.com/charmbracelet/wish/bubbletea"
import "github.com/charmbracelet/wish/logging"

import _ "modernc.org/sqlite"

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

type Model struct {
    messages []Message
    db *sql.DB
    currentChat int

    input textinput.Model
    chatBox viewport.Model

    width int 
    height int

    styles Styles
}

func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {

    activeChatID := 0
    messages := loadChat(globalDB, activeChatID)

    //===================================styles/formatting===========================

    renderer := lipgloss.NewRenderer(s)
    renderer.SetColorProfile(termenv.TrueColor)
    styles := BuildStyles(renderer)

    ti := textinput.New()
    ti.Placeholder = "Start Typing..."
    ti.Focus()
    ti.CharLimit = 500

    vp := viewport.New(0, 0)
    vp.Style = styles.ChatBoxStyle

    //=================================================================================

    return Model{
    messages: messages,
    db: globalDB,
    currentChat: activeChatID,
    input: ti,
    chatBox: vp,
    styles: styles,
    },
    []tea.ProgramOption{tea.WithAltScreen()}
}

func publicKeyHandler(ctx ssh.Context, key ssh.PublicKey) bool {
    data, err := os.ReadFile(".ssh/authorized_keys")
    if err != nil {
	return false
    }

    for len(data) > 0 {
	allowKey, _, _, rest, err := ssh.ParseAuthorizedKey(data)
	if err != nil {
	    break
	}
	if ssh.KeysEqual(key, allowKey) {
	    return true
	}
	data = rest
    }
    return false
}

func (m Model) Init() tea.Cmd {
    return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

	case tea.KeyCtrlC, tea.KeyEsc:
	    return m, tea.Quit
	}

    case tea.WindowSizeMsg:
	m.width = msg.Width
	m.height = msg.Height
	m.input.Width = msg.Width - 4

	m.chatBox.Width = msg.Width
	inputHeight := lipgloss.Height(m.styles.InputStyle.Render(m.input.View()))
	m.chatBox.Height = msg.Height - inputHeight// - 1
	
	m.chatBox.SetContent(constructChat(m, m.width)) //======================================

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

func (m Model) View() string {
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

func constructChat(m Model, width int) string {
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

var globalDB *sql.DB

func main() {
    var err error
    globalDB, err = initDataBase("/data/chats.db")
    if err != nil {
	panic(err)
    }
    defer globalDB.Close()

    //====================================================================================

    s, err := wish.NewServer(
	wish.WithAddress(net.JoinHostPort("0.0.0.0", "22")),
	wish.WithHostKeyPath(".ssh/term_info_ed25519"),
	wish.WithPublicKeyAuth(publicKeyHandler),
	wish.WithMiddleware(bubbletea.Middleware(teaHandler), logging.Middleware()),
    )
    if err != nil {
	fmt.Println("Could not start server: ", err)
	return
    }

    //=====================================================================================

    done := make(chan os.Signal, 1)
    signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

    fmt.Println("starting SSH server")
    go func() {
	if err = s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
	    fmt.Println("Could not listen:", err)
	}
    }()

    <-done
    fmt.Println("Stopping SSH Server")
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    if err := s.Shutdown(ctx); err != nil {
	fmt.Println("Could not stop server cleanly:", err)
    }
}
