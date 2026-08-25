package normalizer

import "sync/atomic"

type Stats struct {
	Accepted   atomic.Uint64
	Conflicts  atomic.Uint64
	Gaps       atomic.Uint64
	Duplicates atomic.Uint64
}

func (s *Stats) Map() map[string]uint64 {
	return map[string]uint64{"accepted": s.Accepted.Load(), "conflicts": s.Conflicts.Load(), "gaps": s.Gaps.Load(), "duplicates": s.Duplicates.Load()}
}
