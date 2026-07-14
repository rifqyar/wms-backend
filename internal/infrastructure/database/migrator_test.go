package database

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDiscoverSQLMigrationsSortsBySequenceBeforeModule(t *testing.T) {
	root := t.TempDir()
	files := []string{
		"internal/oms/migrations/000003_sales_order_enterprise_gaps.up.sql",
		"internal/wms/migrations/000001_wms_schema.up.sql",
		"internal/oms/migrations/000001_oms_schema.up.sql",
	}

	for _, file := range files {
		path := filepath.Join(root, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("MkdirAll(%q): %v", path, err)
		}
		if err := os.WriteFile(path, []byte("-- test\n"), 0o644); err != nil {
			t.Fatalf("WriteFile(%q): %v", path, err)
		}
	}

	migrations, err := discoverSQLMigrations(root)
	if err != nil {
		t.Fatalf("discoverSQLMigrations() error = %v", err)
	}

	var ids []string
	for _, migration := range migrations {
		ids = append(ids, migration.ID)
	}

	want := []string{
		"internal/oms/migrations/000001_oms_schema.up.sql",
		"internal/wms/migrations/000001_wms_schema.up.sql",
		"internal/oms/migrations/000003_sales_order_enterprise_gaps.up.sql",
	}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("migration order mismatch\n got: %v\nwant: %v", ids, want)
	}
}
