package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	AppointmentTypeInbound  = "INBOUND"
	AppointmentTypeOutbound = "OUTBOUND"
	AppointmentTypeTransfer = "TRANSFER"

	AppointmentStatusPlanned   = "PLANNED"
	AppointmentStatusConfirmed = "CONFIRMED"
)

type Carrier struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null"`
	CarrierCode string    `gorm:"type:varchar(50);not null"`
	CarrierName string    `gorm:"type:varchar(150);not null"`
	ContactName string    `gorm:"type:varchar(100)"`
	Phone       string    `gorm:"type:varchar(30)"`
	Email       string    `gorm:"type:varchar(150)"`
	IsActive    bool      `gorm:"not null;default:true"`
	CreatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
}

func (Carrier) TableName() string { return "tms.tms_carriers" }

type Vehicle struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CarrierID      uuid.UUID `gorm:"type:uuid;not null"`
	PlateNo        string    `gorm:"type:varchar(50);not null"`
	VehicleType    string    `gorm:"type:varchar(50)"`
	CapacityWeight float64   `gorm:"type:numeric(14,3);not null;default:0"`
	CapacityVolume float64   `gorm:"type:numeric(14,3);not null;default:0"`
	Status         string    `gorm:"type:varchar(30);not null;default:ACTIVE"`
	CreatedAt      time.Time `gorm:"type:timestamptz;default:now()"`
	UpdatedAt      time.Time `gorm:"type:timestamptz;default:now()"`
}

func (Vehicle) TableName() string { return "tms.tms_vehicles" }

type Driver struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CarrierID  uuid.UUID `gorm:"type:uuid;not null"`
	DriverName string    `gorm:"type:varchar(150);not null"`
	Phone      string    `gorm:"type:varchar(30)"`
	LicenseNo  string    `gorm:"type:varchar(80)"`
	Status     string    `gorm:"type:varchar(30);not null;default:ACTIVE"`
	CreatedAt  time.Time `gorm:"type:timestamptz;default:now()"`
	UpdatedAt  time.Time `gorm:"type:timestamptz;default:now()"`
}

func (Driver) TableName() string { return "tms.tms_drivers" }

type Appointment struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID        uuid.UUID  `gorm:"type:uuid;not null"`
	AppointmentNo      string     `gorm:"type:varchar(50);not null"`
	AppointmentType    string     `gorm:"type:varchar(20);not null"`
	CarrierID          uuid.UUID  `gorm:"type:uuid;not null"`
	VehicleID          *uuid.UUID `gorm:"type:uuid"`
	DriverID           *uuid.UUID `gorm:"type:uuid"`
	TrailerNumber      string     `gorm:"type:varchar(80)"`
	IsDropAndHook      bool       `gorm:"not null;default:false"`
	InboundSealNumber  string     `gorm:"type:varchar(80)"`
	OutboundSealNumber string     `gorm:"type:varchar(80)"`
	ScheduledTime      time.Time  `gorm:"type:timestamptz;not null"`
	Status             string     `gorm:"type:varchar(30);not null;default:PLANNED"`
	CreatedBy          *uuid.UUID `gorm:"type:uuid"`
	CreatedAt          time.Time  `gorm:"type:timestamptz;default:now()"`
	UpdatedAt          time.Time  `gorm:"type:timestamptz;default:now()"`

	Carrier *Carrier `gorm:"foreignKey:CarrierID"`
	Vehicle *Vehicle `gorm:"foreignKey:VehicleID"`
	Driver  *Driver  `gorm:"foreignKey:DriverID"`
}

func (Appointment) TableName() string { return "tms.tms_appointments" }

func NewAppointmentNo(seq int64) string {
	return fmt.Sprintf("YMS-%s-%05d", time.Now().UTC().Format("20060102"), seq)
}
