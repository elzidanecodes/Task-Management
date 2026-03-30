package event

import "context"

// Handler adalah function yang akan dieksekusi saat event diterima.
// Jika return error, event bisa di-retry oleh worker.
type Handler func(ctx context.Context, e Event) error

// Bus adalah interface untuk event queue.
// Tanggung jawab Bus HANYA: buffer event dan expose channel untuk consumer.
// Dispatch ke handler dilakukan oleh Worker (separation of concerns).
type Bus interface {
	// Publish mengirim event ke queue.
	Publish(ctx context.Context, e Event) error

	// Events mengembalikan read-only channel untuk dikonsumsi oleh Worker.
	Events() <-chan Event

	// Close menutup queue dan membersihkan resources.
	Close() error
}
