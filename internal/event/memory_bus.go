package event

import (
	"context"
	"log"
)

const defaultBufferSize = 256

// MemoryBus adalah implementasi in-memory dari Bus interface.
// Pure queue — hanya buffer event di channel, tidak dispatch ke handler.
type MemoryBus struct {
	queue      chan Event
	closed     chan struct{}
	bufferSize int
}

// MemoryBusOption untuk konfigurasi MemoryBus (functional options pattern).
type MemoryBusOption func(*MemoryBus)

// WithBufferSize mengatur ukuran buffer channel.
func WithBufferSize(size int) MemoryBusOption {
	return func(mb *MemoryBus) {
		mb.bufferSize = size
	}
}

// NewMemoryBus membuat instance MemoryBus baru.
func NewMemoryBus(opts ...MemoryBusOption) *MemoryBus {
	mb := &MemoryBus{
		closed:     make(chan struct{}),
		bufferSize: defaultBufferSize,
	}

	for _, opt := range opts {
		opt(mb)
	}

	mb.queue = make(chan Event, mb.bufferSize)

	log.Printf("[EVENT-BUS] started (buffer_size=%d)", mb.bufferSize)
	return mb
}

// Publish mengirim event ke internal queue.
// Non-blocking selama buffer belum penuh.
func (mb *MemoryBus) Publish(ctx context.Context, e Event) error {
	select {
	case <-mb.closed:
		return ErrBusClosed
	case mb.queue <- e:
		log.Printf("[EVENT-BUS] published: type=%s id=%s", e.Type, e.ID)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Events mengembalikan read-only channel untuk dikonsumsi oleh Worker.
func (mb *MemoryBus) Events() <-chan Event {
	return mb.queue
}

// Close menutup queue. Worker yang membaca dari Events() akan berhenti.
func (mb *MemoryBus) Close() error {
	close(mb.closed)
	close(mb.queue)
	log.Println("[EVENT-BUS] closed")
	return nil
}
