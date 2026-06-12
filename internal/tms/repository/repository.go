package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/tms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"gorm.io/gorm"
)

type Repository interface {
	CreateCarrier(ctx context.Context, carrier *domain.Carrier) error
	ListCarriers(ctx context.Context, tenantID uuid.UUID, search string, limit, offset int) ([]domain.Carrier, int64, error)
	FindCarrier(ctx context.Context, tenantID, carrierID uuid.UUID) (*domain.Carrier, error)
	CreateVehicle(ctx context.Context, vehicle *domain.Vehicle) error
	ListVehicles(ctx context.Context, tenantID, carrierID uuid.UUID) ([]domain.Vehicle, error)
	CreateDriver(ctx context.Context, driver *domain.Driver) error
	ListDrivers(ctx context.Context, tenantID, carrierID uuid.UUID) ([]domain.Driver, error)
	CreateAppointment(ctx context.Context, appointment *domain.Appointment) error
	FindAppointment(ctx context.Context, tenantID, warehouseID, appointmentID uuid.UUID) (*domain.Appointment, error)
	UpdateAppointmentForCheckIn(ctx context.Context, tenantID, warehouseID, appointmentID uuid.UUID, status, inboundSeal string) error
	UpdateAppointmentForExecution(ctx context.Context, tenantID, warehouseID, appointmentID uuid.UUID, status, outboundSeal string) error
	UpdateAppointmentStatus(ctx context.Context, tenantID, warehouseID, appointmentID uuid.UUID, status string) error
	ListAppointments(ctx context.Context, tenantID, warehouseID uuid.UUID, status, appointmentType string, limit, offset int) ([]domain.Appointment, int64, error)
	CountAppointmentsByDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error)
	CreateYardSlot(ctx context.Context, slot *domain.YardSlot) error
	FindYardSlot(ctx context.Context, tenantID, warehouseID, slotID uuid.UUID) (*domain.YardSlot, error)
	FindFirstAvailableYardSlot(ctx context.Context, tenantID, warehouseID uuid.UUID, slotType string) (*domain.YardSlot, error)
	UpdateYardSlotStatus(ctx context.Context, tenantID, warehouseID, slotID uuid.UUID, status string) error
	ListYardSlots(ctx context.Context, tenantID, warehouseID uuid.UUID, status, slotType string, limit, offset int) ([]domain.YardSlot, int64, error)
	CreateDockDoor(ctx context.Context, dock *domain.DockDoor) error
	FindDockDoor(ctx context.Context, tenantID, warehouseID, dockID uuid.UUID) (*domain.DockDoor, error)
	FindFirstAvailableDockDoor(ctx context.Context, tenantID, warehouseID uuid.UUID, dockTypes []string) (*domain.DockDoor, error)
	UpdateDockDoorStatus(ctx context.Context, tenantID, warehouseID, dockID uuid.UUID, status string) error
	ListDockDoors(ctx context.Context, tenantID, warehouseID uuid.UUID, status, dockType string, limit, offset int) ([]domain.DockDoor, int64, error)
	CreateYardMovement(ctx context.Context, movement *domain.YardMovement) error
	FindYardMovement(ctx context.Context, tenantID, warehouseID, movementID uuid.UUID) (*domain.YardMovement, error)
	FindActiveMovementByAppointment(ctx context.Context, tenantID, warehouseID, appointmentID uuid.UUID) (*domain.YardMovement, error)
	FindActiveMovementByDock(ctx context.Context, tenantID, warehouseID, dockID uuid.UUID) (*domain.YardMovement, error)
	UpdateYardMovementForDockAssignment(ctx context.Context, tenantID, warehouseID, movementID, dockID uuid.UUID, dockArrivalTime time.Time, status string) error
	UpdateYardMovementForExecutionStart(ctx context.Context, tenantID, warehouseID, movementID uuid.UUID, startedAt time.Time, status string) error
	UpdateYardMovementForExecutionComplete(ctx context.Context, tenantID, warehouseID, movementID uuid.UUID, completedAt time.Time, status, outboundSeal string) error
	UpdateYardMovementForCheckout(ctx context.Context, tenantID, warehouseID, movementID uuid.UUID, checkoutTime time.Time, status string) error
	ListYardMovements(ctx context.Context, tenantID, warehouseID uuid.UUID, status string, limit, offset int) ([]domain.YardMovement, int64, error)
	RefreshYardAnalytics(ctx context.Context, tenantID, warehouseID uuid.UUID) error
	GetYardControlTower(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.YardControlTower, error)
	GetDockControlTower(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.DockControlTower, error)
}

type repository struct {
	defaultDB *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{defaultDB: db}
}

func (r *repository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *repository) CreateCarrier(ctx context.Context, carrier *domain.Carrier) error {
	return r.db(ctx).WithContext(ctx).Create(carrier).Error
}

func (r *repository) ListCarriers(ctx context.Context, tenantID uuid.UUID, search string, limit, offset int) ([]domain.Carrier, int64, error) {
	var rows []domain.Carrier
	var total int64
	q := r.db(ctx).WithContext(ctx).Model(&domain.Carrier{}).Where("tenant_id = ?", tenantID)
	if s := strings.TrimSpace(search); s != "" {
		pattern := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(carrier_code) LIKE ? OR LOWER(carrier_name) LIKE ?", pattern, pattern)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("carrier_name ASC").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}

func (r *repository) FindCarrier(ctx context.Context, tenantID, carrierID uuid.UUID) (*domain.Carrier, error) {
	var carrier domain.Carrier
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, carrierID).
		First(&carrier).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("carrier")
	}
	return &carrier, err
}

