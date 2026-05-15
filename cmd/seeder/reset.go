package main

import (
	"fmt"

	"gorm.io/gorm"
)

func ResetAllData() error {
	for name, db := range map[string]*gorm.DB{
		"core":     dbManager.Core(),
		"iam":      dbManager.IAM(),
		"platform": dbManager.Platform(),
		"auditlog": dbManager.AuditLog(),
	} {
		if err := truncateUserTables(db); err != nil {
			return fmt.Errorf("reset %s database: %w", name, err)
		}
	}
	return nil
}

func truncateUserTables(db *gorm.DB) error {
	var tableList string
	if err := db.Raw(`
SELECT COALESCE(string_agg(format('%I.%I', schemaname, tablename), ', '), '')
FROM pg_tables
WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
  AND NOT (schemaname = 'public' AND tablename = 'schema_migrations')
`).Scan(&tableList).Error; err != nil {
		return err
	}

	if tableList == "" {
		return nil
	}

	return db.Exec("TRUNCATE TABLE " + tableList + " RESTART IDENTITY CASCADE").Error
}
