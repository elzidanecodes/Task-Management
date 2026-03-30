package event

import "context"

// Handler adalah function yang akan dieksekusi saat event diterima.
// Jika return error, event bisa di-retry oleh worker (nanti).
type Handler func(ctx context.Context, e Event) error

// Bus adalah interface utama event system.
// Semua implementasi (in-memory, Redis, Kafka) harus implement ini.
type Bus interface {
	// Publish mengirim event ke queue untuk diproses secara async.
	Publish(ctx context.Context, e Event) error

	// Subscribe mendaftarkan handler untuk EventType tertentu.
	// Bisa ada multiple handler untuk satu EventType.
	Subscribe(eventType EventType, handler Handler)

	// Close membersihkan resources dan menghentikan processing.
	Close() error
}
