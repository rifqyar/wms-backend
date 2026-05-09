package domain

// Permission is a fine-grained access right (module:action).
type Permission struct {
	ID          string `gorm:"type:uuid;primaryKey"`
	Code        string `gorm:"type:varchar(150);uniqueIndex"` // e.g. "inventory:read"
	Module      string `gorm:"type:varchar(100)"`
	Action      string `gorm:"type:varchar(50)"`
	Description string `gorm:"type:text"`
}

// TableName sets the GORM table name mengarah ke schema auth.
func (Permission) TableName() string { return "auth.permissions" }
