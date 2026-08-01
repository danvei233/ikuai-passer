package database

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"ikuaipasser/internal/domain/entity"
)

func TestPortMappingRouterRuleIndexIgnoresSoftDeletedRows(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "index.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open database error = %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql database error = %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	ruleID := "7"
	deleted := minimalPortMapping(1, 30001, &ruleID)
	deleted.DeletedAt = gorm.DeletedAt{Time: time.Now(), Valid: true}
	if err := db.Create(&deleted).Error; err != nil {
		t.Fatalf("create soft-deleted mapping error = %v", err)
	}

	active := minimalPortMapping(1, 30002, &ruleID)
	if err := db.Create(&active).Error; err != nil {
		t.Fatalf("soft-deleted rule id should be reusable: %v", err)
	}

	duplicate := minimalPortMapping(1, 30003, &ruleID)
	if err := db.Create(&duplicate).Error; err == nil {
		t.Fatal("expected duplicate active router rule id to fail")
	}
}

func minimalPortMapping(routerID uint, externalPort int, ruleID *string) entity.PortMapping {
	return entity.PortMapping{
		ServiceRecordID:    1,
		InstanceID:         1,
		NodeID:             1,
		IKuaiRouterID:      routerID,
		AccelerateIPID:     1,
		RouterTypeSnapshot: entity.RouterTypeLevel1,
		Protocol:           entity.ProtocolTCP,
		ExternalPort:       externalPort,
		IKuaiRuleID:        ruleID,
		Status:             entity.PortMappingActive,
	}
}
