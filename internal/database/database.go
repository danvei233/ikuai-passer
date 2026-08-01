package database

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	mysqldriver "gorm.io/driver/mysql"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"ikuaipasser/internal/config"
	"ikuaipasser/internal/domain/entity"
)

func Open(cfg config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch cfg.DBDriver {
	case "sqlite":
		dbPath := cfg.DBPath
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil && filepath.Dir(dbPath) != "." {
			return nil, err
		}
		dialector = sqlite.Open(dbPath)
	case "mysql":
		dialector = mysqldriver.Open(cfg.DBPath)
	case "postgres":
		dialector = pgdriver.Open(cfg.DBPath)
	default:
		return nil, fmt.Errorf("unsupported db driver: %s", cfg.DBDriver)
	}

	return gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
}

func Migrate(db *gorm.DB) error {
	if db == nil {
		return errors.New("db is nil")
	}

	if err := db.AutoMigrate(
		&entity.IKuaiRouter{},
		&entity.AccelerateIP{},
		&entity.Node{},
		&entity.Instance{},
		&entity.ServiceRecord{},
		&entity.NodeAccelerateIP{},
		&entity.PortMapping{},
	); err != nil {
		return err
	}

	if err := db.Model(&entity.AccelerateIP{}).
		Where("port_range_start = 0").
		Update("port_range_start", entity.DefaultAcceleratePortRangeStart).Error; err != nil {
		return err
	}
	if err := db.Model(&entity.AccelerateIP{}).
		Where("port_range_end = 0").
		Update("port_range_end", entity.DefaultAcceleratePortRangeEnd).Error; err != nil {
		return err
	}

	if db.Dialector.Name() == "sqlite" {
		if err := db.Exec(`
			CREATE UNIQUE INDEX IF NOT EXISTS uk_port_mappings_slot
			ON port_mappings (accelerate_ip_id, protocol, external_port)
			WHERE deleted_at IS NULL;
		`).Error; err != nil {
			return err
		}
		if err := db.Exec(`
			DROP INDEX IF EXISTS uk_port_mappings_router_rule;
		`).Error; err != nil {
			return err
		}
		if err := db.Exec(`
			CREATE UNIQUE INDEX IF NOT EXISTS uk_port_mappings_router_rule
			ON port_mappings (ikuai_router_id, ikuai_rule_id)
			WHERE deleted_at IS NULL AND ikuai_rule_id IS NOT NULL AND ikuai_rule_id <> '';
		`).Error; err != nil {
			return err
		}
	}

	return nil
}
