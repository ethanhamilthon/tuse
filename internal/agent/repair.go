package agent

import "tusev3/internal/entities"

const interrupted = "[interrupted: the tool call did not finish]"

func repair(history []entities.Message) []entities.Message {
	var fixed []entities.Message
	for i, m := range history {
		fixed = append(fixed, m)
		answered := map[string]bool{}
		for _, r := range history[i+1:] {
			if r.Role != entities.RoleTool {
				break
			}
			answered[r.CallID] = true
		}
		for _, c := range m.Calls {
			if !answered[c.ID] {
				fixed = append(fixed, entities.Message{Role: entities.RoleTool, CallID: c.ID, Text: interrupted})
			}
		}
	}
	return fixed
}
