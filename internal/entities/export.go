package entities

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	exportImage = "[image]"
	fence       = "````"
)

type exporter struct{ strings.Builder }

func (s Session) Markdown(system string, tools []ToolSpec) string {
	var e exporter
	e.section("# ", s.Title(), "")
	fmt.Fprintf(&e, "Model: %s · effort: %s\n\n", s.Model, s.Effort)
	if system != "" {
		e.section("## ", "System prompt", "")
		e.block("", system)
	}
	e.section("## ", "Tools", "")
	for _, t := range tools {
		e.section("### ", t.Name, t.Description)
		schema, _ := json.MarshalIndent(t.Parameters, "", "  ")
		e.block("json", string(schema))
	}
	for _, m := range s.History {
		e.message(m)
	}
	return strings.TrimSpace(e.String()) + "\n"
}

func (e *exporter) message(m Message) {
	switch m.Role {
	case RoleUser:
		e.section("## ", userTitle(m), m.Text)
		e.images(m.Attachments)
	case RoleAssistant:
		if m.Thinking != nil && m.Thinking.Text != "" {
			e.section("## ", "Reasoning", m.Thinking.Text)
		}
		if m.Text != "" {
			e.section("## ", "Assistant", m.Text)
		}
		for _, c := range m.Calls {
			e.section("### ", fmt.Sprintf("Tool call %s (%s)", c.Name, c.ID), "")
			e.call(c)
		}
	case RoleTool:
		e.section("### ", fmt.Sprintf("Tool output (%s)", m.Result.CallID), "")
		e.block("", m.Text)
		e.images(m.Attachments)
	}
}

func (e *exporter) call(c ToolCall) {
	var args map[string]any
	if json.Unmarshal([]byte(c.Args), &args) == nil && len(args) == 1 {
		for _, v := range args {
			if code, ok := v.(string); ok {
				e.block("js", code)
				return
			}
		}
	}
	e.block("json", c.Args)
}

func (e *exporter) section(level, title, body string) {
	fmt.Fprintf(e, "%s%s\n\n", level, title)
	if body = strings.TrimSpace(body); body != "" {
		fmt.Fprintf(e, "%s\n\n", body)
	}
}

func (e *exporter) block(lang, text string) {
	fmt.Fprintf(e, "%s%s\n%s\n%s\n\n", fence, lang, strings.TrimRight(text, "\n"), fence)
}

func (e *exporter) images(a []Attachment) {
	for range a {
		fmt.Fprintf(e, "%s\n\n", exportImage)
	}
}

func userTitle(m Message) string {
	switch {
	case m.Task != nil:
		return "Task"
	case m.Notice:
		return "Notice"
	case m.Text == "":
		return "Attachments"
	}
	return "User"
}
