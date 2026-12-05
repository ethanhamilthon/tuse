package entities

import "fmt"

type ShResult struct {
	Exit int    `json:"exit"`
	Out  string `json:"out"`
	Err  string `json:"err"`
	Ms   int64  `json:"ms"`
}

type Task struct {
	Cwd     string
	Command string
	Result  ShResult
}

const TaskPrefix = "[task]"

func (t Task) Text() string {
	r := t.Result
	return fmt.Sprintf("%s %s\n$ %s\nexit %d in %dms\n%s%s", TaskPrefix, t.Cwd, t.Command, r.Exit, r.Ms, r.Out, r.Err)
}

func (t Task) Output() string { return t.Result.Out + t.Result.Err }
