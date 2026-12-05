package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"tusev3/internal/config"
	"tusev3/internal/entities"
)

const (
	imageLabel   = "Image %02d"
	homePrefix   = "~/"
	dirSuffix    = "/"
	pickOption   = "pick one of the options"
	unknownToken = "unknown snippet %q"
)

func (a *App) submit() {
	text := strings.TrimSpace(a.editor.Text())
	if text == "" {
		return
	}
	if len(a.questions) > 0 {
		a.answer(text)
		return
	}
	if strings.HasPrefix(text, entities.CommandTag) {
		a.command(text)
		return
	}
	msg, err := a.expand(text)
	if err != nil {
		a.transcript.Error(err)
		return
	}
	a.clear()
	a.Agent.Send(msg)
}

func (a *App) clear() {
	a.editor.Reset()
	a.images = map[string]entities.Attachment{}
	a.recall, a.dismissed = 0, false
	a.refresh()
}

func (a *App) answer(text string) {
	q := a.questions[0]
	if !q.AllowOwn && !slices.Contains(q.Options, text) {
		a.transcript.Error(errors.New(pickOption))
		return
	}
	q.Reply <- text
	a.questions = a.questions[1:]
	a.transcript.Answer()
	a.clear()
}

func (a *App) expand(text string) (entities.Message, error) {
	var contexts []entities.Context
	var images []entities.Attachment
	seen := map[string]bool{}
	for _, t := range a.editor.Tokens() {
		if seen[t.Label] {
			continue
		}
		seen[t.Label] = true
		if img, ok := a.images[t.Payload]; ok {
			images = append(images, img)
			continue
		}
		c, err := a.context(t.Label)
		if err != nil {
			return entities.Message{}, err
		}
		contexts = append(contexts, c)
	}
	return entities.PromptMessage(text, contexts, images), nil
}

func (a *App) context(token string) (entities.Context, error) {
	if p, ok := strings.CutPrefix(token, entities.FileMark); ok {
		path, err := filepath.Abs(home(p))
		if err != nil {
			return entities.Context{}, err
		}
		text, err := readContext(path)
		return entities.Context{Tag: entities.FileTag, Path: path, Text: text}, err
	}
	name := strings.TrimPrefix(token, entities.SnippetTag)
	snippet, ok := a.Agent.Config().Completes[name]
	if !ok {
		return entities.Context{}, fmt.Errorf(unknownToken, name)
	}
	text, err := config.Read(snippet)
	return entities.Context{Tag: name, Path: snippet.File, Text: text}, err
}

func home(p string) string {
	if rest, ok := strings.CutPrefix(p, homePrefix); ok {
		dir, _ := os.UserHomeDir()
		return filepath.Join(dir, rest)
	}
	return p
}

func readContext(path string) (string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		data, err := os.ReadFile(path)
		return string(data), err
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += dirSuffix
		}
		names = append(names, name)
	}
	return strings.Join(names, "\n"), nil
}

func (a *App) recallPrompt(delta int) {
	if a.recall == 0 && !a.editor.Empty() {
		return
	}
	prompts := a.Agent.Session().History.Prompts()
	a.recall = min(max(a.recall-delta, 0), len(prompts))
	a.editor.Reset()
	if a.recall > 0 {
		a.editor.Insert(prompts[len(prompts)-a.recall])
	}
	a.refresh()
}

func (a *App) attach(img entities.Attachment) {
	key := fmt.Sprintf(imageLabel, len(a.images)+1)
	a.images[key] = img
	a.edit(func() { a.editor.InsertToken(key, key) })
}
