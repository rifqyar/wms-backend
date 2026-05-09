package domain

import (
	"time"

	"github.com/google/uuid"
)

// ---- Subscription Status -----------------------------------------------

type SubscriptionStatus int16

const (
	SubscriptionActive    SubscriptionStatus = 1
	SubscriptionSuspended SubscriptionStatus = 2
	SubscriptionCancelled SubscriptionStatus = 3
)

type BillingInvoiceStatus int16

const (
	BillingInvoiceDraft   BillingInvoiceStatus = 0
	BillingInvoiceIssued  BillingInvoiceStatus = 1
	BillingInvoicePaid    BillingInvoiceStatus = 2
	BillingInvoiceOverdue BillingInvoiceStatus = 3
)

type BillingPaymentStatus int16

const (
	BillingPaymentPending  BillingPaymentStatus = 0
	BillingPaymentPaid     BillingPaymentStatus = 1
	BillingPaymentRefunded BillingPaymentStatus = 2
)

// Subscription represents a tenant's subscription plan.
// Table: billing.subscriptions
type Subscription struct {
	ID                 uuid.UUID          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID          `gorm:"type:uuid;not null"`
	PlanCode           string             `gorm:"type:varchar(50);not null"`
	SubscriptionStatus SubscriptionStatus `gorm:"type:smallint;default:1"`
	StartDate          time.Time          `gorm:"type:date;not null"`
	EndDate            *time.Time         `gorm:"type:date"`
	CreatedAt          time.Time          `gorm:"type:timestamptz;default:now()"`
}

func (Subscription) TableName() string { return "billing.subscriptions" }

// Invoice represents a billing invoice.
// Table: billing.invoices
type Invoice struct {
	ID            uuid.UUID            `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID            `gorm:"type:uuid;not null"`
	InvoiceNo     string               `gorm:"type:varchar(50);not null"`
	InvoiceStatus BillingInvoiceStatus `gorm:"type:smallint;default:0"`
	TotalAmount   float64              `gorm:"type:numeric(18,4);not null"`
	DueDate       *time.Time           `gorm:"type:date"`
	CreatedAt     time.Time            `gorm:"type:timestamptz;default:now()"`

	Items []InvoiceItem `gorm:"foreignKey:InvoiceID"`
}

func (Invoice) TableName() string { return "billing.invoices" }

// InvoiceItem represents a line in an invoice.
// Table: billing.invoice_items
type InvoiceItem struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	InvoiceID   uuid.UUID `gorm:"type:uuid;not null"`
	Description string    `gorm:"type:text"`
	Qty         float64   `gorm:"type:numeric(18,4)"`
	UnitPrice   float64   `gorm:"type:numeric(18,4)"`
	Subtotal    float64   `gorm:"type:numeric(18,4)"`
}

func (InvoiceItem) TableName() string { return "billing.invoice_items" }

// Payment represents a payment against an invoice.
// Table: billing.payments
type Payment struct {
	ID            uuid.UUID            `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID            `gorm:"type:uuid;not null"`
	InvoiceID     uuid.UUID            `gorm:"type:uuid;not null"`
	PaymentMethod string               `gorm:"type:varchar(50)"`
	PaidAmount    float64              `gorm:"type:numeric(18,4)"`
	PaymentStatus BillingPaymentStatus `gorm:"type:smallint;default:0"`
	PaidAt        *time.Time           `gorm:"type:timestamptz"`
}

func (Payment) TableName() string { return "billing.payments" }

// UsageMeter tracks resource usage for metered billing.
// Table: billing.usage_meters
type UsageMeter struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID   uuid.UUID  `gorm:"type:uuid;not null"`
	UsageType  string     `gorm:"type:varchar(100)"`
	UsageValue float64    `gorm:"type:numeric(18,4)"`
	UsageDate  *time.Time `gorm:"type:date"`
}

func (UsageMeter) TableName() string { return "billing.usage_meters" }
