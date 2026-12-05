package entities

import (
	"fmt"
	"slices"
	"strings"
)

type OpKind string

const (
	OpDocs   OpKind = "docs"
	OpRead   OpKind = "read"
	OpWrite  OpKind = "write"
	OpEdits  OpKind = "edits"
	OpAppend OpKind = "append"
	OpRemove OpKind = "remove"
	OpList   OpKind = "list"
	OpGrep   OpKind = "grep"
	OpBash   OpKind = "bash"
	OpSpawn  OpKind = "spawn"
	OpAsk    OpKind = "ask"
	OpError  OpKind = "error"
	OpTask   OpKind = "task"
)

var fileOps = []OpKind{OpWrite, OpEdits, OpAppend, OpRemove}

type DiffLine struct {
	N    int
	Sign string
	Text string
}

const (
	DiffAdded   = "+"
	DiffRemoved = "-"
)

type Op struct {
	Kind   OpKind
	Target string
	Detail string     `json:",omitempty"`
	Diff   []DiffLine `json:",omitempty"`
	Err    string     `json:",omitempty"`
}

func (o Op) Label() string { return "[" + string(o.Kind) + "]" }

func (o Op) Summary() string {
	parts := []string{OneLine(o.Target)}
	if o.Detail != "" {
		parts = append(parts, o.Detail)
	}
	if o.Err != "" {
		parts = append(parts, OneLine(o.Err))
	}
	s := strings.Join(parts, " · ")
	if o.Diff != nil && o.Err == "" {
		added, removed := o.Changes()
		s += fmt.Sprintf(" +%d/-%d", added, removed)
	}
	return s
}

func (o Op) String() string { return o.Label() + " " + o.Summary() }

func (o Op) Changes() (added, removed int) {
	for _, l := range o.Diff {
		if l.Sign == DiffAdded {
			added++
		} else {
			removed++
		}
	}
	return
}

func (o Op) TouchesFile() bool { return o.Err == "" && slices.Contains(fileOps, o.Kind) }

func Diff(start int, old, new string) []DiffLine {
	a, b := Lines(old), Lines(new)
	p := 0
	for p < len(a) && p < len(b) && a[p] == b[p] {
		p++
	}
	s := 0
	for s < len(a)-p && s < len(b)-p && a[len(a)-1-s] == b[len(b)-1-s] {
		s++
	}
	out := []DiffLine{}
	for i, l := range a[p : len(a)-s] {
		out = append(out, DiffLine{start + p + i, DiffRemoved, l})
	}
	for i, l := range b[p : len(b)-s] {
		out = append(out, DiffLine{start + p + i, DiffAdded, l})
	}
	return out
}

func (d DiffLine) String() string { return fmt.Sprintf("%d %s %s", d.N, d.Sign, d.Text) }
