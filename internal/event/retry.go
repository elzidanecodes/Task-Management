package event

import (
	"math"
	"time"
)

// RetryPolicy mendefinisikan strategi retry untuk handler yang gagal.
type RetryPolicy struct {
	MaxRetries   int           // Jumlah maksimal percobaan ulang
	InitialDelay time.Duration // Delay awal sebelum retry pertama
	MaxDelay     time.Duration // Delay maksimal (cap untuk exponential backoff)
	Multiplier   float64       // Pengali delay setiap retry (exponential)
}

// DefaultRetryPolicy berisi konfigurasi default yang production-safe.
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxRetries:   3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
	}
}

// DelayForAttempt menghitung delay untuk percobaan ke-n menggunakan exponential backoff.
// attempt dimulai dari 0.
func (rp RetryPolicy) DelayForAttempt(attempt int) time.Duration {
	delay := float64(rp.InitialDelay) * math.Pow(rp.Multiplier, float64(attempt))

	if delay > float64(rp.MaxDelay) {
		return rp.MaxDelay
	}

	return time.Duration(delay)
}

// DeadLetterHandler dipanggil saat event gagal setelah semua retry habis.
// Bisa digunakan untuk logging, alerting, atau simpan ke dead letter queue.
type DeadLetterHandler func(e Event, handlerErr error, attempts int)
