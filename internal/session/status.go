package session

import "time"

type Status struct {
	ID            string
	State         State
	InSeq, OutSeq uint64
	LastMessage   time.Time
	GapCount      uint64
}

func (s Session) Status() Status {
	return Status{ID: s.Config.ID, State: s.State, InSeq: s.InSeq, OutSeq: s.OutSeq, LastMessage: s.LastMessage, GapCount: s.GapCount}
}
