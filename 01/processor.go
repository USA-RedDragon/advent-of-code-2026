package main

import (
	"fmt"
	"math"
)

const BATCH_SIZE = 4096

func NewProcessor() *Processor {
	return &Processor{counts: make([]uint32, 1<<20)}
}

type Processor struct {
	topHits [3][2]int
	counts  []uint32
	ids     [BATCH_SIZE]uint32
	n       int
}

func (p *Processor) Process(s []byte, line int) (err error) {
	v, ok := parseID(s)
	if !ok {
		return fmt.Errorf("%q: failed to parse id", s)
	}
	if int(v) >= len(p.counts) {
		p.grow(int(v) + 1)
	}
	p.ids[p.n] = uint32(v)
	if p.n++; p.n == BATCH_SIZE {
		p.flush()
	}
	return nil
}

func (p *Processor) grow(need int) {
	size := len(p.counts)
	for size < need {
		size *= 2
	}
	c := make([]uint32, size)
	copy(c, p.counts)
	p.counts = c
}

func (p *Processor) flush() {
	for _, id := range p.ids[:p.n] {
		p.counts[id]++
		if ct := int(p.counts[id]); ct > p.topHits[2][1] {
			p.updateTop(int(id), ct)
		}
	}
	p.n = 0
}

func parseID(b []byte) (uint32, bool) {
	if len(b) == 0 || len(b) > 10 {
		return 0, false
	}
	var v uint64
	for _, c := range b {
		d := c - '0'
		if d > 9 {
			return 0, false
		}
		v = v*10 + uint64(d)
	}
	return uint32(v), v <= math.MaxUint32
}

// Update the top N positions, placing val and ct in the current N position
func (p *Processor) updateTop(val int, ct int) {
	pos := 2
	for i := 0; i < 3; i++ {
		if p.topHits[i][0] == val && p.topHits[i][1] > 0 {
			pos = i
			break
		}
	}
	p.topHits[pos] = [2]int{val, ct}
	for pos > 0 && p.topHits[pos][1] > p.topHits[pos-1][1] {
		p.topHits[pos], p.topHits[pos-1] = p.topHits[pos-1], p.topHits[pos]
		pos--
	}
}

func (p *Processor) Answer() string {
	p.flush()
	return fmt.Sprintf("Top IDs: %v, %v, %v\n", p.topHits[0][0], p.topHits[1][0], p.topHits[2][0]) +
		fmt.Sprintf("Counts: %v, %v, %v\n", p.topHits[0][1], p.topHits[1][1], p.topHits[2][1]) +
		fmt.Sprintf("Answer: %v", p.topHits[0][0]*p.topHits[1][0]*p.topHits[2][0])
}
