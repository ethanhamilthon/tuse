package app

import (
	"errors"

	"tusev3/internal/entities"
	"tusev3/internal/store"
	"tusev3/internal/agent"
)

type Deps struct {
	Agent      *agent.Agent
	Store      *store.Store
	Output     func(entities.Sink)
	ConfigPath string
	Session    entities.Session
	Reason     entities.HookReason
}

func Run(d Deps) error { return errors.New("todo") }
