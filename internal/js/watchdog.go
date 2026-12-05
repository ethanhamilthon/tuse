package js

import (
	"sync"
	"time"
)

type watchdog struct {
	mu      sync.Mutex
	timer   *time.Timer
	left    time.Duration
	started time.Time
	fire    func()
}

func newWatchdog(d time.Duration, fire func()) *watchdog {
	w := &watchdog{left: d, fire: fire}
	w.resume()
	return w
}

func (w *watchdog) pause() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.timer != nil && w.timer.Stop() {
		w.left -= time.Since(w.started)
	}
	w.timer = nil
}

func (w *watchdog) resume() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.started = time.Now()
	w.timer = time.AfterFunc(max(w.left, 0), w.fire)
}

func (w *watchdog) stop() { w.pause() }
