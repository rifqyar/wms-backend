package event

import (
	"context"
)

// EventHandler adalah *signature* fungsi untuk memproses sebuah event yang masuk.
type EventHandler func(ctx context.Context, evt DomainEvent) error

// EventBus mendefinisikan kontrak untuk mendistribusikan domain event.
// Di arsitektur Modular Monolith lu saat ini, ini akan diimplementasikan
// sebagai In-Memory Dispatcher. Kalau nanti lu scale jadi Microservices,
// interface ini tinggal lu implementasikan ulang pakai Kafka atau RabbitMQ
// tanpa perlu ngubah logic di layer Usecase.
type EventBus interface {
	// Publish mengirimkan satu atau lebih event ke semua subscriber.
	Publish(ctx context.Context, events ...DomainEvent) error

	// Subscribe mendaftarkan sebuah handler untuk mendengarkan event_type tertentu.
	Subscribe(eventType string, handler EventHandler)
}