func (r *repository) CreateVehicle(ctx context.Context, vehicle *domain.Vehicle) error {
	return r.db(ctx).WithContext(ctx).Create(vehicle).Error
}

func (r *repository) ListVehicles(ctx context.Context, tenantID, carrierID uuid.UUID) ([]domain.Vehicle, error) {
	var rows []domain.Vehicle
	err := r.db(ctx).WithContext(ctx).
		Joins("JOIN tms.tms_carriers c ON c.id = tms.tms_vehicles.carrier_id").
		Where("c.tenant_id = ? AND tms.tms_vehicles.carrier_id = ?", tenantID, carrierID).
		Order("plate_no ASC").
		Find(&rows).Error
	return rows, err
}

func (r *repository) CreateDriver(ctx context.Context, driver *domain.Driver) error {
	return r.db(ctx).WithContext(ctx).Create(driver).Error
}

func (r *repository) ListDrivers(ctx context.Context, tenantID, carrierID uuid.UUID) ([]domain.Driver, error) {
	var rows []domain.Driver
	err := r.db(ctx).WithContext(ctx).
		Joins("JOIN tms.tms_carriers c ON c.id = tms.tms_drivers.carrier_id").
		Where("c.tenant_id = ? AND tms.tms_drivers.carrier_id = ?", tenantID, carrierID).
		Order("driver_name ASC").
		Find(&rows).Error
	return rows, err
}

func (r *repository) CreateAppointment(ctx context.Context, appointment *domain.Appointment) error {
	return r.db(ctx).WithContext(ctx).Create(appointment).Error
}

func (r *repository) FindAppointment(ctx context.Context, tenantID, warehouseID, appointmentID uuid.UUID) (*domain.Appointment, error) {
	var appointment domain.Appointment
	err := r.db(ctx).WithContext(ctx).
		Preload("Carrier").Preload("Vehicle").Preload("Driver").
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, appointmentID).
		First(&appointment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("appointment")
	}
	return &appointment, err
}

func (r *repository) UpdateAppointmentForCheckIn(ctx context.Context, tenantID, warehouseID, appointmentID uuid.UUID, status, inboundSeal string) error {
	updates := map[string]any{
		"status":     status,
		"updated_at": time.Now().UTC(),
	}
	if strings.TrimSpace(inboundSeal) != "" {
		updates["inbound_seal_number"] = strings.TrimSpace(inboundSeal)
	}
	result := r.db(ctx).WithContext(ctx).Model(&domain.Appointment{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, appointmentID).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("appointment")
	}
	return nil
}

func (r *repository) UpdateAppointmentForExecution(ctx context.Context, tenantID, warehouseID, appointmentID uuid.UUID, status, outboundSeal string) error {
	updates := map[string]any{
		"status":     status,
		"updated_at": time.Now().UTC(),
	}
	if strings.TrimSpace(outboundSeal) != "" {
		updates["outbound_seal_number"] = strings.TrimSpace(outboundSeal)
	}
	result := r.db(ctx).WithContext(ctx).Model(&domain.Appointment{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, appointmentID).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("appointment")
	}
	return nil
}

func (r *repository) UpdateAppointmentStatus(ctx context.Context, tenantID, warehouseID, appointmentID uuid.UUID, status string) error {
	result := r.db(ctx).WithContext(ctx).Model(&domain.Appointment{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, appointmentID).
		Updates(map[string]any{"status": status, "updated_at": time.Now().UTC()})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("appointment")
	}
	return nil
}

func (r *repository) ListAppointments(ctx context.Context, tenantID, warehouseID uuid.UUID, status, appointmentType string, limit, offset int) ([]domain.Appointment, int64, error) {
	var rows []domain.Appointment
	var total int64
	q := r.db(ctx).WithContext(ctx).Model(&domain.Appointment{}).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if appointmentType != "" {
		q = q.Where("appointment_type = ?", appointmentType)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Preload("Carrier").Preload("Vehicle").Preload("Driver").
		Order("scheduled_time ASC").
		Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}

func (r *repository) CountAppointmentsByDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (int64, error) {
	var count int64
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	err := r.db(ctx).WithContext(ctx).Model(&domain.Appointment{}).
		Where("tenant_id = ? AND created_at >= ? AND created_at < ?", tenantID, start, end).
		Count(&count).Error
	return count, err
}

func (r *repository) CreateYardSlot(ctx context.Context, slot *domain.YardSlot) error {
	return r.db(ctx).WithContext(ctx).Create(slot).Error
}

func (r *repository) FindYardSlot(ctx context.Context, tenantID, warehouseID, slotID uuid.UUID) (*domain.YardSlot, error) {
	var slot domain.YardSlot
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, slotID).
		First(&slot).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("yard slot")
	}
	return &slot, err
}

func (r *repository) FindFirstAvailableYardSlot(ctx context.Context, tenantID, warehouseID uuid.UUID, slotType string) (*domain.YardSlot, error) {
	var slot domain.YardSlot
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND status = ?", tenantID, warehouseID, domain.ResourceStatusAvailable)
	if slotType != "" {
		q = q.Where("slot_type IN (?, ?)", slotType, domain.YardSlotTypeGeneral)
	}
	err := q.Order("slot_type = 'GENERAL', slot_code ASC").First(&slot).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrConflict("no available yard slot")
	}
	return &slot, err
}

