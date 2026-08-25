package session

import "time"

type State string

const (
	Disconnected State = "disconnected"
	Connecting   State = "connecting"
	LoggedOn     State = "logged_on"
	Suspended    State = "suspended"
)

type Config struct {
	ID, SenderCompID, TargetCompID, Version string
	Heartbeat                               time.Duration
	Start, End                              string
}
type Session struct {
	Config        Config
	State         State
	InSeq, OutSeq uint64
	LastMessage   time.Time
	GapCount      uint64
}

func New(c Config) *Session { return &Session{Config: c, State: Disconnected, InSeq: 1, OutSeq: 1} }
