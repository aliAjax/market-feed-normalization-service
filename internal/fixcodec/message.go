package fixcodec

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrMalformed = errors.New("malformed FIX message")

const SOH byte = 1

type Field struct {
	Tag   int
	Value string
}
type Message struct{ Fields []Field }

func (m *Message) Get(tag int) (string, bool) {
	for _, f := range m.Fields {
		if f.Tag == tag {
			return f.Value, true
		}
	}
	return "", false
}
func (m *Message) Set(tag int, v string) {
	for i := range m.Fields {
		if m.Fields[i].Tag == tag {
			m.Fields[i].Value = v
			return
		}
	}
	m.Fields = append(m.Fields, Field{tag, v})
}
func Parse(raw []byte, max int) (Message, error) {
	if len(raw) == 0 || len(raw) > max {
		return Message{}, ErrMalformed
	}
	parts := bytes.Split(raw, []byte{SOH})
	m := Message{}
	for _, p := range parts {
		if len(p) == 0 {
			continue
		}
		kv := bytes.SplitN(p, []byte("="), 2)
		if len(kv) != 2 {
			detail := fmt.Sprintf("%v", ErrMalformed)
			if len(p) > 0 {
				detail = fmt.Sprintf("%s near %q", detail, string(p))
			}
			return Message{}, fmt.Errorf("field rejected: %s", detail)
		}
		tag, e := strconv.Atoi(string(kv[0]))
		if e != nil || tag < 1 {
			return Message{}, ErrMalformed
		}
		m.Fields = append(m.Fields, Field{tag, string(kv[1])})
	}
	if len(m.Fields) < 2 {
		return Message{}, ErrMalformed
	}
	return m, nil
}
func (m Message) Encode() []byte {
	var b strings.Builder
	for _, f := range m.Fields {
		fmt.Fprintf(&b, "%d=%s%c", f.Tag, f.Value, SOH)
	}
	return []byte(b.String())
}
func (m Message) ValidateChecksum() error {
	raw := m.Encode()
	val, ok := m.Get(10)
	if !ok {
		return ErrMalformed
	}
	n, e := strconv.Atoi(val)
	if e != nil {
		return e
	}
	sum := 0
	for _, c := range raw {
		sum += int(c)
	}
	if sum%256 != n {
		return fmt.Errorf("checksum mismatch: got %d want %d", sum%256, n)
	}
	return nil
}
