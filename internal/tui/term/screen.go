package term

import (
	"log"
	"os"
	"path/filepath"

	"github.com/gdamore/tcell/v3"
)

const (
	logDir  = ".tuse"
	logFile = "tuse.log"
)

type Screen struct {
	s              tcell.Screen
	restore        func()
	links          []linkRun
	mouseX, mouseY int
}

func Open() (*Screen, error) {
	s, err := tcell.NewScreen()
	if err != nil {
		return nil, err
	}
	if err := s.Init(); err != nil {
		return nil, err
	}
	restore, err := guardOutput()
	if err != nil {
		s.Fini()
		return nil, err
	}
	s.SetCursorStyle(tcell.CursorStyleSteadyBar)
	s.EnableMouse(tcell.MouseMotionEvents)
	s.EnablePaste()
	return &Screen{s: s, restore: restore, mouseY: -1}, nil
}

func (s *Screen) Close() {
	s.s.Fini()
	s.restore()
}

func (s *Screen) Events() chan tcell.Event { return s.s.EventQ() }

func (s *Screen) Sync() { s.s.Sync() }

func (s *Screen) Size() Rect {
	w, h := s.s.Size()
	return Rect{0, 0, w, h}
}

func (s *Screen) LinkAt(x, y int) string {
	if r := s.linkRunAt(x, y); r != nil {
		return r.target
	}
	return ""
}

func (s *Screen) linkRunAt(x, y int) *linkRun {
	for i := range s.links {
		r := &s.links[i]
		if r.y == y && x >= r.x && x < r.end {
			return r
		}
	}
	return nil
}

func (s *Screen) Point(x, y int) { s.mouseX, s.mouseY = x, y }

func (s *Screen) Frame(accent tcell.Style, draw func(Canvas)) {
	s.s.Clear()
	s.links = s.links[:0]
	draw(Canvas{s.s, &s.links})
	if hovered := s.linkRunAt(s.mouseX, s.mouseY); hovered != nil {
		id, _ := hovered.style.GetUrl()
		for _, r := range s.links {
			if runID, _ := r.style.GetUrl(); runID == id {
				s.s.PutStrStyled(r.x, r.y, r.text, r.style.Foreground(accent.GetForeground()))
			}
		}
	}
	s.s.Show()
}

func guardOutput() (func(), error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(home, logDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, logFile), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = f, f
	log.SetOutput(f)
	return func() {
		os.Stdout, os.Stderr = stdout, stderr
		log.SetOutput(stderr)
		f.Close()
	}, nil
}
