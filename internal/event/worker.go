package event

import (
	"context"
	"log"
	"sync"
)

const defaultWorkerCount = 3

// Worker adalah consumer pool yang membaca event dari Bus dan dispatch ke handler.
// Tanggung jawab Worker:
//   - Subscribe handler ke EventType
//   - Jalankan N goroutine sebagai consumer
//   - Dispatch event ke registered handler
type Worker struct {
	bus        Bus
	handlers   map[EventType][]Handler
	mu         sync.RWMutex
	numWorkers int
	wg         sync.WaitGroup
}

// WorkerOption untuk konfigurasi Worker (functional options pattern).
type WorkerOption func(*Worker)

// WithWorkerCount mengatur jumlah consumer goroutine.
func WithWorkerCount(n int) WorkerOption {
	return func(w *Worker) {
		w.numWorkers = n
	}
}

// NewWorker membuat Worker baru. Belum start sampai Start() dipanggil.
func NewWorker(bus Bus, opts ...WorkerOption) *Worker {
	w := &Worker{
		bus:        bus,
		handlers:   make(map[EventType][]Handler),
		numWorkers: defaultWorkerCount,
	}

	for _, opt := range opts {
		opt(w)
	}

	return w
}

// Subscribe mendaftarkan handler untuk EventType tertentu.
// Panggil sebelum Start(). Thread-safe.
func (w *Worker) Subscribe(eventType EventType, handler Handler) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.handlers[eventType] = append(w.handlers[eventType], handler)
	log.Printf("[WORKER] subscribed: type=%s (total_handlers=%d)", eventType, len(w.handlers[eventType]))
}

// Start memulai N goroutine yang consume event dari Bus.
// Non-blocking — goroutine berjalan di background.
func (w *Worker) Start(ctx context.Context) {
	for i := range w.numWorkers {
		w.wg.Add(1)
		go w.run(ctx, i)
	}
	log.Printf("[WORKER] started %d workers", w.numWorkers)
}

// Stop menunggu semua worker goroutine selesai.
// Panggil bus.Close() terlebih dahulu agar channel tertutup dan worker berhenti.
func (w *Worker) Stop() {
	w.wg.Wait()
	log.Println("[WORKER] all workers stopped")
}

// run adalah loop utama setiap worker goroutine.
// Membaca dari bus.Events() channel sampai channel ditutup.
func (w *Worker) run(ctx context.Context, id int) {
	defer w.wg.Done()
	log.Printf("[WORKER-%d] started", id)

	for e := range w.bus.Events() {
		log.Printf("[WORKER-%d] processing: type=%s id=%s", id, e.Type, e.ID)
		w.dispatch(ctx, e)
	}

	log.Printf("[WORKER-%d] stopped", id)
}

// dispatch menjalankan semua handler yang terdaftar untuk EventType dari event.
func (w *Worker) dispatch(ctx context.Context, e Event) {
	w.mu.RLock()
	handlers, exists := w.handlers[e.Type]
	w.mu.RUnlock()

	if !exists || len(handlers) == 0 {
		log.Printf("[WORKER] no handler for: type=%s id=%s", e.Type, e.ID)
		return
	}

	for _, h := range handlers {
		if err := h(ctx, e); err != nil {
			log.Printf("[WORKER] handler error: type=%s id=%s err=%v", e.Type, e.ID, err)
			// Retry logic akan ditambahkan di Step 5
		}
	}
}
