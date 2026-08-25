package service

import (
	"fmt"
	"sync/atomic"
	"time"
)

type IDGenerator struct {
	sequence atomic.Uint64
	prefix   string
	now      func() time.Time
}

func NewIDGenerator(prefix string, now func() time.Time) *IDGenerator {
	return &IDGenerator{prefix: prefix, now: now}
}

func (g *IDGenerator) Next(kind string) string {
	value := g.sequence.Add(1)
	return fmt.Sprintf("%s-%s-%d-%04d", g.prefix, kind, g.now().UTC().UnixNano(), value)
}

func (g *IDGenerator) Snapshot() uint64 { return g.sequence.Load() }

func (g *IDGenerator) Prefix() string { return g.prefix }
