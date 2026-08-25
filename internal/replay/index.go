package replay

import (
	"sort"
	"time"
)

type IndexEntry struct {
	Segment           string
	From, To          time.Time
	FirstSeq, LastSeq uint64
}
type Index struct{ Entries []IndexEntry }

func (i *Index) Add(v IndexEntry) {
	i.Entries = append(i.Entries, v)
	sort.Slice(i.Entries, func(a, b int) bool { return i.Entries[a].From.Before(i.Entries[b].From) })
}
func (i *Index) Find(t time.Time) []IndexEntry {
	o := []IndexEntry{}
	for _, v := range i.Entries {
		if !t.Before(v.From) && !t.After(v.To) {
			o = append(o, v)
		}
	}
	return o
}
