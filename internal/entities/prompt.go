package entities

import (
	"fmt"
	"html"
	"strings"
)

const (
	FileTag    = "file"
	FileMark   = "@"
	SnippetTag = "#"
	CommandTag = "/"
)

type Context struct {
	Tag  string
	Path string
	Text string
}

func PromptMessage(typed string, contexts []Context, images []Attachment) Message {
	var b strings.Builder
	b.WriteString(typed)
	for _, c := range contexts {
		attr := ""
		if c.Path != "" {
			attr = fmt.Sprintf(` path="%s"`, html.EscapeString(c.Path))
		}
		fmt.Fprintf(&b, "\n\n<%s%s>\n%s", c.Tag, attr, c.Text)
		if !strings.HasSuffix(c.Text, "\n") {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "</%s>", c.Tag)
	}
	m := Message{Role: RoleUser, Text: b.String(), Attachments: images}
	if m.Text != typed {
		m.Typed = typed
	}
	return m
}
