package session

import (
	"fmt"
	"github.com/aliAjax/market-feed-normalization-service/internal/fixcodec"
	"time"
)

type Protocol struct {
	Sender, Target string
	Sequence       *SequenceWindow
}

func (p *Protocol) Logon() []byte {
	return fixcodec.Build("A", p.Sender, p.Target, 1, map[int]string{98: "0", 108: "30"}).Encode()
}
func (p *Protocol) Logout(reason string) []byte {
	return fixcodec.Build("5", p.Sender, p.Target, int(p.Sequence.Next), map[int]string{58: reason}).Encode()
}
func (p *Protocol) Heartbeat() []byte {
	return fixcodec.Build("0", p.Sender, p.Target, int(p.Sequence.Next), map[int]string{52: time.Now().UTC().Format("20060102-15:04:05.000")}).Encode()
}
func (p *Protocol) Resend(begin, end uint64) []byte {
	return fixcodec.Build("2", p.Sender, p.Target, int(p.Sequence.Next), map[int]string{7: fmt.Sprint(begin), 16: fmt.Sprint(end)}).Encode()
}
