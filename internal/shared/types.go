// Package shared provides common domain types used across all WMS modules.
// These types enforce tenant and warehouse isolation at the type system level.
package shared

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ---- Strongly-Typed Identifiers ----------------------------------------

// TenantID is a strongly-typed tenant identifier backed by UUID.
type TenantID uuid.UUID

func NewTenantID() TenantID              { return TenantID(uuid.New()) }
func ParseTenantID(s string) TenantID    { id, _ := uuid.Parse(s); return TenantID(id) }
func (t TenantID) String() string        { return uuid.UUID(t).String() }
func (t TenantID) IsZero() bool          { return uuid.UUID(t) == uuid.Nil }
func (t TenantID) UUID() uuid.UUID       { return uuid.UUID(t) }

// Value implements driver.Valuer for database serialization.
func (t TenantID) Value() (driver.Value, error) {
	if t.IsZero() {
		return nil, nil
	}
	return uuid.UUID(t).String(), nil
}

// Scan implements sql.Scanner for database deserialization.
func (t *TenantID) Scan(src any) error {
	if src == nil {
		*t = TenantID(uuid.Nil)
		return nil
	}
	switch v := src.(type) {
	case string:
		id, err := uuid.Parse(v)
		if err != nil {
			return err
		}
		*t = TenantID(id)
	case []byte:
		id, err := uuid.ParseBytes(v)
		if err != nil {
			return err
		}
		*t = TenantID(id)
	default:
		return fmt.Errorf("shared: cannot scan %T into TenantID", src)
	}
	return nil
}

// WarehouseID is a strongly-typed warehouse identifier backed by UUID.
type WarehouseID uuid.UUID

func NewWarehouseID() WarehouseID              { return WarehouseID(uuid.New()) }
func ParseWarehouseID(s string) WarehouseID    { id, _ := uuid.Parse(s); return WarehouseID(id) }
func (w WarehouseID) String() string           { return uuid.UUID(w).String() }
func (w WarehouseID) IsZero() bool             { return uuid.UUID(w) == uuid.Nil }
func (w WarehouseID) UUID() uuid.UUID          { return uuid.UUID(w) }

func (w WarehouseID) Value() (driver.Value, error) {
	if w.IsZero() {
		return nil, nil
	}
	return uuid.UUID(w).String(), nil
}

func (w *WarehouseID) Scan(src any) error {
	if src == nil {
		*w = WarehouseID(uuid.Nil)
		return nil
	}
	switch v := src.(type) {
	case string:
		id, err := uuid.Parse(v)
		if err != nil {
			return err
		}
		*w = WarehouseID(id)
	case []byte:
		id, err := uuid.ParseBytes(v)
		if err != nil {
			return err
		}
		*w = WarehouseID(id)
	default:
		return fmt.Errorf("shared: cannot scan %T into WarehouseID", src)
	}
	return nil
}

// UserID is a strongly-typed user identifier backed by UUID.
type UserID uuid.UUID

func NewUserID() UserID              { return UserID(uuid.New()) }
func ParseUserID(s string) UserID    { id, _ := uuid.Parse(s); return UserID(id) }
func (u UserID) String() string      { return uuid.UUID(u).String() }
func (u UserID) IsZero() bool        { return uuid.UUID(u) == uuid.Nil }
func (u UserID) UUID() uuid.UUID     { return uuid.UUID(u) }

func (u UserID) Value() (driver.Value, error) {
	if u.IsZero() {
		return nil, nil
	}
	return uuid.UUID(u).String(), nil
}

func (u *UserID) Scan(src any) error {
	if src == nil {
		*u = UserID(uuid.Nil)
		return nil
	}
	switch v := src.(type) {
	case string:
		id, err := uuid.Parse(v)
		if err != nil {
			return err
		}
		*u = UserID(id)
	case []byte:
		id, err := uuid.ParseBytes(v)
		if err != nil {
			return err
		}
		*u = UserID(id)
	default:
		return fmt.Errorf("shared: cannot scan %T into UserID", src)
	}
	return nil
}

// ---- JSONB Value Object ------------------------------------------------

// JSONB wraps json.RawMessage for GORM JSONB column mapping.
type JSONB json.RawMessage

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	if len(j) == 0 {
		return "{}", nil
	}
	s := string(j)
	if s == "" || s == "null" {
		return "{}", nil
	}
	return s, nil
}

func (j *JSONB) Scan(src any) error {
	if src == nil {
		*j = nil
		return nil
	}
	switch v := src.(type) {
	case []byte:
		cp := make([]byte, len(v))
		copy(cp, v)
		*j = cp
	case string:
		*j = []byte(v)
	default:
		return fmt.Errorf("shared: cannot scan %T into JSONB", src)
	}
	return nil
}

func (j JSONB) MarshalJSON() ([]byte, error) {
	if len(j) == 0 {
		return []byte("null"), nil
	}
	return []byte(j), nil
}

func (j *JSONB) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*j = nil
		return nil
	}
	cp := make([]byte, len(data))
	copy(cp, data)
	*j = cp
	return nil
}

// ---- Money Value Object ------------------------------------------------

// Money represents a monetary amount with currency.
type Money struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"` // ISO 4217, e.g. "USD", "IDR"
}

// ---- Quantity Value Object ---------------------------------------------

// Quantity represents a measurable amount with a unit of measure.
type Quantity struct {
	Value float64 `json:"value"`
	UOM   string  `json:"uom"` // e.g. "PCS", "KG", "LITER", "M2"
}

// Add returns the sum of two quantities (same UOM required).
func (q Quantity) Add(other Quantity) Quantity {
	return Quantity{Value: q.Value + other.Value, UOM: q.UOM}
}

// Sub returns the difference. Caller must validate non-negative results.
func (q Quantity) Sub(other Quantity) Quantity {
	return Quantity{Value: q.Value - other.Value, UOM: q.UOM}
}

func (q Quantity) IsZero() bool    { return q.Value == 0 }
func (q Quantity) IsNegative() bool { return q.Value < 0 }

// ---- Address Value Object ----------------------------------------------

// Address represents a physical address used in shipments and warehouse locations.
type Address struct {
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"` // ISO 3166-1 alpha-2
}

// ---- Timestamp Helpers -------------------------------------------------

// NowUTC returns the current time in UTC.
func NowUTC() time.Time {
	return time.Now().UTC()
}

// TimePtr returns a pointer to the given time.
func TimePtr(t time.Time) *time.Time {
	return &t
}