func (r *repository) UpdateYardSlotStatus(ctx context.Context, tenantID, warehouseID, slotID uuid.UUID, status string) error {
	result := r.db(ctx).WithContext(ctx).Model(&domain.YardSlot{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, slotID).
		Updates(map[string]any{"status": status, "updated_at": time.Now().UTC()})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("yard slot")
	}
	return nil
}

func (r *repository) ListYardSlots(ctx context.Context, tenantID, warehouseID uuid.UUID, status, slotType string, limit, offset int) ([]domain.YardSlot, int64, error) {
	var rows []domain.YardSlot
	var total int64
	q := r.db(ctx).WithContext(ctx).Model(&domain.YardSlot{}).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if slotType != "" {
		q = q.Where("slot_type = ?", slotType)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("slot_code ASC").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}

func (r *repository) CreateDockDoor(ctx context.Context, dock *domain.DockDoor) error {
	return r.db(ctx).WithContext(ctx).Create(dock).Error
}

func (r *repository) FindDockDoor(ctx context.Context, tenantID, warehouseID, dockID uuid.UUID) (*domain.DockDoor, error) {
	var dock domain.DockDoor
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, dockID).
		First(&dock).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("dock door")
	}
	return &dock, err
}

func (r *repository) FindFirstAvailableDockDoor(ctx context.Context, tenantID, warehouseID uuid.UUID, dockTypes []string) (*domain.DockDoor, error) {
	var dock domain.DockDoor
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND status = ?", tenantID, warehouseID, domain.ResourceStatusAvailable)
	if len(dockTypes) > 0 {
		q = q.Where("dock_type IN ?", dockTypes)
	}
	err := q.Order("dock_type = 'DUAL', dock_code ASC").First(&dock).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrConflict("no available compatible dock door")
	}
	return &dock, err
}

func (r *repository) UpdateDockDoorStatus(ctx context.Context, tenantID, warehouseID, dockID uuid.UUID, status string) error {
	result := r.db(ctx).WithContext(ctx).Model(&domain.DockDoor{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, dockID).
		Updates(map[string]any{"status": status, "updated_at": time.Now().UTC()})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("dock door")
	}
	return nil
}

func (r *repository) ListDockDoors(ctx context.Context, tenantID, warehouseID uuid.UUID, status, dockType string, limit, offset int) ([]domain.DockDoor, int64, error) {
	var rows []domain.DockDoor
	var total int64
	q := r.db(ctx).WithContext(ctx).Model(&domain.DockDoor{}).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if dockType != "" {
		q = q.Where("dock_type = ?", dockType)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("dock_code ASC").Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}

func (r *repository) CreateYardMovement(ctx context.Context, movement *domain.YardMovement) error {
	return r.db(ctx).WithContext(ctx).Create(movement).Error
}

func (r *repository) FindYardMovement(ctx context.Context, tenantID, warehouseID, movementID uuid.UUID) (*domain.YardMovement, error) {
	var movement domain.YardMovement
	err := r.db(ctx).WithContext(ctx).
		Preload("Appointment").Preload("YardSlot").Preload("DockDoor").
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, movementID).
		First(&movement).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("yard movement")
	}
	return &movement, err
}

func (r *repository) FindActiveMovementByAppointment(ctx context.Context, tenantID, warehouseID, appointmentID uuid.UUID) (*domain.YardMovement, error) {
	var movement domain.YardMovement
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND appointment_id = ?", tenantID, warehouseID, appointmentID).
		Where("status NOT IN (?, ?)", domain.YardMovementStatusCheckedOut, "DEPARTED").
		First(&movement).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("active yard movement")
	}
	return &movement, err
}

func (r *repository) FindActiveMovementByDock(ctx context.Context, tenantID, warehouseID, dockID uuid.UUID) (*domain.YardMovement, error) {
	var movement domain.YardMovement
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND dock_id = ?", tenantID, warehouseID, dockID).
		Where("status NOT IN ?", []string{domain.YardMovementStatusCompleted, domain.YardMovementStatusCheckedOut, "DEPARTED"}).
		First(&movement).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("active dock movement")
	}
	return &movement, err
}

