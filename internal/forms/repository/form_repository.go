package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/forms/domain"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// FormFilter scopes list queries for form management screens.
type FormFilter struct {
	TenantID     *uuid.UUID
	WarehouseID  *uuid.UUID
	IndustryType domain.IndustryType
	ProcessType  domain.ProcessType
	ProductID    *uuid.UUID
	CategoryID   *uuid.UUID
	FormCode     string
	IsActive     *bool
}

// ResolutionFilter contains the dimensions needed by the Batch 2 resolver.
type ResolutionFilter struct {
	TenantID     uuid.UUID
	WarehouseID  *uuid.UUID
	IndustryType domain.IndustryType
	ProcessType  domain.ProcessType
	ProductID    *uuid.UUID
	CategoryID   *uuid.UUID
}

type FormRepository interface {
	CreateForm(ctx context.Context, form *domain.Form) error
	UpdateForm(ctx context.Context, form *domain.Form) error
	FindFormByID(ctx context.Context, id uuid.UUID) (*domain.Form, error)
	FindFormByCode(ctx context.Context, tenantID *uuid.UUID, formCode string) (*domain.Form, error)
	ListForms(ctx context.Context, filter FormFilter) ([]*domain.Form, error)
	FindResolutionCandidates(ctx context.Context, filter ResolutionFilter) ([]*domain.Form, error)

	CreateVersion(ctx context.Context, version *domain.FormVersion, fields []*domain.FormField) error
	FindVersionByID(ctx context.Context, id uuid.UUID) (*domain.FormVersion, error)
	FindActiveVersion(ctx context.Context, formID uuid.UUID) (*domain.FormVersion, error)
	ActivateVersion(ctx context.Context, formID, versionID uuid.UUID) error
	CountSubmissionsByVersion(ctx context.Context, versionID uuid.UUID) (int64, error)

	ReplaceVersionFields(ctx context.Context, versionID uuid.UUID, fields []*domain.FormField) error
	FindFieldsByVersion(ctx context.Context, versionID uuid.UUID) ([]*domain.FormField, error)

	SaveSubmission(ctx context.Context, submission *domain.FormSubmission) error
	FindSubmissionsByReference(ctx context.Context, tenantID uuid.UUID, referenceType string, referenceID uuid.UUID) ([]*domain.FormSubmission, error)

	SaveTransactionExtension(ctx context.Context, ext *domain.TransactionExtension) error
	FindTransactionExtensions(ctx context.Context, tenantID, refID uuid.UUID, refType int16) ([]*domain.TransactionExtension, error)
}

type formRepository struct {
	defaultDB *gorm.DB
}

func NewFormRepository(db *gorm.DB) FormRepository {
	return &formRepository{defaultDB: db}
}

func (r *formRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB).WithContext(ctx)
}

func (r *formRepository) CreateForm(ctx context.Context, form *domain.Form) error {
	return r.db(ctx).Create(form).Error
}

func (r *formRepository) UpdateForm(ctx context.Context, form *domain.Form) error {
	result := r.db(ctx).Save(form)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.ErrNotFound("form")
	}
	return nil
}

func (r *formRepository) FindFormByID(ctx context.Context, id uuid.UUID) (*domain.Form, error) {
	var form domain.Form
	err := r.db(ctx).
		Preload("ActiveVersion.Fields", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, field_label ASC")
		}).
		Preload("Versions", func(db *gorm.DB) *gorm.DB {
			return db.Order("version_no DESC")
		}).
		Where("id = ?", id).
		First(&form).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("form")
	}
	return &form, err
}

func (r *formRepository) FindFormByCode(ctx context.Context, tenantID *uuid.UUID, formCode string) (*domain.Form, error) {
	var form domain.Form
	q := r.db(ctx).Where("form_code = ?", formCode)
	if tenantID == nil {
		q = q.Where("tenant_id IS NULL")
	} else {
		q = q.Where("tenant_id = ?", *tenantID)
	}
	err := q.First(&form).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("form")
	}
	return &form, err
}

