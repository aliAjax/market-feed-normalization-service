package session

import "fmt"

func HandleAdmin(s *Session, msgType string, seq uint64) error {
	if seq > s.InSeq {
		s.GapCount += seq - s.InSeq
	}
	if seq >= s.InSeq {
		s.InSeq = seq + 1
	}
	switch msgType {
	case "0", "1", "2", "4", "5", "A", "3":
		return nil
	default:
		return fmt.Errorf("unsupported admin message %s", msgType)
	}
}
