package event

import "errors"

var (
	// ErrBusClosed dikembalikan saat Publish dipanggil setelah bus di-Close.
	ErrBusClosed = errors.New("event bus is closed")
)
