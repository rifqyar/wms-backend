package domain

import (
	"time"

	"github.com/google/uuid"
)

// ---- Queue Status ------------------------------------------------------

type QueueStatus int16

const (
	QueueStatusPending QueueStatus = 0
	QueueStatusSent    QueueStatus = 1
	QueueStatusFailed  QueueStatus = 2
)

// ---- Template Type -----------------------------------------------------

type TemplateType int16

const (
	TemplateTypeEmail     TemplateType = 1
	TemplateTypeSMS       TemplateType = 2
	TemplateTypeWhatsApp  TemplateType = 3
	TemplateTypePush      TemplateType = 4
)

// NotificationTemplate defines a reusable notification template.
// Table: notification.templates
type NotificationTemplate struct {
	ID           uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID    `gorm:"type:uuid;not null"`
	TemplateCode string       `gorm:"type:varchar(100);not null"`
	TemplateType TemplateType `gorm:"type:smallint;not null"`
	Subject      string       `gorm:"type:text"`
	Body         string       `gorm:"type:text;not null"`
	CreatedAt    time.Time    `gorm:"type:timestamptz;default:now()"`
}

func (NotificationTemplate) TableName() string { return "notification.templates" }

// EmailQueue stores outbound emails for async delivery.
// Table: notification.email_queue
type EmailQueue struct {
	ID             uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID       uuid.UUID   `gorm:"type:uuid;not null"`
	RecipientEmail string      `gorm:"type:varchar(255);not null"`
	Subject        string      `gorm:"type:text;not null"`
	Body           string      `gorm:"type:text;not null"`
	QueueStatus    QueueStatus `gorm:"type:smallint;default:0"`
	RetryCount     int         `gorm:"default:0"`
	CreatedAt      time.Time   `gorm:"type:timestamptz;default:now()"`
}

func (EmailQueue) TableName() string { return "notification.email_queue" }

// WhatsAppQueue stores outbound WhatsApp messages.
// Table: notification.whatsapp_queue
type WhatsAppQueue struct {
	ID          uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID   `gorm:"type:uuid;not null"`
	PhoneNumber string      `gorm:"type:varchar(30);not null"`
	Message     string      `gorm:"type:text;not null"`
	QueueStatus QueueStatus `gorm:"type:smallint;default:0"`
	RetryCount  int         `gorm:"default:0"`
	CreatedAt   time.Time   `gorm:"type:timestamptz;default:now()"`
}

func (WhatsAppQueue) TableName() string { return "notification.whatsapp_queue" }

// PushNotification stores in-app push notifications.
// Table: notification.push_notifications
type PushNotification struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID  uuid.UUID `gorm:"type:uuid;not null"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"`
	Title     string    `gorm:"type:text;not null"`
	Message   string    `gorm:"type:text;not null"`
	IsRead    bool      `gorm:"default:false"`
	CreatedAt time.Time `gorm:"type:timestamptz;default:now()"`
}

func (PushNotification) TableName() string { return "notification.push_notifications" }

// SMSQueue stores outbound SMS messages.
// Table: notification.sms_queue
type SMSQueue struct {
	ID          uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID   `gorm:"type:uuid;not null"`
	PhoneNumber string      `gorm:"type:varchar(30);not null"`
	Message     string      `gorm:"type:text;not null"`
	QueueStatus QueueStatus `gorm:"type:smallint;default:0"`
	RetryCount  int         `gorm:"default:0"`
	CreatedAt   time.Time   `gorm:"type:timestamptz;default:now()"`
}

func (SMSQueue) TableName() string { return "notification.sms_queue" }
