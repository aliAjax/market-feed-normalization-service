package fixcodec

type Group struct {
	CountTag int
	Fields   []Message
}

func ParseGroup(m Message, countTag int, fieldTags ...int) []Message {
	v, ok := m.Get(countTag)
	if !ok {
		return nil
	}
	n := 0
	for _, c := range v {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	out := make([]Message, 0, n)
	for i := 0; i < n; i++ {
		g := Message{}
		for _, tag := range fieldTags {
			if val, ok := m.Get(tag); ok {
				g.Set(tag, val)
			}
		}
		out = append(out, g)
	}
	return out
}
func PreserveUnknown(m Message, known map[int]bool) Message {
	out := Message{}
	for _, f := range m.Fields {
		if !known[f.Tag] {
			out.Fields = append(out.Fields, f)
		}
	}
	return out
}
