package main

import (
    "context"
    "errors"
    "fmt"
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
import "github.com/charmbracelet/bubbletea"
import "github.com/charmbracelet/ssh"
import "github.com/charmbracelet/wish"
import "github.com/charmbracelet/wish/bubbletea"
import "github.com/charmbracelet/wish/logging"

//============================================================================================================

type Model struct {
    width int
    height int

    chat chatModel
}

func (m Model) Init() tea.Cmd {
    return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    var cmds []tea.Cmd

    switch msg := msg.(type) {

    case tea.KeyMsg:
	switch msg.Type {

	case tea.KeyCtrlC, tea.KeyEsc:
	    return m, tea.Quit
	}

    case tea.WindowSizeMsg:
	m.width = msg.Width
	m.height = msg.Height
	m.chat.resize(msg.Width, msg.Height)

    }

    var chatcmd tea.Cmd
    m.chat, chatcmd = m.chat.Update(msg)
    cmds = append(cmds, chatcmd)
    return m, tea.Batch(cmds...)
}


func (m Model) View() string {
    return m.chat.render()
}

//==========================================================init==============================================

var globalDB *sql.DB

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

func teaHandler (s ssh.Session) (tea.Model, []tea.ProgramOption) {

    renderer := lipgloss.NewRenderer(s)
    renderer.SetColorProfile(termenv.TrueColor)
    styles := BuildStyles(renderer)

    return Model{
	chat: newChatModel(globalDB, 0, styles),
    },
    []tea.ProgramOption{tea.WithAltScreen()}
}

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
