package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
	"zsvirt-kvmtop/internal/field"
	"zsvirt-kvmtop/internal/types"
)

type TUI struct {
	Screen      tcell.Screen
	Renderer    *Renderer
	Registry    *field.Registry
	Quit        bool
	Filter      bool
	Highlight   int
	FilterStart int
}

func NewTUI(reg *field.Registry, renderer *Renderer) (*TUI, error) {
	screen, err := tcell.NewScreen()
	if err != nil {
		return nil, err
	}
	if err = screen.Init(); err != nil {
		return nil, err
	}
	screen.SetStyle(tcell.StyleDefault)
	return &TUI{Screen: screen, Registry: reg, Renderer: renderer}, nil
}
func (t *TUI) Close() { t.Screen.Fini() }

func (t *TUI) Run(sample func() (*types.DomainList, error), delay, displayLoops int, threadMode *bool, beginTask, beginField *int) error {
	if delay <= 0 {
		return fmt.Errorf("refresh interval must be positive")
	}
	events := make(chan tcell.Event)
	stop, done := make(chan struct{}), make(chan struct{})
	go func() { defer close(done); t.Screen.ChannelEvents(events, stop) }()
	defer func() { close(stop); <-done }()
	ticker := time.NewTicker(time.Duration(delay) * time.Second)
	defer ticker.Stop()
	loops := displayLoops
	var list *types.DomainList
	refresh := true
	for !t.Quit {
		if refresh {
			var err error
			list, err = sample()
			if err != nil {
				return err
			}
			if loops > 0 {
				loops--
			}
			refresh = false
		}
		w, h := t.Screen.Size()
		*beginTask = clamp(*beginTask, 1, max(1, TaskNum(list, *threadMode)))
		*beginField = clamp(*beginField, 1, max(1, len(t.Renderer.visibleColumns(list))-2))
		t.Renderer.ScreenWidth, t.Renderer.ScreenHeight = w, h
		t.Renderer.ThreadMode, t.Renderer.BeginTask, t.Renderer.BeginField = *threadMode, *beginTask, *beginField
		if t.Filter {
			t.drawFilter()
		} else {
			t.drawFrame(list)
		}
		t.Screen.Show()
		if loops == 0 {
			break
		}
		select {
		case ev, ok := <-events:
			if !ok {
				return nil
			}
			switch e := ev.(type) {
			case *tcell.EventResize:
				t.Screen.Sync()
			case *tcell.EventKey:
				if t.Filter {
					t.handleFilterKey(e)
				} else {
					t.handleKey(e, threadMode, beginTask, beginField, w, h, list)
				}
			}
		case <-ticker.C:
			refresh = true
		}
	}
	return nil
}
func clamp(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func (t *TUI) paint(x, y int, line string, style tcell.Style) {
	w, h := t.Screen.Size()
	if y < 0 || y >= h {
		return
	}
	for _, ch := range line {
		n := runewidth.RuneWidth(ch)
		if n == 0 {
			continue
		}
		if x+n > w {
			break
		}
		t.Screen.SetContent(x, y, ch, nil, style)
		x += n
	}
}
func (t *TUI) drawFrame(list *types.DomainList) {
	t.Screen.Clear()
	var b strings.Builder
	old := t.Renderer.Out
	t.Renderer.Out = &b
	t.Renderer.Draw(list)
	t.Renderer.Out = old
	for y, line := range strings.Split(b.String(), "\n") {
		t.paint(0, y, line, tcell.StyleDefault)
	}
}
func (t *TUI) handleKey(e *tcell.EventKey, threadMode *bool, beginTask, beginField *int, w, h int, list *types.DomainList) {
	page := max(1, h-4)
	switch e.Key() {
	case tcell.KeyCtrlC, tcell.KeyEscape:
		t.Quit = true
	case tcell.KeyRune:
		switch e.Rune() {
		case 'q':
			t.Quit = true
		case 'f':
			t.Filter = true
		case 'H':
			*threadMode = !*threadMode
			*beginTask = 1
		}
	case tcell.KeyUp:
		*beginTask--
	case tcell.KeyDown:
		*beginTask++
	case tcell.KeyPgUp:
		*beginTask -= page
	case tcell.KeyPgDn:
		*beginTask += page
	case tcell.KeyLeft:
		*beginField--
	case tcell.KeyRight:
		*beginField++
	}
	*beginTask = clamp(*beginTask, 1, max(1, TaskNum(list, *threadMode)))
	*beginField = clamp(*beginField, 1, max(1, len(t.Renderer.visibleColumns(list))-2))
}
func (t *TUI) drawFilter() {
	t.Screen.Clear()
	_, h := t.Screen.Size()
	t.paint(0, 0, "field filter: arrows/PgUp/PgDn move; space toggle; q/Esc back; Ctrl-C quit", tcell.StyleDefault)
	rows := max(1, h-2)
	t.Highlight = clamp(t.Highlight, 0, max(0, len(t.Registry.Columns)-1))
	if t.Highlight < t.FilterStart {
		t.FilterStart = t.Highlight
	}
	if t.Highlight >= t.FilterStart+rows {
		t.FilterStart = t.Highlight - rows + 1
	}
	for i := t.FilterStart; i < len(t.Registry.Columns) && i < t.FilterStart+rows; i++ {
		c := t.Registry.Columns[i]
		mark := ' '
		if c.Visible {
			mark = '*'
		}
		style := tcell.StyleDefault
		if i == t.Highlight {
			style = style.Reverse(true)
		}
		t.paint(0, i-t.FilterStart+2, fmt.Sprintf("%c %s", mark, c.Name), style)
	}
}
func (t *TUI) handleFilterKey(e *tcell.EventKey) {
	_, h := t.Screen.Size()
	switch e.Key() {
	case tcell.KeyCtrlC:
		t.Quit = true
	case tcell.KeyEscape:
		t.Filter = false
	case tcell.KeyUp:
		t.Highlight--
	case tcell.KeyDown:
		t.Highlight++
	case tcell.KeyPgUp:
		t.Highlight -= max(1, h-2)
	case tcell.KeyPgDn:
		t.Highlight += max(1, h-2)
	case tcell.KeyRune:
		switch e.Rune() {
		case 'q':
			t.Filter = false
		case ' ':
			ToggleColumn(t.Registry, t.Highlight)
		}
	}
	t.Highlight = clamp(t.Highlight, 0, max(0, len(t.Registry.Columns)-1))
}
