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

	AppointmentStatusPlanned    = "PLANNED"
	AppointmentStatusConfirmed  = "CONFIRMED"
	AppointmentStatusCheckedIn  = "CHECKED_IN"
	AppointmentStatusInYard     = "IN_YARD"
	AppointmentStatusAtDock     = "AT_DOCK"
	AppointmentStatusLoading    = "LOADING"
	AppointmentStatusUnloading  = "UNLOADING"
	AppointmentStatusCompleted  = "COMPLETED"
	AppointmentStatusCheckedOut = "CHECKED_OUT"

	YardSlotTypeInbound  = "INBOUND"
	YardSlotTypeOutbound = "OUTBOUND"
	YardSlotTypeGeneral  = "GENERAL"
	YardSlotTypeTrailer  = "TRAILER"

	DockDoorTypeInbound   = "INBOUND"
	DockDoorTypeOutbound  = "OUTBOUND"
	DockDoorTypeCrossDock = "CROSS_DOCK"
	DockDoorTypeDual      = "DUAL"

	ResourceStatusAvailable   = "AVAILABLE"
	ResourceStatusReserved    = "RESERVED"
	ResourceStatusOccupied    = "OCCUPIED"
	ResourceStatusUnavailable = "UNAVAILABLE"

	YardMovementStatusCheckedIn      = "CHECKED_IN"
	YardMovementStatusInYard         = "IN_YARD"
	YardMovementStatusAtDock         = "AT_DOCK"
	YardMovementStatusLoading        = "LOADING"
	YardMovementStatusUnloading      = "UNLOADING"
	YardMovementStatusCompleted      = "COMPLETED"
	YardMovementStatusTrailerDropped = "TRAILER_DROPPED"
	YardMovementStatusCheckedOut     = "CHECKED_OUT"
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

type YardSlot struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null"`
	WarehouseID uuid.UUID `gorm:"type:uuid;not null"`
	SlotCode    string    `gorm:"type:varchar(50);not null"`
	SlotType    string    `gorm:"type:varchar(30);not null;default:GENERAL"`
	Status      string    `gorm:"type:varchar(30);not null;default:AVAILABLE"`
	CreatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
}

func (YardSlot) TableName() string { return "tms.tms_yard_slots" }

type DockDoor struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null"`
	WarehouseID uuid.UUID `gorm:"type:uuid;not null"`
	DockCode    string    `gorm:"type:varchar(50);not null"`
	DockType    string    `gorm:"type:varchar(30);not null;default:DUAL"`
	Status      string    `gorm:"type:varchar(30);not null;default:AVAILABLE"`
	CreatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;default:now()"`
}

func (DockDoor) TableName() string { return "tms.tms_dock_doors" }

type YardMovement struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID           uuid.UUID  `gorm:"type:uuid;not null"`
	WarehouseID        uuid.UUID  `gorm:"type:uuid;not null"`
	AppointmentID      uuid.UUID  `gorm:"type:uuid;not null"`
	YardSlotID         *uuid.UUID `gorm:"type:uuid"`
	DockID             *uuid.UUID `gorm:"type:uuid"`
	TrailerNumber      string     `gorm:"type:varchar(80)"`
	IsDropAndHook      bool       `gorm:"not null;default:false"`
	InboundSealNumber  string     `gorm:"type:varchar(80)"`
	OutboundSealNumber string     `gorm:"type:varchar(80)"`
	CheckinTime        *time.Time `gorm:"type:timestamptz"`
	DockArrivalTime    *time.Time `gorm:"type:timestamptz"`
	LoadingStartTime   *time.Time `gorm:"type:timestamptz"`
	LoadingEndTime     *time.Time `gorm:"type:timestamptz"`
	CheckoutTime       *time.Time `gorm:"type:timestamptz"`
	Status             string     `gorm:"type:varchar(30);not null;default:CHECKED_IN"`
	CreatedAt          time.Time  `gorm:"type:timestamptz;default:now()"`
	UpdatedAt          time.Time  `gorm:"type:timestamptz;default:now()"`

	Appointment *Appointment `gorm:"foreignKey:AppointmentID"`
	YardSlot    *YardSlot    `gorm:"foreignKey:YardSlotID"`
	DockDoor    *DockDoor    `gorm:"foreignKey:DockID"`
}

func (YardMovement) TableName() string { return "tms.tms_yard_movements" }

type YardControlTower struct {
	Yard                 YardSummary            `json:"yard"`
	Dock                 DockSummary            `json:"dock"`
	KPIs                 YardKPI                `json:"kpis"`
	ActiveAppointments   []Appointment          `json:"active_appointments"`
	ActiveMovements      []YardMovement         `json:"active_movements"`
	CarrierPerformance   []CarrierPerformance   `json:"carrier_performance"`
	AppointmentBreakdown []AppointmentBreakdown `json:"appointment_breakdown"`
	GeneratedAt          time.Time              `json:"generated_at"`
}

type DockControlTower struct {
	Dock               DockSummary     `json:"dock"`
	Doors              []DockDoorState `json:"doors"`
	CurrentAssignments []YardMovement  `json:"current_assignments"`
	GeneratedAt        time.Time       `json:"generated_at"`
}

