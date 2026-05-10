package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// DockAppointment represents a scheduled dock reservation.
// Table: wms.wms_dock_appointments
type DockAppointment struct {
	ID                uuid.UUID         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID          uuid.UUID         `gorm:"type:uuid;not null"`
	WarehouseID       uuid.UUID         `gorm:"type:uuid;not null"`
	DockID            uuid.UUID         `gorm:"type:uuid;not null"`
	InboundHeaderID   *uuid.UUID        `gorm:"type:uuid"`
	AppointmentNo     string            `gorm:"type:varchar(50);not null"`
	AppointmentStatus AppointmentStatus `gorm:"type:smallint;not null;default:0"`
	AppointmentType   AppointmentType   `gorm:"type:smallint;not null;default:1"`
	ScheduledStart    time.Time         `gorm:"type:timestamptz;not null"`
	ScheduledEnd      time.Time         `gorm:"type:timestamptz;not null"`
	CarrierName       string            `gorm:"type:varchar(100)"`
	VehicleNo         string            `gorm:"type:varchar(50)"`
	DriverName        string            `gorm:"type:varchar(100)"`
	DriverPhone       string            `gorm:"type:varchar(30)"`
	Notes             string            `gorm:"type:text"`
	CreatedBy         *uuid.UUID        `gorm:"type:uuid"`
	CreatedAt         time.Time         `gorm:"type:timestamptz;default:now()"`

	// Associations
	Dock *Dock `gorm:"foreignKey:DockID"`
}

func (DockAppointment) TableName() string { return "wms.wms_dock_appointments" }

// OverlapsWith checks if this appointment overlaps with a given time window.
func (a *DockAppointment) OverlapsWith(start, end time.Time) bool {
	return a.ScheduledStart.Before(end) && a.ScheduledEnd.After(start)
}

// NewAppointmentNo generates a sequential appointment number.
func NewAppointmentNo(seq int64) string {
	return fmt.Sprintf("APT-%s-%05d", time.Now().UTC().Format("20060102"), seq)
}

// TruckCheckin represents a physical truck arrival at the warehouse gate.
// Table: wms.wms_truck_checkins
type TruckCheckin struct {
	ID              uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID        uuid.UUID     `gorm:"type:uuid;not null"`
	WarehouseID     uuid.UUID     `gorm:"type:uuid;not null"`
	AppointmentID   *uuid.UUID    `gorm:"type:uuid"`
	InboundHeaderID *uuid.UUID    `gorm:"type:uuid"`
	CheckinNo       string        `gorm:"type:varchar(50);not null"`
	CheckinStatus   CheckinStatus `gorm:"type:smallint;not null;default:0"`
	VehicleNo       string        `gorm:"type:varchar(50)"`
	DriverName      string        `gorm:"type:varchar(100)"`
	DriverLicense   string        `gorm:"type:varchar(50)"`
	SealNo          string        `gorm:"type:varchar(50)"`
	CheckinTime     *time.Time    `gorm:"type:timestamptz"`
	CheckoutTime    *time.Time    `gorm:"type:timestamptz"`
	DockID          *uuid.UUID    `gorm:"type:uuid"`
	Notes           string        `gorm:"type:text"`
	CheckedInBy     *uuid.UUID    `gorm:"type:uuid"`
	CreatedAt       time.Time     `gorm:"type:timestamptz;default:now()"`
}

func (TruckCheckin) TableName() string { return "wms.wms_truck_checkins" }

// NewCheckinNo generates a sequential checkin number.
func NewCheckinNo(seq int64) string {
	return fmt.Sprintf("CHK-%s-%05d", time.Now().UTC().Format("20060102"), seq)
}
