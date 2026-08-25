package fixcodec

import (
	"strconv"
	"strings"
)

func (m Message) String() string {
	p := make([]string, 0, len(m.Fields))
	for _, f := range m.Fields {
		p = append(p, strconv.Itoa(f.Tag)+"="+f.Value)
	}
	return strings.Join(p, "|")
}