type YardSummary struct {
	TenantID           uuid.UUID `json:"tenant_id"`
	WarehouseID        uuid.UUID `json:"warehouse_id"`
	TotalSlots         int       `json:"total_slots"`
	AvailableSlots     int       `json:"available_slots"`
	OccupiedSlots      int       `json:"occupied_slots"`
	ReservedSlots      int       `json:"reserved_slots"`
	UnavailableSlots   int       `json:"unavailable_slots"`
	ActiveAppointments int       `json:"active_appointments"`
	WaitingTrucks      int       `json:"waiting_trucks"`
	LoadingTrucks      int       `json:"loading_trucks"`
	UnloadingTrucks    int       `json:"unloading_trucks"`
	DropHookTrailers   int       `json:"drop_hook_trailers"`
	YardOccupancyPct   float64   `json:"yard_occupancy_pct"`
	AvgWaitMinutes     float64   `json:"avg_wait_minutes"`
	GeneratedAt        time.Time `json:"generated_at"`
}

type DockSummary struct {
	TenantID           uuid.UUID `json:"tenant_id"`
	WarehouseID        uuid.UUID `json:"warehouse_id"`
	TotalDoors         int       `json:"total_doors"`
	AvailableDoors     int       `json:"available_doors"`
	OccupiedDoors      int       `json:"occupied_doors"`
	ReservedDoors      int       `json:"reserved_doors"`
	UnavailableDoors   int       `json:"unavailable_doors"`
	AssignedTrucks     int       `json:"assigned_trucks"`
	LoadingTrucks      int       `json:"loading_trucks"`
	UnloadingTrucks    int       `json:"unloading_trucks"`
	QueueLength        int       `json:"queue_length"`
	DockUtilizationPct float64   `json:"dock_utilization_pct"`
	GeneratedAt        time.Time `json:"generated_at"`
}

type YardKPI struct {
	AverageCheckInMinutes   float64 `json:"average_checkin_minutes"`
	AverageWaitMinutes      float64 `json:"average_wait_minutes"`
	AverageLoadingMinutes   float64 `json:"average_loading_minutes"`
	AverageUnloadingMinutes float64 `json:"average_unloading_minutes"`
	DockUtilizationPct      float64 `json:"dock_utilization_pct"`
	CarrierOnTimePct        float64 `json:"carrier_on_time_pct"`
	CarrierDelayPct         float64 `json:"carrier_delay_pct"`
}

type CarrierPerformance struct {
	TenantID            uuid.UUID `json:"tenant_id"`
	WarehouseID         uuid.UUID `json:"warehouse_id"`
	CarrierID           uuid.UUID `json:"carrier_id"`
	CarrierCode         string    `json:"carrier_code"`
	CarrierName         string    `json:"carrier_name"`
	TotalAppointments   int       `json:"total_appointments"`
	OnTimeCount         int       `json:"on_time_count"`
	DelayedCount        int       `json:"delayed_count"`
	OnTimePct           float64   `json:"on_time_pct"`
	DelayPct            float64   `json:"delay_pct"`
	AvgWaitMinutes      float64   `json:"avg_wait_minutes"`
	AvgLoadingMinutes   float64   `json:"avg_loading_minutes"`
	AvgUnloadingMinutes float64   `json:"avg_unloading_minutes"`
	GeneratedAt         time.Time `json:"generated_at"`
}

type AppointmentBreakdown struct {
	AppointmentDate     time.Time `json:"appointment_date"`
	AppointmentType     string    `json:"appointment_type"`
	Status              string    `json:"status"`
	TotalCount          int       `json:"total_count"`
	OnTimeCount         int       `json:"on_time_count"`
	DelayedCount        int       `json:"delayed_count"`
	AvgCheckInMinutes   float64   `json:"avg_checkin_minutes"`
	AvgWaitMinutes      float64   `json:"avg_wait_minutes"`
	AvgLoadingMinutes   float64   `json:"avg_loading_minutes"`
	AvgUnloadingMinutes float64   `json:"avg_unloading_minutes"`
}

type DockDoorState struct {
	ID                uuid.UUID  `json:"id"`
	TenantID          uuid.UUID  `json:"tenant_id"`
	WarehouseID       uuid.UUID  `json:"warehouse_id"`
	DockCode          string     `json:"dock_code"`
	DockType          string     `json:"dock_type"`
	Status            string     `json:"status"`
	CurrentMovementID *uuid.UUID `json:"current_movement_id,omitempty"`
	AppointmentNo     string     `json:"appointment_no,omitempty"`
	AppointmentType   string     `json:"appointment_type,omitempty"`
	CurrentTruck      string     `json:"current_truck,omitempty"`
	TrailerNumber     string     `json:"trailer_number,omitempty"`
	LoadingStatus     string     `json:"loading_status,omitempty"`
	QueueLength       int        `json:"queue_length"`
}

func NewAppointmentNo(seq int64) string {
	return fmt.Sprintf("YMS-%s-%05d", time.Now().UTC().Format("20060102"), seq)
}
