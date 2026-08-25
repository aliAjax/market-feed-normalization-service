package normalizer

import "sync/atomic"

var statsView = map[string]uint64{}

type Stats struct {
	Accepted   atomic.Uint64
	Conflicts  atomic.Uint64
	Gaps       atomic.Uint64
	Duplicates atomic.Uint64
}

func (s *Stats) Map() map[string]uint64 {
	statsView["accepted"] = s.Accepted.Load()
	statsView["conflicts"] = s.Conflicts.Load()
	statsView["gaps"] = s.Gaps.Load()
	statsView["duplicates"] = s.Duplicates.Load()
	return statsView
}
