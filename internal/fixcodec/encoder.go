package fixcodec

import "strconv"

func Build(msgType, sender, target string, seq int, body map[int]string) Message {
	m := Message{Fields: []Field{{8, "FIX.4.4"}, {35, msgType}, {49, sender}, {56, target}, {34, strconv.Itoa(seq)}}}
	for k, v := range body {
		m.Set(k, v)
	}
	sum := 0
	for _, c := range m.Encode() {
		sum += int(c)
	}
	m.Set(10, strconv.Itoa(sum%256))
	return m
}
func AdminHeartbeat(sender, target string, seq int) Message {
	return Build("0", sender, target, seq, nil)
}
