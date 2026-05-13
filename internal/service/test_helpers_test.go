package service

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	"ikuaipasser/internal/config"
	"ikuaipasser/internal/database"
	"ikuaipasser/internal/domain/entity"
	"ikuaipasser/internal/ikuai"
)

func newTestDeps(t *testing.T) *Dependencies {
	t.Helper()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")
	manager, err := config.LoadOrInit(configPath)
	if err != nil {
		t.Fatalf("LoadOrInit() error = %v", err)
	}

	cfg := manager.Get()
	cfg.DBPath = filepath.Join(dir, "test.db")
	cfg.PortRangeStart = 1
	cfg.PortRangeEnd = 65535
	cfg.PortSearchRadius = 8

	content, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatalf("yaml marshal error = %v", err)
	}
	if err := os.WriteFile(configPath, content, 0o600); err != nil {
		t.Fatalf("write config error = %v", err)
	}

	manager, err = config.LoadOrInit(configPath)
	if err != nil {
		t.Fatalf("reload config error = %v", err)
	}

	db, err := database.Open(manager.Get())
	if err != nil {
		t.Fatalf("database.Open() error = %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("database.Migrate() error = %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB() error = %v", err)
	}
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	return NewDependencies(manager, db, ikuai.NewFactory(db))
}

type seededGraph struct {
	Router       entity.IKuaiRouter
	AccelerateIP entity.AccelerateIP
	Node         entity.Node
	Instance     entity.Instance
	Service      entity.ServiceRecord
	Relation     entity.NodeAccelerateIP
}

func seedGraph(t *testing.T, deps *Dependencies, routerType string) seededGraph {
	t.Helper()

	router := entity.IKuaiRouter{
		Name:       "router-a",
		RouterType: routerType,
		BaseURL:    "http://127.0.0.1",
		Username:   "admin",
		Password:   "admin",
		Enabled:    true,
	}
	if err := deps.DB.Create(&router).Error; err != nil {
		t.Fatalf("create router error = %v", err)
	}

	accelerateIP := entity.AccelerateIP{
		IKuaiRouterID:  router.ID,
		Name:           "北京43",
		LineField:      "wan1",
		DisplayAddress: "speed.example.com",
		PortRangeStart: entity.DefaultAcceleratePortRangeStart,
		PortRangeEnd:   entity.DefaultAcceleratePortRangeEnd,
		Enabled:        true,
		DefaultVisible: true,
	}
	if err := deps.DB.Create(&accelerateIP).Error; err != nil {
		t.Fatalf("create accelerate ip error = %v", err)
	}

	hostMapped := 22123
	node := entity.Node{
		Name:    "node-a",
		HostIP:  "10.0.0.10",
		Enabled: true,
	}
	if err := deps.DB.Create(&node).Error; err != nil {
		t.Fatalf("create node error = %v", err)
	}

	instance := entity.Instance{
		NodeID:  node.ID,
		Name:    "vps-a",
		NatIP:   "172.16.0.8",
		Enabled: true,
	}
	if err := deps.DB.Create(&instance).Error; err != nil {
		t.Fatalf("create instance error = %v", err)
	}

	service := entity.ServiceRecord{
		InstanceID:     instance.ID,
		Name:           "ssh",
		Protocol:       entity.ProtocolTCP,
		InternalPort:   22,
		HostMappedPort: &hostMapped,
		Enabled:        true,
	}
	if err := deps.DB.Create(&service).Error; err != nil {
		t.Fatalf("create service error = %v", err)
	}

	relation := entity.NodeAccelerateIP{
		NodeID:         node.ID,
		AccelerateIPID: accelerateIP.ID,
		Enabled:        true,
		Visible:        true,
	}
	if err := deps.DB.Create(&relation).Error; err != nil {
		t.Fatalf("create relation error = %v", err)
	}

	return seededGraph{
		Router:       router,
		AccelerateIP: accelerateIP,
		Node:         node,
		Instance:     instance,
		Service:      service,
		Relation:     relation,
	}
}
