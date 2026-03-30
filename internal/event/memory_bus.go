package event

import (
	"context"
	"log"
	"sync"
)

const defaultBufferSize = 256

// MemoryBus adalah implementasi in-memory dari Bus interface.
// Menggunakan Go channel sebagai event queue dan goroutine sebagai consumer.
type MemoryBus struct {
	queue      chan Event
	handlers   map[EventType][]Handler
	mu         sync.RWMutex
	wg         sync.WaitGroup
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

// NewMemoryBus membuat instance MemoryBus baru dan langsung mulai processing.
func NewMemoryBus(opts ...MemoryBusOption) *MemoryBus {
	mb := &MemoryBus{
		handlers:   make(map[EventType][]Handler),
		closed:     make(chan struct{}),
		bufferSize: defaultBufferSize,
	}

	for _, opt := range opts {
		opt(mb)
	}

	mb.queue = make(chan Event, mb.bufferSize)

	// Start consumer goroutine
	mb.wg.Add(1)
	go mb.processEvents()

	return mb
}

// Publish mengirim event ke internal queue.
// Non-blocking selama buffer belum penuh.
func (mb *MemoryBus) Publish(ctx context.Context, e Event) error {
	select {
	case <-mb.closed:
		return ErrBusClosed
	case mb.queue <- e:
		log.Printf("[EVENT] published: type=%s id=%s", e.Type, e.ID)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Subscribe mendaftarkan handler untuk EventType tertentu.
// Thread-safe, bisa dipanggil dari goroutine manapun.
func (mb *MemoryBus) Subscribe(eventType EventType, handler Handler) {
	mb.mu.Lock()
	defer mb.mu.Unlock()
	mb.handlers[eventType] = append(mb.handlers[eventType], handler)
	log.Printf("[EVENT] subscribed: type=%s (total_handlers=%d)", eventType, len(mb.handlers[eventType]))
}

// Close menghentikan processing dan menunggu semua event selesai diproses.
func (mb *MemoryBus) Close() error {
	close(mb.closed)
	close(mb.queue)
	mb.wg.Wait()
	log.Println("[EVENT] bus closed")
	return nil
}

// processEvents adalah consumer loop yang berjalan di background goroutine.
// Membaca event dari queue dan dispatch ke semua registered handler.
func (mb *MemoryBus) processEvents() {
	defer mb.wg.Done()

	for e := range mb.queue {
		mb.dispatch(e)
	}
}

// dispatch menjalankan semua handler yang terdaftar untuk EventType dari event.
func (mb *MemoryBus) dispatch(e Event) {
	mb.mu.RLock()
	handlers, exists := mb.handlers[e.Type]
	mb.mu.RUnlock()

	if !exists || len(handlers) == 0 {
		log.Printf("[EVENT] no handler for: type=%s id=%s", e.Type, e.ID)
		return
	}

	for _, h := range handlers {
		if err := h(context.Background(), e); err != nil {
			log.Printf("[EVENT] handler error: type=%s id=%s err=%v", e.Type, e.ID, err)
			// Retry logic akan ditambahkan nanti
		}
	}
}
