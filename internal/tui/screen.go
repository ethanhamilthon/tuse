package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/clipperhouse/displaywidth"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"tusev3/internal/entities"
)

func (a *app) Write(p []byte) (int, error) {
	a.mu.Lock()
	if n := len(a.out); n > 0 && a.out[n-1].kind == "agent" {
		a.out[n-1].text += string(p)
	} else {
		a.out = append(a.out, block{kind: "agent", text: string(p)})
	}
	a.mu.Unlock()
	a.redrawSoon()
	return len(p), nil
}
func (a *app) add(b block) { a.mu.Lock(); a.out = append(a.out, b); a.mu.Unlock() }
func (a *app) ToolCall(id, name string) {
	a.mu.Lock()
	if a.toolRows == nil {
		a.toolRows = make(map[string]int)
	}
	if _, ok := a.toolRows[id]; !ok {
		a.toolRows[id] = len(a.out)
		a.out = append(a.out, block{kind: "tool", name: name, output: -1})
	}
	a.mu.Unlock()
	a.redrawSoon()
}
func (a *app) ToolOp(id, op string) {
	a.mu.Lock()
	if row, ok := a.toolRows[id]; ok {
		a.out[row].text = strings.TrimPrefix(a.out[row].text+"\n"+op, "\n")
	}
	a.mu.Unlock()
	a.redrawSoon()
}
func (a *app) ToolOutput(id string, bytes int) {
	a.mu.Lock()
	if row, ok := a.toolRows[id]; ok {
		a.out[row].output = bytes
	}
	a.mu.Unlock()
	a.redrawSoon()
}
func (a *app) nextEvent() tcell.Event {
	select {
	case <-a.redraw:
		return nil
	case event := <-a.s.EventQ():
		return event
	}
}
func (a *app) redrawSoon() {
	select {
	case a.redraw <- struct{}{}:
	default:
	}
}
func (a *app) TurnUsage(u entities.Usage) { a.post(u) }
func (a *app) post(data any) {
	select {
	case a.s.EventQ() <- tcell.NewEventInterrupt(data):
	case <-a.ctx.Done():
	}
}
func (a *app) tick(stop <-chan struct{}) {
	t := time.NewTicker(frameTime)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			a.redrawSoon()
		case <-stop:
			return
		case <-a.ctx.Done():
			return
		}
	}
}
func (a *app) draw() {
	s := a.s
	w, h := s.Size()
	s.Clear()
	border := tcell.StyleDefault.Foreground(color.GetColor("#505050"))
	left, style := a.cwd, dim
	if a.busy {
		d := time.Since(a.start)
		frame := spinner[int(d/frameTime)%len(spinner)]
		left, style = fmt.Sprintf("%s %ds", frame, int(d.Seconds())), a.accent
		if a.pending != "" {
			left = frame + " steering..."
		}
	}
	leftWidth := min(10, displaywidth.String(left))
	if a.pending != "" {
		leftWidth = displaywidth.String(left)
	}
	right := a.footer(w - 1 - leftWidth)
	if w > 0 && h > 0 {
		x := max(0, w-displaywidth.String(right))
		s.PutStrStyled(0, h-1, strings.Repeat(" ", w), panel)
		if x > displaywidth.String(left) {
			s.PutStrStyled(0, h-1, left, style.Background(panelBG))
		}
		s.PutStrStyled(x, h-1, right, dim.Background(panelBG))
	}
	lines, row, col := a.layout(w - 4)
	inputHeight := inputRows(len(lines), h)
	top := h - 2 - inputHeight
	first := max(0, row-inputHeight+1)
	if inputHeight > 0 && w >= 5 {
		edge := strings.Repeat("─", w-2)
		s.PutStrStyled(0, top-1, "╭"+edge+"╮", border)
		s.PutStrStyled(0, h-2, "╰"+edge+"╯", border)
		for i := range inputHeight {
			s.PutStrStyled(0, top+i, "│", border)
			s.PutStrStyled(w-1, top+i, "│", border)
			r := lines[first+i]
			a.drawInputRow(top+i, r)
		}
		s.ShowCursor(2+col, top+row-first)
	} else {
		s.HideCursor()
	}
	a.mu.Lock()
	if n := len(a.out); a.busy && n > 0 && a.out[n-1].kind == "thinking" {
		a.out[n-1].secs = int(time.Since(a.out[n-1].start).Seconds())
	}
	blocks := append([]block(nil), a.out...)
	a.mu.Unlock()
	chatWidth := max(0, w-2*chatPadding)
	a.rows = a.drawCommands(chatWidth, max(0, top-1))
	var out []line
	if chatWidth > 0 {
		out = a.lines.render(blocks, chatWidth, a.accent)
	}
	if a.scroll > 0 {
		a.scroll += len(out) - a.total
	}
	a.total = len(out)
	a.scroll = min(max(a.scroll, 0), max(len(out)-a.rows, 0))
	end := len(out) - a.scroll
	out = out[max(end-a.rows, 0):end]
	for i, l := range out {
		y := a.rows - len(out) + i
		if l.style.GetBackground() != tcell.StyleDefault.GetBackground() {
			s.PutStrStyled(0, y, strings.Repeat(" ", w), l.style)
		}
		s.PutStrStyled(chatPadding, y, l.label, l.labelStyle)
		if len(l.spans) == 0 {
			s.PutStrStyled(chatPadding+displaywidth.String(l.label), y, l.text, l.style)
		} else {
			x := chatPadding
			for _, run := range l.spans {
				s.PutStrStyled(x, y, run.text, run.style)
				x += displaywidth.String(run.text)
			}
		}
	}
	s.Show()
}
func kilo(n int64) string { return fmt.Sprintf("%.1fK", float64(n)/1000) }
func cwd() string {
	dir, _ := os.Getwd()
	return tilde(dir)
}
func tilde(dir string) string {
	if home, err := os.UserHomeDir(); err == nil {
		if rest, ok := strings.CutPrefix(dir, home); ok {
			return "~" + rest
		}
	}
	return dir
}
func inputRows(content, screenHeight int) int {
	return min(max(minInputRows, content), maxInputRows, max(0, screenHeight-3))
}

func (a *app) Thinking(summary string) {
	a.mu.Lock()
	if n := len(a.out); n > 0 && a.out[n-1].kind == "thinking" {
		a.out[n-1].text += summary
		a.out[n-1].secs = int(time.Since(a.out[n-1].start).Seconds())
	} else {
		a.out = append(a.out, block{kind: "thinking", text: summary, start: time.Now()})
	}
	a.mu.Unlock()
	a.redrawSoon()
}