func (r *formRepository) ListForms(ctx context.Context, filter FormFilter) ([]*domain.Form, error) {
	var forms []*domain.Form
	q := r.db(ctx).Preload("ActiveVersion").Order("form_code ASC")
	q = applyFormFilter(q, filter)
	err := q.Find(&forms).Error
	return forms, err
}

func (r *formRepository) FindResolutionCandidates(ctx context.Context, filter ResolutionFilter) ([]*domain.Form, error) {
	var forms []*domain.Form
	q := r.db(ctx).
		Preload("ActiveVersion.Fields", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, field_label ASC")
		}).
		Where("is_active = TRUE").
		Where("process_type = ?", filter.ProcessType).
		Where(`
			tenant_id = ?
			OR (tenant_id IS NULL AND industry_type = ?)
			OR (tenant_id IS NULL AND industry_type = ?)
		`, filter.TenantID, filter.IndustryType, domain.IndustryGeneral)

	if filter.WarehouseID != nil {
		q = q.Where("(warehouse_id IS NULL OR warehouse_id = ?)", *filter.WarehouseID)
	} else {
		q = q.Where("warehouse_id IS NULL")
	}
	if filter.ProductID != nil {
		q = q.Where("(product_id IS NULL OR product_id = ?)", *filter.ProductID)
	} else {
		q = q.Where("product_id IS NULL")
	}
	if filter.CategoryID != nil {
		q = q.Where("(category_id IS NULL OR category_id = ?)", *filter.CategoryID)
	} else {
		q = q.Where("category_id IS NULL")
	}

	err := q.Order("tenant_id NULLS LAST, warehouse_id NULLS LAST, product_id NULLS LAST, category_id NULLS LAST").
		Find(&forms).Error
	return forms, err
}

func (r *formRepository) CreateVersion(ctx context.Context, version *domain.FormVersion, fields []*domain.FormField) error {
	db := r.db(ctx)
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(version).Error; err != nil {
			return err
		}
		for _, field := range fields {
			field.FormID = version.FormID
			field.FormVersionID = version.ID
			field.TenantID = version.TenantID
		}
		if len(fields) > 0 {
			if err := tx.Create(&fields).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *formRepository) FindVersionByID(ctx context.Context, id uuid.UUID) (*domain.FormVersion, error) {
	var version domain.FormVersion
	err := r.db(ctx).
		Preload("Fields", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, field_label ASC")
		}).
		Where("id = ?", id).
		First(&version).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("form version")
	}
	return &version, err
}

func (r *formRepository) FindActiveVersion(ctx context.Context, formID uuid.UUID) (*domain.FormVersion, error) {
	var version domain.FormVersion
	err := r.db(ctx).
		Preload("Fields", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, field_label ASC")
		}).
		Where("form_id = ? AND is_active = TRUE", formID).
		First(&version).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("active form version")
	}
	return &version, err
}

func (r *formRepository) ActivateVersion(ctx context.Context, formID, versionID uuid.UUID) error {
	db := r.db(ctx)
	return db.Transaction(func(tx *gorm.DB) error {
		var version domain.FormVersion
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND form_id = ?", versionID, formID).
			First(&version).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperr.ErrNotFound("form version")
			}
			return err
		}
		if err := tx.Model(&domain.FormVersion{}).
			Where("form_id = ?", formID).
			Updates(map[string]any{"is_active": false}).Error; err != nil {
			return err
		}
		if err := tx.Model(&domain.FormVersion{}).
			Where("id = ?", versionID).
			Updates(map[string]any{"is_active": true, "activated_at": gorm.Expr("NOW()")}).Error; err != nil {
			return err
		}
		return tx.Model(&domain.Form{}).
			Where("id = ?", formID).
			Updates(map[string]any{
				"active_version_id": versionID,
				"current_version":   version.VersionNo,
				"updated_at":        gorm.Expr("NOW()"),
			}).Error
	})
}

func (r *formRepository) CountSubmissionsByVersion(ctx context.Context, versionID uuid.UUID) (int64, error) {
	var count int64
	err := r.db(ctx).
		Model(&domain.FormSubmission{}).
		Where("form_version_id = ?", versionID).
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	var legacyCount int64
	err = r.db(ctx).
		Model(&domain.TransactionExtension{}).
		Where("form_version_id = ?", versionID).
		Count(&legacyCount).Error
	return count + legacyCount, err
}

