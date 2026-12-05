package transcript

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"tusev3/internal/entities"
	"tusev3/internal/tui/term"
)

const (
	padding     = 2
	stoppedText = "Stopped."
	imagesText  = "[%d image(s) attached]"
)

type cached struct {
	width    int
	expanded bool
	lines    []term.Line
}

type Transcript struct {
	models    map[string]entities.ModelInfo
	model     string
	blocks    []block
	tools     map[string]*toolBlock
	cache     map[block]cached
	scroll    int
	total     int
	page      int
	Expanded  bool
	DiffLines int
}

func New(diffLines int) *Transcript {
	t := &Transcript{DiffLines: diffLines}
	t.Clear()
	return t
}

func (t *Transcript) Clear() {
	t.blocks, t.tools, t.cache = nil, map[string]*toolBlock{}, map[block]cached{}
	t.scroll, t.total = 0, 0
}

func (t *Transcript) Info(text string) { t.add(&textBlock{kind: kindInfo, text: text}) }

func (t *Transcript) Error(err error) { t.add(&textBlock{kind: kindError, text: err.Error()}) }

func (t *Transcript) Scroll(pages int) { t.scroll += pages * max(1, t.page-1) }

func (t *Transcript) ScrollLines(n int) { t.scroll += n }

func (t *Transcript) Answer() {
	for i, b := range t.blocks {
		if _, ok := b.(*questionBlock); ok {
			t.blocks = append(t.blocks[:i], t.blocks[i+1:]...)
			return
		}
	}
}

func (t *Transcript) Apply(ev entities.Event) {
	switch e := ev.(type) {
	case entities.TextDelta:
		t.text(kindAgent, e.Text)
	case entities.ThinkingDelta:
		t.text(kindThinking, e.Text)
	case entities.ToolStarted:
		b := t.tool(e.ID, e.Name)
		b.state, b.argBytes = toolWriting, 0
	case entities.ToolArgsDelta:
		t.tool(e.ID, "").argBytes += e.Bytes
	case entities.ToolRunning:
		t.tool(e.Call.ID, e.Call.Name).state = toolRunning
	case entities.OpDone:
		b := t.tool(e.CallID, "")
		b.ops = append(b.ops, e.Op)
	case entities.ToolDone:
		t.tool(e.Call.ID, e.Call.Name).state = toolDone
	case entities.UserSent:
		t.user(e.Message)
	case entities.Answered:
		t.answered(e.Message.Stats)
	case entities.RunFinished:
		t.finished(e.Err)
	case entities.Failed:
		t.Error(e.Err)
	case entities.Notified:
		t.Info(e.Text)
	case entities.Asked:
		t.add(&questionBlock{question: e.Question})
	}
}

func (t *Transcript) Replay(history entities.History) {
	t.Clear()
	for _, m := range history {
		switch m.Role {
		case entities.RoleUser:
			t.user(m)
		case entities.RoleAssistant:
			if m.Thinking != nil {
				t.text(kindThinking, m.Thinking.Text)
			}
			t.text(kindAgent, m.Text)
			for _, c := range m.Calls {
				t.tool(c.ID, c.Name).state = toolRunning
			}
			if m.Stats != nil {
				t.answered(m.Stats)
			}
		case entities.RoleTool:
			b := t.tool(m.Result.CallID, "")
			b.ops, b.state = m.Result.Ops, toolDone
		}
	}
	t.closeThinking(time.Time{})
}

func (t *Transcript) user(m entities.Message) {
	switch {
	case m.Task != nil:
		t.add(&taskBlock{task: *m.Task})
	case m.Notice:
		t.add(&textBlock{kind: kindNotice, text: m.Text})
	case m.Text == "":
	default:
		t.add(&textBlock{kind: kindUser, text: m.Prompt()})
	}
	if n := len(m.Attachments); n > 0 {
		t.Info(fmt.Sprintf(imagesText, n))
	}
}

func (t *Transcript) answered(stats *entities.Stats) {
	for _, v := range slices.Backward(t.blocks) {
		if b, ok := v.(*textBlock); ok && b.kind == kindAgent {
			b.stats = stats
			t.touch(b)
			return
		}
	}
	t.add(&textBlock{kind: kindAgent, stats: stats})
}

func (t *Transcript) finished(err error) {
	t.closeThinking(time.Now())
	switch {
	case errors.Is(err, entities.ErrStopped):
		t.Info(stoppedText)
	case err != nil:
		t.Error(err)
	}
}

func (t *Transcript) text(k kind, s string) {
	if s == "" {
		return
	}
	if n := len(t.blocks); n > 0 {
		if b, ok := t.blocks[n-1].(*textBlock); ok && b.kind == k {
			b.text += s
			t.touch(b)
			return
		}
	}
	t.add(&textBlock{kind: k, text: s, start: time.Now()})
}

func (t *Transcript) tool(id, name string) *toolBlock {
	b, ok := t.tools[id]
	if !ok {
		b = &toolBlock{name: name}
		t.tools[id] = b
		t.add(b)
	}
	t.touch(b)
	return b
}

func (t *Transcript) add(b block) {
	if tb, ok := b.(*textBlock); !ok || tb.kind != kindThinking {
		t.closeThinking(time.Now())
	}
	t.blocks = append(t.blocks, b)
}

func (t *Transcript) closeThinking(at time.Time) {
	for _, b := range t.blocks {
		if tb, ok := b.(*textBlock); ok && tb.live() {
			if at.IsZero() {
				at = tb.start
			}
			tb.end = at
			t.touch(tb)
		}
	}
}

func (t *Transcript) touch(b block) { delete(t.cache, b) }

func (t *Transcript) Prices(models map[string]entities.ModelInfo, model string) {
	t.models, t.model = models, model
	clear(t.cache)
}
