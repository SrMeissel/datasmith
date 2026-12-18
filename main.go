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

import "charm.land/bubbletea/v2"
import "charm.land/wish/v2"
import "charm.land/ssh"
import "charm.land/wish/v2/bubbletea"
import "charm.land/wish/v2/logging"

//============================================================================================================

type Focus int
const (
    chatFocus Focus = iota
    menuFocus
)

type Model struct {
    width int
    height int

    focus Focus

    chat chatModel
    menu *menuModel

    db *sql.DB
    styles Styles
}

func (m Model) Init() tea.Cmd {
    return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    var cmds []tea.Cmd

    switch msg := msg.(type) {

    case tea.KeyPressMsg:
	switch msg.String() {

	case "ctrl+c":
	    return m, tea.Quit
	
	case "esc":
	    m.focus = menuFocus
	    m.menu = newMenuModel(m.db, 0, m.styles) 
	}

    case tea.WindowSizeMsg:
	m.width = msg.Width
	m.height = msg.Height
	m.chat.resize(msg.Width, msg.Height)
	//menu shouldnt need resize because it only exists with focus

    case closeMenuMsg:
	m.focus = chatFocus
	m.menu = nil
    }

    var chatcmd tea.Cmd
    if m.focus == chatFocus  {
	m.chat, chatcmd = m.chat.UpdateState(msg)
	cmds = append(cmds, chatcmd)
    }
    if m.chat.streaming {
	m.chat, chatcmd = m.chat.UpdateStream(msg)
	cmds = append(cmds, chatcmd)
    }

    if m.focus == menuFocus  {
	var menucmd tea.Cmd
	*m.menu, menucmd = m.menu.Update(msg)
	cmds = append(cmds, menucmd)
    }

    return m, tea.Batch(cmds...)
}


func (m Model) View() tea.View {
    
    chat := m.chat.render()

    v := tea.NewView(chat)
    v.AltScreen = true
    return v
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

    styles := BuildStyles()

    return Model{
	focus: chatFocus,
	db: globalDB,
	styles: styles,

	chat: newChatModel(globalDB, 0, styles),
	menu: nil,
    },
    []tea.ProgramOption{}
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
