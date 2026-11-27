// Package dice implements named RNG streams. The core declares the Dice
// interface, but math/rand lives here: core must stay free of dice.
package dice

import (
	"hash/fnv"
	"math/rand"
)

// Source hands out independent streams from a single seed. A stream named name
// is seeded with hash(seed, name), so adding a roll in one subsystem does not
// shift the sequence in another.
type Source struct {
	seed    int64
	streams map[string]*Stream
}

func NewSource(seed int64) *Source {
	return &Source{seed: seed, streams: map[string]*Stream{}}
}

// Stream returns the stream with the given name, creating it on first use.
// A repeated call with the same name returns the same stream, not a new one.
func (s *Source) Stream(name string) *Stream {
	if st, ok := s.streams[name]; ok {
		return st
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(name))
	st := &Stream{r: rand.New(rand.NewSource(s.seed ^ int64(h.Sum64())))}
	s.streams[name] = st
	return st
}

type Stream struct{ r *rand.Rand }

func (s *Stream) D20() int { return s.r.Intn(20) + 1 }

func (s *Stream) Roll(n, sides int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += s.r.Intn(sides) + 1
	}
	return total
}

// FixedDice substitutes given values — for tests where the roll must be known
// in advance. Once the list is exhausted it repeats the last value.
type FixedDice struct {
	values []int
	i      int
}

func Fixed(values ...int) *FixedDice { return &FixedDice{values: values} }

func (f *FixedDice) D20() int {
	if len(f.values) == 0 {
		return 10
	}
	v := f.values[f.i]
	if f.i < len(f.values)-1 {
		f.i++
	}
	return v
}

func (f *FixedDice) Roll(n, sides int) int { return f.D20() }
