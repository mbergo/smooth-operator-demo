// smooth is the terminal console of the Smooth Operator demo.
//
// It reads the cluster through kubectl and lets you create an action from a
// preset, ask for one in plain language, approve it and watch what happens.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	modeBrowse = iota
	modePreset
	modeAsk
)

type tickMsg time.Time

// doneMsg reports the result of something the user asked for.
type doneMsg struct {
	text   string
	err    error
	select_ string // item to select once it shows up
}

type item struct {
	Name      string
	State     string
	IsSession bool
	Created   time.Time
	Action    *smoothAction
	Session   *chatSession
}

type model struct {
	w, h int

	snap  snapshot
	items []item
	sel   int
	want  string // name to select when it appears

	mode      int
	presetSel int
	input     textinput.Model
	detail    viewport.Model
	spin      spinner.Model

	toast    string
	toastErr bool
	toastAt  time.Time
	loaded   bool
}

func newModel() model {
	in := textinput.New()
	in.Placeholder = "ask in plain language, e.g. add autoscaling to web, between 2 and 6 replicas"
	in.Prompt = ""
	in.CharLimit = 400
	in.TextStyle = lipgloss.NewStyle().Foreground(cText)
	in.PlaceholderStyle = lipgloss.NewStyle().Foreground(cDim)
	in.Cursor.Style = lipgloss.NewStyle().Foreground(cAccent)

	sp := spinner.New()
	sp.Spinner = spinner.MiniDot
	sp.Style = lipgloss.NewStyle().Foreground(cTeal)

	return model{input: in, spin: sp, detail: viewport.New(0, 0)}
}

func tick() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Init() tea.Cmd {
	return tea.Batch(fetch, tick(), m.spin.Tick)
}

func (m model) selected() *item {
	if m.sel >= 0 && m.sel < len(m.items) {
		return &m.items[m.sel]
	}
	return nil
}

func (m *model) setToast(text string, isErr bool) {
	m.toast, m.toastErr, m.toastAt = text, isErr, time.Now()
}

// rebuild turns a snapshot into the list on the left and keeps the selection on the same item.
func (m *model) rebuild() {
	prev := ""
	if it := m.selected(); it != nil {
		prev = it.Name
	}
	hasAction := map[string]bool{}
	var items []item
	for i := range m.snap.Actions {
		a := &m.snap.Actions[i]
		hasAction[a.Metadata.Name] = true
		state := a.Status.State
		if state == "" {
			state = "Pending"
		}
		items = append(items, item{Name: a.Metadata.Name, State: state, Created: a.Metadata.CreationTimestamp, Action: a})
	}
	for i := range m.snap.Sessions {
		s := &m.snap.Sessions[i]
		if hasAction["action-"+s.Metadata.Name] {
			continue
		}
		state := s.Status.State
		if state == "" {
			state = "Pending"
		}
		items = append(items, item{Name: s.Metadata.Name, State: state, IsSession: true, Created: s.Metadata.CreationTimestamp, Session: s})
	}
	sortItems(items)
	m.items = items

	target := prev
	if m.want != "" {
		target = m.want
	}
	found := false
	for i, it := range items {
		if it.Name == target || it.Name == "action-"+target {
			m.sel, found = i, true
			if m.want != "" {
				m.want = ""
			}
			break
		}
	}
	if !found && m.sel >= len(items) {
		m.sel = len(items) - 1
	}
	if m.sel < 0 {
		m.sel = 0
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.layout()
		return m, nil

	case tickMsg:
		return m, tea.Batch(fetch, tick())

	case snapshot:
		m.snap = msg
		m.loaded = true
		m.rebuild()
		m.layout()
		return m, nil

	case doneMsg:
		if msg.err != nil {
			m.setToast(msg.err.Error(), true)
		} else {
			m.setToast(msg.text, false)
			if msg.select_ != "" {
				m.want = msg.select_
			}
		}
		return m, fetch

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		m.layout()
		return m, cmd

	case tea.KeyMsg:
		return m.key(msg)
	}
	return m, nil
}

