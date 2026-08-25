package session

import "fmt"

type SequenceWindow struct {
	Next    uint64
	Pending map[uint64][]byte
}

func NewSequenceWindow() *SequenceWindow {
	return &SequenceWindow{Next: 1, Pending: map[uint64][]byte{}}
}
func (w *SequenceWindow) Accept(seq uint64, raw []byte) (gap bool, err error) {
	if seq < w.Next {
		return false, fmt.Errorf("duplicate or old sequence %d", seq)
	}
	if seq > w.Next {
		w.Pending[seq] = append([]byte(nil), raw...)
		return true, nil
	}
	w.Next++
	for {
		if _, ok := w.Pending[w.Next]; !ok {
			break
		}
		delete(w.Pending, w.Next)
		w.Next++
	}
	return false, nil
}
func (w *SequenceWindow) Reset(next uint64) {
	if next > 0 {
		w.Next = next
	}
}
