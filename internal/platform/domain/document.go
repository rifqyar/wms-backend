package domain

import (
	"time"

	"github.com/google/uuid"
)

// File represents an uploaded file.
// Table: document.files
type File struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID   uuid.UUID  `gorm:"type:uuid;not null"`
	FileName   string     `gorm:"type:varchar(255);not null"`
	FilePath   string     `gorm:"type:text;not null"`
	MimeType   string     `gorm:"type:varchar(100)"`
	FileSize   int64      `gorm:"type:bigint"`
	UploadedBy *uuid.UUID `gorm:"type:uuid"`
	UploadedAt time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (File) TableName() string { return "document.files" }

// Attachment links a file to a business entity.
// Table: document.attachments
type Attachment struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null"`
	ReferenceType string    `gorm:"type:varchar(50);not null"`
	ReferenceID   uuid.UUID `gorm:"type:uuid;not null"`
	FileID        uuid.UUID `gorm:"type:uuid;not null"`
	AttachedAt    time.Time `gorm:"type:timestamptz;default:now()"`
}

func (Attachment) TableName() string { return "document.attachments" }

// Label represents a label/barcode template.
// Table: document.labels
type Label struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID      uuid.UUID `gorm:"type:uuid;not null"`
	LabelCode     string    `gorm:"type:varchar(100);not null"`
	LabelTemplate []byte    `gorm:"type:jsonb;not null"`
	CreatedAt     time.Time `gorm:"type:timestamptz;default:now()"`
}

func (Label) TableName() string { return "document.labels" }

// GeneratedDocument represents a generated document (invoice, packing list, etc.).
// Table: document.generated_documents
type GeneratedDocument struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID  `gorm:"type:uuid;not null"`
	DocumentType string     `gorm:"type:varchar(100)"`
	ReferenceID  *uuid.UUID `gorm:"type:uuid"`
	FileID       *uuid.UUID `gorm:"type:uuid"`
	GeneratedAt  time.Time  `gorm:"type:timestamptz;default:now()"`
}

func (GeneratedDocument) TableName() string { return "document.generated_documents" }