func (m model) key(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if k == "ctrl+c" {
		return m, tea.Quit
	}

	switch m.mode {
	case modeAsk:
		switch k {
		case "esc":
			m.mode = modeBrowse
			m.input.Blur()
			m.input.SetValue("")
			m.layout()
			return m, nil
		case "enter":
			prompt := strings.TrimSpace(m.input.Value())
			m.mode = modeBrowse
			m.input.Blur()
			m.input.SetValue("")
			m.layout()
			if prompt == "" {
				return m, nil
			}
			return m, ask(prompt)
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd

	case modePreset:
		switch k {
		case "esc", "q":
			m.mode = modeBrowse
		case "up", "k":
			if m.presetSel > 0 {
				m.presetSel--
			}
		case "down", "j":
			if m.presetSel < len(presets)-1 {
				m.presetSel++
			}
		case "enter":
			m.mode = modeBrowse
			p := presets[m.presetSel]
			m.layout()
			return m, runPreset(p)
		default:
			if len(k) == 1 && k[0] >= '1' && int(k[0]-'1') < len(presets) {
				m.mode = modeBrowse
				p := presets[int(k[0]-'1')]
				m.layout()
				return m, runPreset(p)
			}
		}
		m.layout()
		return m, nil
	}

	switch k {
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.sel > 0 {
			m.sel--
			m.detail.GotoTop()
		}
	case "down", "j":
		if m.sel < len(m.items)-1 {
			m.sel++
			m.detail.GotoTop()
		}
	case "n":
		m.mode = modePreset
	case "/", "i":
		m.mode = modeAsk
		m.layout()
		return m, m.input.Focus()
	case "a":
		if it := m.selected(); it != nil && it.Action != nil && it.State == "Proposed" {
			return m, approve(it.Name)
		}
		m.setToast("select an action that is waiting for approval", true)
	case "d":
		if it := m.selected(); it != nil {
			return m, remove(*it)
		}
	case "pgdown", "ctrl+d", " ":
		m.detail.HalfViewDown()
		return m, nil
	case "pgup", "ctrl+u":
		m.detail.HalfViewUp()
		return m, nil
	}
	m.layout()
	return m, nil
}

// version is set at build time.
var version = "dev"

const usage = `smooth: the Smooth Operator console in your terminal

  smooth demo             attach to the public demo (` + demoServer + `)
  smooth --remote URL     attach to any Smooth Operator console server
  smooth                  run against your own cluster, through kubectl

Against your own cluster it reads these from the environment:
  KUBECONFIG, SMOOTH_NAMESPACE (smooth-demo), SMOOTH_USER, SMOOTH_BUCKET, SMOOTH_GIT_REPO
SMOOTH_REMOTE=URL is the same as --remote URL.
`

func main() {
	remote := os.Getenv("SMOOTH_REMOTE")
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "-h" || a == "--help" || a == "help":
			fmt.Print(usage)
			return
		case a == "-v" || a == "--version" || a == "version":
			fmt.Println("smooth", version)
			return
		case a == "demo":
			remote = demoServer
		case a == "local":
			remote = ""
		case a == "--remote" || a == "-r":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "smooth: --remote needs a server address")
				os.Exit(2)
			}
			i++
			remote = args[i]
		case strings.HasPrefix(a, "--remote="):
			remote = strings.TrimPrefix(a, "--remote=")
		default:
			fmt.Fprintf(os.Stderr, "smooth: unknown argument %q\n\n%s", a, usage)
			os.Exit(2)
		}
	}
	if remote != "" {
		if err := runRemote(remote); err != nil {
			fmt.Fprintln(os.Stderr, "smooth:", err)
			os.Exit(1)
		}
		return
	}
	p := tea.NewProgram(newModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
