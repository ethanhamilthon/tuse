package app

import (
	"cmp"
	"os"
	"path"
	"slices"
	"strings"

	"tusev3/internal/entities"
	"tusev3/internal/tui/widget"
)

const (
	argSep     = " "
	hiddenMark = "."
	currentDir = "."
)

func (a *App) refresh() { a.suggest.Set(a.suggestions()) }

func (a *App) suggestions() []widget.Item {
	if a.dismissed {
		return nil
	}
	text := a.editor.Text()
	if len(a.questions) > 0 {
		return widget.Filter(labels(a.questions[0].Options), text)
	}
	if name, arg, ok := splitCommand(text); ok {
		if !strings.Contains(text, argSep) {
			return commandItems(name)
		}
		if c := findCommand(name); c != nil && c.complete != nil && len(a.editor.Tokens()) == 0 {
			return widget.Filter(c.complete(a), arg)
		}
		return nil
	}
	start, word := a.editor.Word()
	switch {
	case start < 0:
		return nil
	case a.draft == nil && strings.HasPrefix(word, entities.CommandTag):
		return commandItems(strings.TrimPrefix(word, entities.CommandTag))
	case strings.HasPrefix(word, entities.FileMark):
		return fileItems(strings.TrimPrefix(word, entities.FileMark))
	case strings.HasPrefix(word, entities.SnippetTag):
		return a.snippetItems(strings.TrimPrefix(word, entities.SnippetTag))
	}
	return nil
}

func (a *App) accept(enter bool) {
	if !a.suggest.Visible() {
		return
	}
	item := a.suggest.Current()
	text := a.editor.Text()
	if len(a.questions) > 0 {
		if enter {
			a.answer(item.Label)
			return
		}
		a.edit(func() { a.editor.SetText(item.Label) })
		return
	}
	if name, _, ok := splitCommand(text); ok {
		a.acceptCommand(name, item, enter, !strings.Contains(text, argSep))
		return
	}
	start, word := a.editor.Word()
	if strings.HasPrefix(word, entities.CommandTag) {
		a.editor.ReplaceWord(start, "", "")
		draft := a.editor
		a.editor = widget.Editor{}
		a.draft = &draft
		a.acceptCommand("", item, enter, true)
		return
	}
	if !enter && strings.HasPrefix(word, entities.FileMark) {
		a.edit(func() { a.editor.ReplaceWord(start, item.Label, "") })
		return
	}
	a.edit(func() {
		a.editor.ReplaceWord(start, item.Label, item.Value())
		a.editor.Insert(argSep)
	})
}

func (a *App) acceptCommand(name string, item widget.Item, enter, naming bool) {
	if naming {
		c := findCommand(strings.TrimPrefix(item.Label, entities.CommandTag))
		if enter && c.arg == argNone {
			a.clear()
			a.run(c, "")
			return
		}
		a.edit(func() { a.editor.SetText(item.Label + argSep) })
		return
	}
	if enter {
		a.clear()
		a.run(findCommand(name), item.Value())
		return
	}
	a.edit(func() {
		a.editor.SetText(entities.CommandTag + name + argSep)
		a.editor.InsertToken(item.Label, item.Value())
	})
}

func splitCommand(text string) (name, arg string, ok bool) {
	rest, ok := strings.CutPrefix(text, entities.CommandTag)
	if !ok || strings.Contains(text, newline) {
		return "", "", false
	}
	name, arg, _ = strings.Cut(rest, argSep)
	return name, strings.TrimLeft(arg, argSep), true
}

func labels(values []string) []widget.Item {
	items := make([]widget.Item, len(values))
	for i, v := range values {
		items[i] = widget.Item{Label: v}
	}
	return items
}

func commandItems(prefix string) []widget.Item {
	var items []widget.Item
	for _, c := range commands {
		if strings.HasPrefix(c.name, prefix) {
			items = append(items, widget.Item{Label: entities.CommandTag + c.name, Hint: c.desc})
		}
	}
	return items
}

func (a *App) snippetItems(prefix string) []widget.Item {
	var items []widget.Item
	for name := range a.Agent.Config().Completes {
		if strings.HasPrefix(name, prefix) {
			items = append(items, widget.Item{Label: entities.SnippetTag + name})
		}
	}
	slices.SortFunc(items, func(x, y widget.Item) int { return strings.Compare(x.Label, y.Label) })
	return items
}

func fileItems(query string) []widget.Item {
	dir, prefix := path.Split(query)
	entries, _ := os.ReadDir(cmp.Or(home(dir), currentDir))
	var items []widget.Item
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) || strings.HasPrefix(name, hiddenMark) && !strings.HasPrefix(prefix, hiddenMark) {
			continue
		}
		label := entities.FileMark + dir + name
		if info, err := os.Stat(path.Join(home(dir), name)); err == nil && info.IsDir() {
			label += dirSuffix
		}
		items = append(items, widget.Item{Label: label})
	}
	return items
}
