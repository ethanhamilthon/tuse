package agent

import (
	"encoding/json"
	"strings"
)

// previewObject completes a prefix of a flat tool argument object for display.
// Keep complete fields if the next key, colon, or scalar hasn't arrived yet.
// Never use the result to execute a tool.
func previewObject(src string) string {
	s := strings.TrimLeft(src, " \t\r\n")
	if !strings.HasPrefix(s, "{") {
		return "{}"
	}
	if strings.HasSuffix(s, "}") && json.Valid([]byte(s)) {
		return s
	}
	lastField, value := 1, false
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case ',':
			lastField, value = i, false
		case ':':
			value = true
		case '"':
			end := i + 1
			for ; end < len(s); end++ {
				if s[end] == '"' {
					break
				}
				if s[end] == '\\' {
					n := 2
					if end+1 < len(s) && s[end+1] == 'u' {
						n = 6
					}
					if end+n > len(s) {
						break
					}
					end += n - 1
				}
			}
			if end == len(s) || s[end] != '"' {
				if value {
					return s[:end] + `"}`
				}
				return s[:lastField] + "}"
			}
			i = end
		}
	}
	if value && json.Valid([]byte(s+"}")) {
		return s + "}"
	}
	return s[:lastField] + "}"
}
