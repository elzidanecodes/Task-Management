package event

import (
	"context"
	"log"
	"sync"
	"time"
)

const defaultWorkerCount = 3

// Worker adalah consumer pool yang membaca event dari Bus dan dispatch ke handler.
// Tanggung jawab Worker:
//   - Subscribe handler ke EventType
//   - Jalankan N goroutine sebagai consumer
//   - Dispatch event ke registered handler
//   - Retry failed handlers dengan exponential backoff
type Worker struct {
	bus               Bus
	handlers          map[EventType][]Handler
	mu                sync.RWMutex
	numWorkers        int
	wg                sync.WaitGroup
	retryPolicy       RetryPolicy
	deadLetterHandler DeadLetterHandler
}

// WorkerOption untuk konfigurasi Worker (functional options pattern).
type WorkerOption func(*Worker)

// WithWorkerCount mengatur jumlah consumer goroutine.
func WithWorkerCount(n int) WorkerOption {
	return func(w *Worker) {
		w.numWorkers = n
	}
}

// WithRetryPolicy mengatur retry policy untuk failed handlers.
func WithRetryPolicy(rp RetryPolicy) WorkerOption {
	return func(w *Worker) {
		w.retryPolicy = rp
	}
}

// WithDeadLetterHandler mengatur callback untuk event yang gagal setelah semua retry.
func WithDeadLetterHandler(dlh DeadLetterHandler) WorkerOption {
	return func(w *Worker) {
		w.deadLetterHandler = dlh
	}
}

// NewWorker membuat Worker baru. Belum start sampai Start() dipanggil.
func NewWorker(bus Bus, opts ...WorkerOption) *Worker {
	w := &Worker{
		bus:         bus,
		handlers:    make(map[EventType][]Handler),
		numWorkers:  defaultWorkerCount,
		retryPolicy: DefaultRetryPolicy(),
		deadLetterHandler: func(e Event, err error, attempts int) {
			log.Printf("[DEAD-LETTER] event permanently failed: type=%s id=%s attempts=%d err=%v",
				e.Type, e.ID, attempts, err)
		},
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
	log.Printf("[WORKER] started %d workers (max_retries=%d)", w.numWorkers, w.retryPolicy.MaxRetries)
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
// Setiap handler yang gagal akan di-retry sesuai RetryPolicy.
func (w *Worker) dispatch(ctx context.Context, e Event) {
	w.mu.RLock()
	handlers, exists := w.handlers[e.Type]
	w.mu.RUnlock()

	if !exists || len(handlers) == 0 {
		log.Printf("[WORKER] no handler for: type=%s id=%s", e.Type, e.ID)
		return
	}

	for _, h := range handlers {
		w.executeWithRetry(ctx, e, h)
	}
}

// executeWithRetry menjalankan handler dengan retry logic.
// Menggunakan exponential backoff dari RetryPolicy.
func (w *Worker) executeWithRetry(ctx context.Context, e Event, h Handler) {
	var lastErr error

	for attempt := 0; attempt <= w.retryPolicy.MaxRetries; attempt++ {
		// Delay sebelum retry (skip delay untuk attempt pertama)
		if attempt > 0 {
			delay := w.retryPolicy.DelayForAttempt(attempt - 1)
			log.Printf("[WORKER] retrying: type=%s id=%s attempt=%d/%d delay=%v",
				e.Type, e.ID, attempt, w.retryPolicy.MaxRetries, delay)

			select {
			case <-time.After(delay):
			case <-ctx.Done():
				log.Printf("[WORKER] retry cancelled: type=%s id=%s err=%v", e.Type, e.ID, ctx.Err())
				return
			}
		}

		lastErr = h(ctx, e)
		if lastErr == nil {
			return // Success
		}

		log.Printf("[WORKER] handler failed: type=%s id=%s attempt=%d err=%v",
			e.Type, e.ID, attempt, lastErr)
	}

	// Semua retry habis — kirim ke dead letter
	totalAttempts := w.retryPolicy.MaxRetries + 1
	if w.deadLetterHandler != nil {
		w.deadLetterHandler(e, lastErr, totalAttempts)
	}
}