func (r *formRepository) ReplaceVersionFields(ctx context.Context, versionID uuid.UUID, fields []*domain.FormField) error {
	db := r.db(ctx)
	return db.Transaction(func(tx *gorm.DB) error {
		count, err := r.countSubmissionsByVersionTx(tx, versionID)
		if err != nil {
			return err
		}
		if count > 0 {
			return apperr.ErrConflict("form version is immutable because submissions already exist")
		}

		var version domain.FormVersion
		if err := tx.Where("id = ?", versionID).First(&version).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperr.ErrNotFound("form version")
			}
			return err
		}
		if err := tx.Where("form_version_id = ?", versionID).Delete(&domain.FormField{}).Error; err != nil {
			return err
		}
		for _, field := range fields {
			field.FormID = version.FormID
			field.FormVersionID = version.ID
			field.TenantID = version.TenantID
		}
		if len(fields) == 0 {
			return nil
		}
		return tx.Create(&fields).Error
	})
}

func (r *formRepository) FindFieldsByVersion(ctx context.Context, versionID uuid.UUID) ([]*domain.FormField, error) {
	var fields []*domain.FormField
	err := r.db(ctx).
		Where("form_version_id = ?", versionID).
		Order("sort_order ASC, field_label ASC").
		Find(&fields).Error
	return fields, err
}

func (r *formRepository) SaveSubmission(ctx context.Context, submission *domain.FormSubmission) error {
	return r.db(ctx).Create(submission).Error
}

func (r *formRepository) FindSubmissionsByReference(ctx context.Context, tenantID uuid.UUID, referenceType string, referenceID uuid.UUID) ([]*domain.FormSubmission, error) {
	var submissions []*domain.FormSubmission
	err := r.db(ctx).
		Where("tenant_id = ? AND reference_type = ? AND reference_id = ?", tenantID, referenceType, referenceID).
		Order("submitted_at DESC").
		Find(&submissions).Error
	return submissions, err
}

func (r *formRepository) SaveTransactionExtension(ctx context.Context, ext *domain.TransactionExtension) error {
	return r.db(ctx).Create(ext).Error
}

func (r *formRepository) FindTransactionExtensions(ctx context.Context, tenantID, refID uuid.UUID, refType int16) ([]*domain.TransactionExtension, error) {
	var extensions []*domain.TransactionExtension
	err := r.db(ctx).
		Where("tenant_id = ? AND reference_id = ? AND reference_type = ?", tenantID, refID, refType).
		Order("created_at DESC").
		Find(&extensions).Error
	return extensions, err
}

func (r *formRepository) countSubmissionsByVersionTx(tx *gorm.DB, versionID uuid.UUID) (int64, error) {
	var submissions int64
	if err := tx.Model(&domain.FormSubmission{}).
		Where("form_version_id = ?", versionID).
		Count(&submissions).Error; err != nil {
		return 0, err
	}
	var extensions int64
	if err := tx.Model(&domain.TransactionExtension{}).
		Where("form_version_id = ?", versionID).
		Count(&extensions).Error; err != nil {
		return 0, err
	}
	return submissions + extensions, nil
}

func applyFormFilter(q *gorm.DB, filter FormFilter) *gorm.DB {
	if filter.TenantID != nil {
		q = q.Where("tenant_id = ?", *filter.TenantID)
	}
	if filter.WarehouseID != nil {
		q = q.Where("warehouse_id = ?", *filter.WarehouseID)
	}
	if filter.IndustryType != "" {
		q = q.Where("industry_type = ?", filter.IndustryType)
	}
	if filter.ProcessType != "" {
		q = q.Where("process_type = ?", filter.ProcessType)
	}
	if filter.ProductID != nil {
		q = q.Where("product_id = ?", *filter.ProductID)
	}
	if filter.CategoryID != nil {
		q = q.Where("category_id = ?", *filter.CategoryID)
	}
	if filter.FormCode != "" {
		q = q.Where("form_code = ?", filter.FormCode)
	}
	if filter.IsActive != nil {
		q = q.Where("is_active = ?", *filter.IsActive)
	}
	return q
}
