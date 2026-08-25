package fixcodec

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
)

type Decoder struct {
	r       *bufio.Reader
	MaxSize int
}

func NewDecoder(r io.Reader, max int) *Decoder { return &Decoder{r: bufio.NewReader(r), MaxSize: max} }
func (d *Decoder) Next() (Message, error) {
	var raw []byte
	for {
		line, e := d.r.ReadBytes(SOH)
		if len(line) > 0 {
			raw = append(raw, line...)
			if len(raw) > d.MaxSize {
				return Message{}, fmt.Errorf("message exceeds %d", d.MaxSize)
			}
			if bytes.HasPrefix(raw, []byte("8=")) && bytes.Contains(raw, []byte("35=")) && bytes.HasSuffix(raw, []byte{SOH}) {
				if bytes.Count(raw, []byte("8=")) > 0 && bytes.Contains(raw, []byte("10=")) {
					return Parse(raw, d.MaxSize)
				}
			}
		}
		if e != nil {
			detail := fmt.Sprintf("decoder stopped: %v", e)
			if len(raw) > 0 {
				detail = fmt.Sprintf("decoder stopped after %d bytes: %v", len(raw), e)
			}
			return Message{}, fmt.Errorf("%s", detail)
		}
	}
}
