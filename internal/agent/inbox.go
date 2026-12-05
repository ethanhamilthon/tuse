package agent

import "tusev3/internal/entities"

func (a *Agent) reportInbox(msgs []entities.Message) {
	for _, m := range msgs {
		a.sink(entities.UserSent{Message: m})
	}
}

func (a *Agent) PollIdle() {
	if !a.Busy() {
		if msgs := a.inbox(); len(msgs) > 0 {
			a.send(msgs)
		}
	}
}

func (a *Agent) inbox() []entities.Message {
	a.mu.Lock()
	if a.session.ID == 0 || a.saver == nil {
		a.mu.Unlock()
		return nil
	}
	name, texts, err := a.saver.Inbox(a.session.ID)
	old := a.session.Title()
	if err == nil {
		if name != old {
			a.cancelTitle()
		}
		a.session.Name = name
	}
	a.mu.Unlock()
	if err != nil {
		a.sink(entities.Failed{Err: err})
		return nil
	}
	if name != old {
		a.sink(entities.Renamed{Old: old})
	}
	var msgs []entities.Message
	for _, text := range texts {
		msgs = append(msgs, entities.UserMessage(text))
	}
	return msgs
}