func (r *repository) UpdateYardMovementForDockAssignment(ctx context.Context, tenantID, warehouseID, movementID, dockID uuid.UUID, dockArrivalTime time.Time, status string) error {
	result := r.db(ctx).WithContext(ctx).Model(&domain.YardMovement{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, movementID).
		Updates(map[string]any{
			"dock_id":           dockID,
			"dock_arrival_time": dockArrivalTime,
			"status":            status,
			"updated_at":        time.Now().UTC(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("yard movement")
	}
	return nil
}

func (r *repository) UpdateYardMovementForExecutionStart(ctx context.Context, tenantID, warehouseID, movementID uuid.UUID, startedAt time.Time, status string) error {
	result := r.db(ctx).WithContext(ctx).Model(&domain.YardMovement{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, movementID).
		Updates(map[string]any{
			"loading_start_time": startedAt,
			"status":             status,
			"updated_at":         time.Now().UTC(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("yard movement")
	}
	return nil
}

func (r *repository) UpdateYardMovementForExecutionComplete(ctx context.Context, tenantID, warehouseID, movementID uuid.UUID, completedAt time.Time, status, outboundSeal string) error {
	updates := map[string]any{
		"loading_end_time": completedAt,
		"status":           status,
		"updated_at":       time.Now().UTC(),
	}
	if strings.TrimSpace(outboundSeal) != "" {
		updates["outbound_seal_number"] = strings.TrimSpace(outboundSeal)
	}
	result := r.db(ctx).WithContext(ctx).Model(&domain.YardMovement{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, movementID).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("yard movement")
	}
	return nil
}

func (r *repository) UpdateYardMovementForCheckout(ctx context.Context, tenantID, warehouseID, movementID uuid.UUID, checkoutTime time.Time, status string) error {
	result := r.db(ctx).WithContext(ctx).Model(&domain.YardMovement{}).
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, movementID).
		Updates(map[string]any{
			"checkout_time": checkoutTime,
			"status":        status,
			"updated_at":    time.Now().UTC(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("yard movement")
	}
	return nil
}

func (r *repository) ListYardMovements(ctx context.Context, tenantID, warehouseID uuid.UUID, status string, limit, offset int) ([]domain.YardMovement, int64, error) {
	var rows []domain.YardMovement
	var total int64
	q := r.db(ctx).WithContext(ctx).Model(&domain.YardMovement{}).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Preload("Appointment").Preload("YardSlot").Preload("DockDoor").
		Order("checkin_time DESC NULLS LAST, created_at DESC").
		Limit(limit).Offset(offset).Find(&rows).Error
	return rows, total, err
}

func (r *repository) RefreshYardAnalytics(ctx context.Context, tenantID, warehouseID uuid.UUID) error {
	db := r.db(ctx).WithContext(ctx)
	if err := db.Exec(`
INSERT INTO projection.yard_summary (
	tenant_id, warehouse_id, total_slots, available_slots, occupied_slots, reserved_slots, unavailable_slots,
	active_appointments, waiting_trucks, loading_trucks, unloading_trucks, drop_hook_trailers,
	yard_occupancy_pct, avg_wait_minutes, generated_at
)
SELECT
	?::uuid,
	?::uuid,
	COALESCE(COUNT(s.id), 0)::int,
	COALESCE(COUNT(s.id) FILTER (WHERE s.status = 'AVAILABLE'), 0)::int,
	COALESCE(COUNT(s.id) FILTER (WHERE s.status = 'OCCUPIED'), 0)::int,
	COALESCE(COUNT(s.id) FILTER (WHERE s.status = 'RESERVED'), 0)::int,
	COALESCE(COUNT(s.id) FILTER (WHERE s.status = 'UNAVAILABLE'), 0)::int,
	COALESCE((SELECT COUNT(*) FROM tms.tms_appointments a WHERE a.tenant_id = ? AND a.warehouse_id = ? AND a.status NOT IN ('COMPLETED','CHECKED_OUT','CANCELLED')), 0)::int,
	COALESCE((SELECT COUNT(*) FROM tms.tms_yard_movements m WHERE m.tenant_id = ? AND m.warehouse_id = ? AND m.status IN ('IN_YARD','TRAILER_DROPPED')), 0)::int,
	COALESCE((SELECT COUNT(*) FROM tms.tms_yard_movements m WHERE m.tenant_id = ? AND m.warehouse_id = ? AND m.status = 'LOADING'), 0)::int,
	COALESCE((SELECT COUNT(*) FROM tms.tms_yard_movements m WHERE m.tenant_id = ? AND m.warehouse_id = ? AND m.status = 'UNLOADING'), 0)::int,
	COALESCE((SELECT COUNT(*) FROM tms.tms_yard_movements m WHERE m.tenant_id = ? AND m.warehouse_id = ? AND m.status = 'TRAILER_DROPPED'), 0)::int,
	COALESCE(ROUND((COUNT(s.id) FILTER (WHERE s.status = 'OCCUPIED')::numeric / NULLIF(COUNT(s.id), 0)) * 100, 2), 0),
	COALESCE((SELECT ROUND(AVG(EXTRACT(EPOCH FROM (COALESCE(m.dock_arrival_time, NOW()) - m.checkin_time)) / 60), 2) FROM tms.tms_yard_movements m WHERE m.tenant_id = ? AND m.warehouse_id = ? AND m.checkin_time IS NOT NULL AND m.status NOT IN ('CHECKED_OUT','DEPARTED')), 0),
	NOW()
FROM tms.tms_yard_slots s
WHERE s.tenant_id = ? AND s.warehouse_id = ?
ON CONFLICT (tenant_id, warehouse_id) DO UPDATE SET
	total_slots = EXCLUDED.total_slots,
	available_slots = EXCLUDED.available_slots,
	occupied_slots = EXCLUDED.occupied_slots,
	reserved_slots = EXCLUDED.reserved_slots,
	unavailable_slots = EXCLUDED.unavailable_slots,
	active_appointments = EXCLUDED.active_appointments,
	waiting_trucks = EXCLUDED.waiting_trucks,
	loading_trucks = EXCLUDED.loading_trucks,
	unloading_trucks = EXCLUDED.unloading_trucks,
	drop_hook_trailers = EXCLUDED.drop_hook_trailers,
	yard_occupancy_pct = EXCLUDED.yard_occupancy_pct,
	avg_wait_minutes = EXCLUDED.avg_wait_minutes,
	generated_at = NOW()
`, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID).Error; err != nil {
		return err
	}
	if err := db.Exec(`
INSERT INTO projection.dock_summary (
	tenant_id, warehouse_id, total_doors, available_doors, occupied_doors, reserved_doors, unavailable_doors,
	assigned_trucks, loading_trucks, unloading_trucks, queue_length, dock_utilization_pct, generated_at
)
SELECT
	?::uuid,
	?::uuid,
	COALESCE(COUNT(d.id), 0)::int,
	COALESCE(COUNT(d.id) FILTER (WHERE d.status = 'AVAILABLE'), 0)::int,
	COALESCE(COUNT(d.id) FILTER (WHERE d.status = 'OCCUPIED'), 0)::int,
	COALESCE(COUNT(d.id) FILTER (WHERE d.status = 'RESERVED'), 0)::int,
	COALESCE(COUNT(d.id) FILTER (WHERE d.status = 'UNAVAILABLE'), 0)::int,
	COALESCE((SELECT COUNT(*) FROM tms.tms_yard_movements m WHERE m.tenant_id = ? AND m.warehouse_id = ? AND m.dock_id IS NOT NULL AND m.status IN ('AT_DOCK','LOADING','UNLOADING')), 0)::int,
	COALESCE((SELECT COUNT(*) FROM tms.tms_yard_movements m WHERE m.tenant_id = ? AND m.warehouse_id = ? AND m.status = 'LOADING'), 0)::int,
	COALESCE((SELECT COUNT(*) FROM tms.tms_yard_movements m WHERE m.tenant_id = ? AND m.warehouse_id = ? AND m.status = 'UNLOADING'), 0)::int,
	COALESCE((SELECT COUNT(*) FROM tms.tms_yard_movements m WHERE m.tenant_id = ? AND m.warehouse_id = ? AND m.status IN ('IN_YARD','TRAILER_DROPPED')), 0)::int,
	COALESCE(ROUND((COUNT(d.id) FILTER (WHERE d.status = 'OCCUPIED')::numeric / NULLIF(COUNT(d.id), 0)) * 100, 2), 0),
	NOW()
FROM tms.tms_dock_doors d
WHERE d.tenant_id = ? AND d.warehouse_id = ?
ON CONFLICT (tenant_id, warehouse_id) DO UPDATE SET
	total_doors = EXCLUDED.total_doors,
	available_doors = EXCLUDED.available_doors,
	occupied_doors = EXCLUDED.occupied_doors,
	reserved_doors = EXCLUDED.reserved_doors,
	unavailable_doors = EXCLUDED.unavailable_doors,
	assigned_trucks = EXCLUDED.assigned_trucks,
	loading_trucks = EXCLUDED.loading_trucks,
	unloading_trucks = EXCLUDED.unloading_trucks,
	queue_length = EXCLUDED.queue_length,
	dock_utilization_pct = EXCLUDED.dock_utilization_pct,
	generated_at = NOW()
`, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID).Error; err != nil {
		return err
	}
	if err := db.Exec(`
DELETE FROM projection.appointment_summary WHERE tenant_id = ? AND warehouse_id = ? AND appointment_date >= CURRENT_DATE - INTERVAL '30 days';
INSERT INTO projection.appointment_summary (
	tenant_id, warehouse_id, appointment_date, appointment_type, status, total_count, on_time_count, delayed_count,
	avg_checkin_minutes, avg_wait_minutes, avg_loading_minutes, avg_unloading_minutes, generated_at
)
SELECT
	a.tenant_id,
	a.warehouse_id,
	a.scheduled_time::date,
	a.appointment_type,
	a.status,
	COUNT(*)::int,
	COUNT(*) FILTER (WHERE m.checkin_time IS NOT NULL AND m.checkin_time <= a.scheduled_time + INTERVAL '15 minutes')::int,
	COUNT(*) FILTER (WHERE (m.checkin_time IS NULL AND a.scheduled_time < NOW()) OR m.checkin_time > a.scheduled_time + INTERVAL '15 minutes')::int,
	COALESCE(ROUND(AVG(EXTRACT(EPOCH FROM (m.checkin_time - a.scheduled_time)) / 60), 2), 0),
	COALESCE(ROUND(AVG(EXTRACT(EPOCH FROM (COALESCE(m.dock_arrival_time, NOW()) - m.checkin_time)) / 60) FILTER (WHERE m.checkin_time IS NOT NULL), 2), 0),
	COALESCE(ROUND(AVG(EXTRACT(EPOCH FROM (m.loading_end_time - m.loading_start_time)) / 60) FILTER (WHERE a.appointment_type IN ('OUTBOUND','TRANSFER') AND m.loading_end_time IS NOT NULL), 2), 0),
	COALESCE(ROUND(AVG(EXTRACT(EPOCH FROM (m.loading_end_time - m.loading_start_time)) / 60) FILTER (WHERE a.appointment_type IN ('INBOUND','TRANSFER') AND m.loading_end_time IS NOT NULL), 2), 0),
	NOW()
FROM tms.tms_appointments a
LEFT JOIN tms.tms_yard_movements m ON m.appointment_id = a.id
WHERE a.tenant_id = ? AND a.warehouse_id = ? AND a.scheduled_time::date >= CURRENT_DATE - INTERVAL '30 days'
GROUP BY a.tenant_id, a.warehouse_id, a.scheduled_time::date, a.appointment_type, a.status
ON CONFLICT (tenant_id, warehouse_id, appointment_date, appointment_type, status) DO UPDATE SET
	total_count = EXCLUDED.total_count,
	on_time_count = EXCLUDED.on_time_count,
	delayed_count = EXCLUDED.delayed_count,
	avg_checkin_minutes = EXCLUDED.avg_checkin_minutes,
	avg_wait_minutes = EXCLUDED.avg_wait_minutes,
	avg_loading_minutes = EXCLUDED.avg_loading_minutes,
	avg_unloading_minutes = EXCLUDED.avg_unloading_minutes,
	generated_at = NOW()
`, tenantID, warehouseID, tenantID, warehouseID).Error; err != nil {
		return err
	}
	if err := db.Exec(`
DELETE FROM projection.carrier_performance WHERE tenant_id = ? AND warehouse_id = ?;
INSERT INTO projection.carrier_performance (
	tenant_id, warehouse_id, carrier_id, carrier_code, carrier_name, total_appointments, on_time_count, delayed_count,
	on_time_pct, delay_pct, avg_wait_minutes, avg_loading_minutes, avg_unloading_minutes, generated_at
)
SELECT
	a.tenant_id,
	a.warehouse_id,
	c.id,
	c.carrier_code,
	c.carrier_name,
	COUNT(*)::int,
	COUNT(*) FILTER (WHERE m.checkin_time IS NOT NULL AND m.checkin_time <= a.scheduled_time + INTERVAL '15 minutes')::int,
	COUNT(*) FILTER (WHERE (m.checkin_time IS NULL AND a.scheduled_time < NOW()) OR m.checkin_time > a.scheduled_time + INTERVAL '15 minutes')::int,
	COALESCE(ROUND((COUNT(*) FILTER (WHERE m.checkin_time IS NOT NULL AND m.checkin_time <= a.scheduled_time + INTERVAL '15 minutes')::numeric / NULLIF(COUNT(*), 0)) * 100, 2), 0),
	COALESCE(ROUND((COUNT(*) FILTER (WHERE (m.checkin_time IS NULL AND a.scheduled_time < NOW()) OR m.checkin_time > a.scheduled_time + INTERVAL '15 minutes')::numeric / NULLIF(COUNT(*), 0)) * 100, 2), 0),
	COALESCE(ROUND(AVG(EXTRACT(EPOCH FROM (COALESCE(m.dock_arrival_time, NOW()) - m.checkin_time)) / 60) FILTER (WHERE m.checkin_time IS NOT NULL), 2), 0),
	COALESCE(ROUND(AVG(EXTRACT(EPOCH FROM (m.loading_end_time - m.loading_start_time)) / 60) FILTER (WHERE a.appointment_type IN ('OUTBOUND','TRANSFER') AND m.loading_end_time IS NOT NULL), 2), 0),
	COALESCE(ROUND(AVG(EXTRACT(EPOCH FROM (m.loading_end_time - m.loading_start_time)) / 60) FILTER (WHERE a.appointment_type IN ('INBOUND','TRANSFER') AND m.loading_end_time IS NOT NULL), 2), 0),
	NOW()
FROM tms.tms_appointments a
JOIN tms.tms_carriers c ON c.id = a.carrier_id
LEFT JOIN tms.tms_yard_movements m ON m.appointment_id = a.id
WHERE a.tenant_id = ? AND a.warehouse_id = ?
GROUP BY a.tenant_id, a.warehouse_id, c.id, c.carrier_code, c.carrier_name
`, tenantID, warehouseID, tenantID, warehouseID).Error; err != nil {
		return err
	}
	return r.refreshYardAlerts(ctx, tenantID, warehouseID)
}

func (r *repository) refreshYardAlerts(ctx context.Context, tenantID, warehouseID uuid.UUID) error {
	return r.db(ctx).WithContext(ctx).Exec(`
INSERT INTO projection.alerts (tenant_id, warehouse_id, alert_type, severity, entity_type, entity_id, dedupe_key, title, description, metadata)
SELECT tenant_id, warehouse_id, 'TRUCK_WAITING_TOO_LONG', 'WARNING', 'TMSYardMovement', id::text, 'tms:waiting:' || id::text,
	'Truck waiting too long', 'Truck has been waiting in yard longer than configured threshold.',
	jsonb_build_object('movement_id', id, 'appointment_id', appointment_id, 'wait_minutes', ROUND(EXTRACT(EPOCH FROM (NOW() - checkin_time)) / 60, 2))
FROM tms.tms_yard_movements
WHERE tenant_id = ? AND warehouse_id = ? AND status IN ('IN_YARD','TRAILER_DROPPED') AND checkin_time < NOW() - INTERVAL '120 minutes'
ON CONFLICT (tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), dedupe_key) WHERE status IN ('OPEN','ACKNOWLEDGED')
DO UPDATE SET last_triggered_at = NOW(), updated_at = NOW(), occurrence_count = projection.alerts.occurrence_count + 1;

INSERT INTO projection.alerts (tenant_id, warehouse_id, alert_type, severity, entity_type, entity_id, dedupe_key, title, description, metadata)
SELECT tenant_id, warehouse_id, 'MISSED_APPOINTMENT', 'HIGH', 'TMSAppointment', id::text, 'tms:missed:' || id::text,
	'Missed yard appointment', 'Appointment is overdue and has not checked in.',
	jsonb_build_object('appointment_id', id, 'appointment_no', appointment_no, 'scheduled_time', scheduled_time)
FROM tms.tms_appointments
WHERE tenant_id = ? AND warehouse_id = ? AND status IN ('PLANNED','CONFIRMED') AND scheduled_time < NOW() - INTERVAL '60 minutes'
ON CONFLICT (tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), dedupe_key) WHERE status IN ('OPEN','ACKNOWLEDGED')
DO UPDATE SET last_triggered_at = NOW(), updated_at = NOW(), occurrence_count = projection.alerts.occurrence_count + 1;

INSERT INTO projection.alerts (tenant_id, warehouse_id, alert_type, severity, entity_type, entity_id, dedupe_key, title, description, metadata)
SELECT tenant_id, warehouse_id, 'YARD_CAPACITY_HIGH', 'HIGH', 'TMSYard', warehouse_id::text, 'tms:yard-capacity:' || warehouse_id::text,
	'Yard capacity high', 'Yard occupancy is above 85 percent.',
	jsonb_build_object('yard_occupancy_pct', yard_occupancy_pct, 'occupied_slots', occupied_slots, 'total_slots', total_slots)
FROM projection.yard_summary
WHERE tenant_id = ? AND warehouse_id = ? AND yard_occupancy_pct >= 85
ON CONFLICT (tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), dedupe_key) WHERE status IN ('OPEN','ACKNOWLEDGED')
DO UPDATE SET last_triggered_at = NOW(), updated_at = NOW(), occurrence_count = projection.alerts.occurrence_count + 1;

INSERT INTO projection.alerts (tenant_id, warehouse_id, alert_type, severity, entity_type, entity_id, dedupe_key, title, description, metadata)
SELECT tenant_id, warehouse_id, 'DOCK_OVERUTILIZED', 'WARNING', 'TMSDock', warehouse_id::text, 'tms:dock-overutilized:' || warehouse_id::text,
	'Dock overutilized', 'Dock utilization is above 90 percent.',
	jsonb_build_object('dock_utilization_pct', dock_utilization_pct, 'occupied_doors', occupied_doors, 'total_doors', total_doors)
FROM projection.dock_summary
WHERE tenant_id = ? AND warehouse_id = ? AND dock_utilization_pct >= 90
ON CONFLICT (tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), dedupe_key) WHERE status IN ('OPEN','ACKNOWLEDGED')
DO UPDATE SET last_triggered_at = NOW(), updated_at = NOW(), occurrence_count = projection.alerts.occurrence_count + 1;

INSERT INTO projection.alerts (tenant_id, warehouse_id, alert_type, severity, entity_type, entity_id, dedupe_key, title, description, metadata)
SELECT tenant_id, warehouse_id, 'DOCK_CONGESTION', 'WARNING', 'TMSDockQueue', warehouse_id::text, 'tms:dock-congestion:' || warehouse_id::text,
	'Dock congestion', 'Dock queue is higher than available door capacity.',
	jsonb_build_object('queue_length', queue_length, 'available_doors', available_doors)
FROM projection.dock_summary
WHERE tenant_id = ? AND warehouse_id = ? AND queue_length > GREATEST(available_doors, 0)
ON CONFLICT (tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), dedupe_key) WHERE status IN ('OPEN','ACKNOWLEDGED')
DO UPDATE SET last_triggered_at = NOW(), updated_at = NOW(), occurrence_count = projection.alerts.occurrence_count + 1;

INSERT INTO projection.alerts (tenant_id, warehouse_id, alert_type, severity, entity_type, entity_id, dedupe_key, title, description, metadata)
SELECT tenant_id, warehouse_id, 'CARRIER_DELAY', 'WARNING', 'TMSCarrier', carrier_id::text, 'tms:carrier-delay:' || carrier_id::text,
	'Carrier delay trend', 'Carrier delay percentage is above 30 percent.',
	jsonb_build_object('carrier_code', carrier_code, 'carrier_name', carrier_name, 'delay_pct', delay_pct)
FROM projection.carrier_performance
WHERE tenant_id = ? AND warehouse_id = ? AND total_appointments >= 3 AND delay_pct >= 30
ON CONFLICT (tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), dedupe_key) WHERE status IN ('OPEN','ACKNOWLEDGED')
DO UPDATE SET last_triggered_at = NOW(), updated_at = NOW(), occurrence_count = projection.alerts.occurrence_count + 1
`, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID, tenantID, warehouseID).Error
}

func (r *repository) GetYardControlTower(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.YardControlTower, error) {
	var yard domain.YardSummary
	if err := r.db(ctx).WithContext(ctx).Raw(`SELECT * FROM projection.yard_summary WHERE tenant_id = ? AND warehouse_id = ?`, tenantID, warehouseID).Scan(&yard).Error; err != nil {
		return nil, err
	}
	var dock domain.DockSummary
	if err := r.db(ctx).WithContext(ctx).Raw(`SELECT * FROM projection.dock_summary WHERE tenant_id = ? AND warehouse_id = ?`, tenantID, warehouseID).Scan(&dock).Error; err != nil {
		return nil, err
	}
	var carriers []domain.CarrierPerformance
	if err := r.db(ctx).WithContext(ctx).Raw(`SELECT * FROM projection.carrier_performance WHERE tenant_id = ? AND warehouse_id = ? ORDER BY delay_pct DESC, total_appointments DESC LIMIT 10`, tenantID, warehouseID).Scan(&carriers).Error; err != nil {
		return nil, err
	}
	var breakdown []domain.AppointmentBreakdown
	if err := r.db(ctx).WithContext(ctx).Raw(`SELECT appointment_date, appointment_type, status, total_count, on_time_count, delayed_count, avg_checkin_minutes, avg_wait_minutes, avg_loading_minutes, avg_unloading_minutes FROM projection.appointment_summary WHERE tenant_id = ? AND warehouse_id = ? ORDER BY appointment_date DESC, appointment_type, status LIMIT 50`, tenantID, warehouseID).Scan(&breakdown).Error; err != nil {
		return nil, err
	}
	var appointments []domain.Appointment
	if err := r.db(ctx).WithContext(ctx).
		Preload("Carrier").Preload("Vehicle").Preload("Driver").
		Where("tenant_id = ? AND warehouse_id = ? AND status NOT IN ?", tenantID, warehouseID, []string{domain.AppointmentStatusCompleted, domain.AppointmentStatusCheckedOut, "CANCELLED"}).
		Order("scheduled_time ASC").Limit(25).Find(&appointments).Error; err != nil {
		return nil, err
	}
	var movements []domain.YardMovement
	if err := r.db(ctx).WithContext(ctx).
		Preload("Appointment").Preload("YardSlot").Preload("DockDoor").
		Where("tenant_id = ? AND warehouse_id = ? AND status NOT IN ?", tenantID, warehouseID, []string{domain.YardMovementStatusCompleted, domain.YardMovementStatusCheckedOut, "DEPARTED"}).
		Order("checkin_time ASC NULLS LAST").Limit(50).Find(&movements).Error; err != nil {
		return nil, err
	}
	kpis := domain.YardKPI{
		AverageCheckInMinutes:   weightedAverageAppointment(breakdown, "checkin"),
		AverageWaitMinutes:      yard.AvgWaitMinutes,
		AverageLoadingMinutes:   weightedAverageAppointment(breakdown, "loading"),
		AverageUnloadingMinutes: weightedAverageAppointment(breakdown, "unloading"),
		DockUtilizationPct:      dock.DockUtilizationPct,
		CarrierOnTimePct:        weightedAverageCarrier(carriers, true),
		CarrierDelayPct:         weightedAverageCarrier(carriers, false),
	}
	return &domain.YardControlTower{
		Yard:                 yard,
		Dock:                 dock,
		KPIs:                 kpis,
		ActiveAppointments:   appointments,
		ActiveMovements:      movements,
		CarrierPerformance:   carriers,
		AppointmentBreakdown: breakdown,
		GeneratedAt:          time.Now().UTC(),
	}, nil
}

func (r *repository) GetDockControlTower(ctx context.Context, tenantID, warehouseID uuid.UUID) (*domain.DockControlTower, error) {
	var dock domain.DockSummary
	if err := r.db(ctx).WithContext(ctx).Raw(`SELECT * FROM projection.dock_summary WHERE tenant_id = ? AND warehouse_id = ?`, tenantID, warehouseID).Scan(&dock).Error; err != nil {
		return nil, err
	}
	var doors []domain.DockDoorState
	if err := r.db(ctx).WithContext(ctx).Raw(`
SELECT
	d.id,
	d.tenant_id,
	d.warehouse_id,
	d.dock_code,
	d.dock_type,
	d.status,
	m.id AS current_movement_id,
	a.appointment_no,
	a.appointment_type,
	COALESCE(v.plate_no, '') AS current_truck,
	COALESCE(m.trailer_number, '') AS trailer_number,
	COALESCE(m.status, d.status) AS loading_status,
	(SELECT COUNT(*) FROM tms.tms_yard_movements q WHERE q.tenant_id = d.tenant_id AND q.warehouse_id = d.warehouse_id AND q.status IN ('IN_YARD','TRAILER_DROPPED'))::int AS queue_length
FROM tms.tms_dock_doors d
LEFT JOIN tms.tms_yard_movements m ON m.dock_id = d.id AND m.status IN ('AT_DOCK','LOADING','UNLOADING')
LEFT JOIN tms.tms_appointments a ON a.id = m.appointment_id
LEFT JOIN tms.tms_vehicles v ON v.id = a.vehicle_id
WHERE d.tenant_id = ? AND d.warehouse_id = ?
ORDER BY d.dock_code ASC
`, tenantID, warehouseID).Scan(&doors).Error; err != nil {
		return nil, err
	}
	var assignments []domain.YardMovement
	if err := r.db(ctx).WithContext(ctx).
		Preload("Appointment").Preload("DockDoor").
		Where("tenant_id = ? AND warehouse_id = ? AND dock_id IS NOT NULL AND status IN ?", tenantID, warehouseID, []string{domain.YardMovementStatusAtDock, domain.YardMovementStatusLoading, domain.YardMovementStatusUnloading}).
		Order("dock_arrival_time ASC NULLS LAST").Limit(100).Find(&assignments).Error; err != nil {
		return nil, err
	}
	return &domain.DockControlTower{
		Dock:               dock,
		Doors:              doors,
		CurrentAssignments: assignments,
		GeneratedAt:        time.Now().UTC(),
	}, nil
}

func weightedAverageAppointment(rows []domain.AppointmentBreakdown, metric string) float64 {
	var weighted float64
	var total int
	for _, row := range rows {
		total += row.TotalCount
		switch metric {
		case "checkin":
			weighted += row.AvgCheckInMinutes * float64(row.TotalCount)
		case "loading":
			weighted += row.AvgLoadingMinutes * float64(row.TotalCount)
		case "unloading":
			weighted += row.AvgUnloadingMinutes * float64(row.TotalCount)
		}
	}
	if total == 0 {
		return 0
	}
	return weighted / float64(total)
}

func weightedAverageCarrier(rows []domain.CarrierPerformance, onTime bool) float64 {
	var count int
	var total int
	for _, row := range rows {
		total += row.TotalAppointments
		if onTime {
			count += row.OnTimeCount
		} else {
			count += row.DelayedCount
		}
	}
	if total == 0 {
		return 0
	}
	return (float64(count) / float64(total)) * 100
}
