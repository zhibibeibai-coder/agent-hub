package orchestrator

import "sync/atomic"

type nodeAttemptCounter struct {
	value atomic.Int64
}

func (c *nodeAttemptCounter) Add() {
	if c != nil {
		c.value.Add(1)
	}
}

func (c *nodeAttemptCounter) Count() int {
	if c == nil {
		return 0
	}
	return int(c.value.Load())
}
