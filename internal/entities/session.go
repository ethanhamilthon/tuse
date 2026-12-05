package entities

import (
	"cmp"
	"strconv"
	"time"
)

type Session struct {
	ID      int64
	Cwd     string
	Name    string
	Model   ModelRef
	Effort  Effort
	History History
	Usage   Usage
	Context int64
	Updated time.Time
}

func (s Session) Title() string { return cmp.Or(s.Name, s.History.Title()) }

func (s Session) IDString() string {
	if s.ID == 0 {
		return ""
	}
	return strconv.FormatInt(s.ID, 10)
}

func (s Session) Fresh() Session {
	return Session{Cwd: s.Cwd, Model: s.Model, Effort: s.Effort}
}
