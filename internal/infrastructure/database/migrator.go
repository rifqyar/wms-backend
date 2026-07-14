package database

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

const migrationTable = "public.schema_migrations"

type sqlMigration struct {
	ID       string
	Path     string
	TargetDB DBKey
	Module   string
	Sequence int
}

var migrationModuleOrder = map[string]int{
	"shared":     10,
	"master":     20,
	"rules":      30,
	"forms":      40,
	"erp":        45,
	"oms":        50,
	"wms":        60,
	"inventory":  70,
	"task":       80,
	"tms":        90,
	"projection": 100,
	"dashboard":  110,
	"reporting":  120,
	"workflow":   130,
}

// RunMigrations discovers and applies all *.up.sql migrations.
// Applied migrations are tracked per-database in public.schema_migrations.
func (m *Manager) RunMigrations() error {
	root, err := findProjectRoot()
	if err != nil {
		return err
	}

	migrations, err := discoverSQLMigrations(root)
	if err != nil {
		return err
	}

	for _, migration := range migrations {
		db := m.DB(migration.TargetDB)
		if err := ensureMigrationTable(db); err != nil {
			return fmt.Errorf("ensure migration table [%s]: %w", migration.TargetDB, err)
		}

		applied, err := isMigrationApplied(db, migration.ID)
		if err != nil {
			return fmt.Errorf("check migration [%s]: %w", migration.ID, err)
		}
		if applied {
			continue
		}

		sqlBytes, err := os.ReadFile(migration.Path)
		if err != nil {
			return fmt.Errorf("read migration [%s]: %w", migration.Path, err)
		}

		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec(string(sqlBytes)).Error; err != nil {
				return err
			}
			return tx.Exec(
				`INSERT INTO `+migrationTable+` (id) VALUES (?)`,
				migration.ID,
			).Error
		}); err != nil {
			return fmt.Errorf("apply migration [%s]: %w", migration.ID, err)
		}

		m.log.Info("sql migration applied",
			zap.String("id", migration.ID),
			zap.String("db", string(migration.TargetDB)),
		)
	}

	return nil
}

func discoverSQLMigrations(root string) ([]sqlMigration, error) {
	internalPath := filepath.Join(root, "internal")
	var migrations []sqlMigration

	err := filepath.WalkDir(internalPath, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".up.sql") {
			return nil
		}
		if !strings.Contains(filepath.ToSlash(path), "/migrations/") {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		migrations = append(migrations, sqlMigration{
			ID:       relSlash,
			Path:     path,
			TargetDB: resolveTargetDB(relSlash),
			Module:   resolveMigrationModule(relSlash),
			Sequence: resolveMigrationSequence(relSlash),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(migrations, func(i, j int) bool {
		if migrations[i].TargetDB != migrations[j].TargetDB {
			return migrations[i].TargetDB < migrations[j].TargetDB
		}
		if migrations[i].Sequence != migrations[j].Sequence {
			return migrations[i].Sequence < migrations[j].Sequence
		}
		leftOrder := migrationOrder(migrations[i].Module)
		rightOrder := migrationOrder(migrations[j].Module)
		if leftOrder != rightOrder {
			return leftOrder < rightOrder
		}
		return migrations[i].ID < migrations[j].ID
	})

	return migrations, nil
}

func resolveMigrationModule(relPath string) string {
	parts := strings.Split(filepath.ToSlash(relPath), "/")
	if len(parts) >= 2 && parts[0] == "internal" {
		return parts[1]
	}
	return ""
}

func resolveMigrationSequence(relPath string) int {
	fileName := filepath.Base(filepath.ToSlash(relPath))
	prefix, _, ok := strings.Cut(fileName, "_")
	if !ok {
		return 1000000
	}
	sequence, err := strconv.Atoi(prefix)
	if err != nil {
		return 1000000
	}
	return sequence
}

func migrationOrder(module string) int {
	if order, ok := migrationModuleOrder[module]; ok {
		return order
	}
	return 1000
}

func resolveTargetDB(relPath string) DBKey {
	switch {
	case strings.HasPrefix(relPath, "internal/iam/"):
		return DBIAM
	case strings.HasPrefix(relPath, "internal/platform/"):
		return DBPlatform
	default:
		return DBCore
	}
}

func ensureMigrationTable(db *gorm.DB) error {
	return db.Exec(`
CREATE TABLE IF NOT EXISTS public.schema_migrations (
	id TEXT PRIMARY KEY,
	applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)`).Error
}

func isMigrationApplied(db *gorm.DB, migrationID string) (bool, error) {
	var count int64
	err := db.Raw(
		`SELECT COUNT(1) FROM `+migrationTable+` WHERE id = ?`,
		migrationID,
	).Scan(&count).Error
	return count > 0, err
}

func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, statErr := os.Stat(filepath.Join(dir, "go.mod")); statErr == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("unable to locate project root from working directory")
		}
		dir = parent
	}
}
