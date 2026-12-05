package entities

import (
	"slices"
	"strings"
)

const (
	InterruptedText = "[interrupted: the tool call did not finish]"
	VMResetText     = "[vm] The JavaScript VM was reset: values stored in var and globalThis are gone."
	titleRunes      = 120
)

type History []Message

func (h History) Repair() History {
	var fixed History
	for i, m := range h {
		fixed = append(fixed, m)
		answered := map[string]bool{}
		for _, r := range h[i+1:] {
			if r.Role != RoleTool {
				break
			}
			answered[r.Result.CallID] = true
		}
		for _, c := range m.Calls {
			if !answered[c.ID] {
				fixed = append(fixed, ToolMessage(c.ID, ToolOutput{Text: InterruptedText}, nil))
			}
		}
	}
	return fixed
}

func (h History) LastAnswer() string {
	for _, m := range slices.Backward(h) {
		if m.Role == RoleAssistant && m.Text != "" {
			return m.Text
		}
	}
	return ""
}

func (h History) Prompts() []string {
	var out []string
	for _, m := range h {
		if m.IsPrompt() {
			out = append(out, m.Prompt())
		}
	}
	return out
}

func (h History) Title() string {
	prompts := h.Prompts()
	if len(prompts) == 0 {
		return ""
	}
	return Clip(strings.Join(strings.Fields(prompts[0]), " "), titleRunes)
}
