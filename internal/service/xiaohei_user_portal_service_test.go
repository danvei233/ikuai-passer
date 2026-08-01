package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ikuaipasser/internal/domain/entity"
)

func TestUserCreateAccelerateMappingCreatesLocalMapping(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	_, ikuaiServer := newServiceMockIKuai(t)
	defer ikuaiServer.Close()

	xiaoheiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer user-token" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/v1/me":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":       2234547329,
				"username": "tester",
			})
		case "/api/v1/vps":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"id":           8,
						"name":         "ecs-user-a",
						"status":       "running",
						"admin_status": "normal",
						"access_info": map[string]any{
							"remote_ip": "lab.example.net",
						},
					},
				},
			})
		case "/api/v1/vps/8/ports":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{
						"id":        990,
						"name":      "mc",
						"port_type": "tcp",
						"sport":     "31000",
						"dport":     "25565",
						"api_url":   "lab.example.net",
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer xiaoheiServer.Close()

	if err := deps.ConfigManager.UpdateXiaoheiAdmin(xiaoheiServer.URL, "admin-api-key", 15); err != nil {
		t.Fatalf("UpdateXiaoheiAdmin() error = %v", err)
	}

	graph := seedGraph(t, deps, entity.RouterTypeLevel2)
	graph.Router.BaseURL = ikuaiServer.URL
	if err := deps.DB.Save(&graph.Router).Error; err != nil {
		t.Fatalf("update router error = %v", err)
	}
	graph.Instance.ExternalSource = xiaoheiExternalSource
	graph.Instance.ExternalID = "8"
	graph.Instance.NatIP = "10.77.9.7"
	if err := deps.DB.Save(&graph.Instance).Error; err != nil {
		t.Fatalf("update instance error = %v", err)
	}

	preferred := 45001
	svc := NewXiaoheiUserPortalService(deps)
	result, err := svc.CreateAccelerateMapping(context.Background(), "user-token", CreateUserAccelerateMappingReq{
		VPSID:                 8,
		AccelerateIPID:        graph.AccelerateIP.ID,
		SourcePortMappingID:   990,
		Name:                  "mc",
		PreferredExternalPort: &preferred,
	})
	if err != nil {
		t.Fatalf("CreateAccelerateMapping() error = %v", err)
	}
	if result.Address.Address != "speed.example.com:45001" {
		t.Fatalf("unexpected address %q", result.Address.Address)
	}

	var mapping entity.PortMapping
	if err := deps.DB.First(&mapping, result.MappingID).Error; err != nil {
		t.Fatalf("load mapping error = %v", err)
	}
	if mapping.Status != entity.PortMappingActive {
		t.Fatalf("expected active mapping, got %q", mapping.Status)
	}
	if mapping.TargetIP != "10.77.9.7" || mapping.TargetPort != 25565 {
		t.Fatalf("expected level2 target from instance natip, got %s:%d", mapping.TargetIP, mapping.TargetPort)
	}

	var serviceRecord entity.ServiceRecord
	if err := deps.DB.First(&serviceRecord, mapping.ServiceRecordID).Error; err != nil {
		t.Fatalf("load service record error = %v", err)
	}
	if serviceRecord.Name != "mc" || serviceRecord.InternalPort != 25565 {
		t.Fatalf("unexpected service record %+v", serviceRecord)
	}
	if serviceRecord.HostMappedPort == nil || *serviceRecord.HostMappedPort != 31000 {
		t.Fatalf("expected host mapped port from sport, got %+v", serviceRecord.HostMappedPort)
	}

	secondPreferred := 45002
	second, err := svc.CreateAccelerateMapping(context.Background(), "user-token", CreateUserAccelerateMappingReq{
		VPSID:                 8,
		AccelerateIPID:        graph.AccelerateIP.ID,
		SourcePortMappingID:   990,
		Name:                  "mc-second",
		PreferredExternalPort: &secondPreferred,
	})
	if err != nil {
		t.Fatalf("second CreateAccelerateMapping() error = %v", err)
	}
	if second.MappingID == result.MappingID {
		t.Fatalf("same VPS must create a new mapping id, got %d", second.MappingID)
	}
	if second.Address.Address != "speed.example.com:45002" {
		t.Fatalf("unexpected second address %q", second.Address.Address)
	}

	var mappingCount int64
	if err := deps.DB.Model(&entity.PortMapping{}).
		Where("instance_id = ?", graph.Instance.ID).
		Count(&mappingCount).Error; err != nil {
		t.Fatalf("count mappings error = %v", err)
	}
	if mappingCount != 2 {
		t.Fatalf("same VPS mapping count = %d, want 2", mappingCount)
	}
}

func TestUserCreateAccelerateMappingLevel1UsesSourceSport(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	_, ikuaiServer := newServiceMockIKuai(t)
	defer ikuaiServer.Close()

	xiaoheiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer user-token" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/v1/me":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":       2234547329,
				"username": "tester",
			})
		case "/api/v1/vps":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"id": 8, "name": "ecs-user-a", "status": "running", "admin_status": "normal"},
				},
			})
		case "/api/v1/vps/8/ports":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{
						"id":        991,
						"name":      "panel",
						"port_type": "tcp/udp",
						"sport":     "30123",
						"dport":     "8080",
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer xiaoheiServer.Close()

	if err := deps.ConfigManager.UpdateXiaoheiAdmin(xiaoheiServer.URL, "admin-api-key", 15); err != nil {
		t.Fatalf("UpdateXiaoheiAdmin() error = %v", err)
	}

	graph := seedGraph(t, deps, entity.RouterTypeLevel1)
	graph.Router.BaseURL = ikuaiServer.URL
	if err := deps.DB.Save(&graph.Router).Error; err != nil {
		t.Fatalf("update router error = %v", err)
	}
	graph.Instance.ExternalSource = xiaoheiExternalSource
	graph.Instance.ExternalID = "8"
	graph.Instance.NatIP = "10.77.9.7"
	if err := deps.DB.Save(&graph.Instance).Error; err != nil {
		t.Fatalf("update instance error = %v", err)
	}

	preferred := 45002
	svc := NewXiaoheiUserPortalService(deps)
	result, err := svc.CreateAccelerateMapping(context.Background(), "user-token", CreateUserAccelerateMappingReq{
		VPSID:                 8,
		AccelerateIPID:        graph.AccelerateIP.ID,
		SourcePortMappingID:   991,
		PreferredExternalPort: &preferred,
	})
	if err != nil {
		t.Fatalf("CreateAccelerateMapping() error = %v", err)
	}

	var mapping entity.PortMapping
	if err := deps.DB.First(&mapping, result.MappingID).Error; err != nil {
		t.Fatalf("load mapping error = %v", err)
	}
	if mapping.TargetIP != graph.Node.HostIP || mapping.TargetPort != 30123 {
		t.Fatalf("expected level1 target from node host ip and source sport, got %s:%d", mapping.TargetIP, mapping.TargetPort)
	}
}

func TestUserUpdateAndDeleteAccelerateMapping(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	_, ikuaiServer := newServiceMockIKuai(t)
	defer ikuaiServer.Close()

	xiaoheiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer user-token" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/v1/me":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":       2234547329,
				"username": "tester",
			})
		case "/api/v1/vps":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"id": 8, "name": "ecs-user-a", "status": "running", "admin_status": "normal"},
				},
			})
		case "/api/v1/vps/8/ports":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{
						"id":        990,
						"name":      "ssh",
						"port_type": "tcp",
						"sport":     "31000",
						"dport":     "22",
					},
					{
						"id":        991,
						"name":      "web",
						"port_type": "tcp",
						"sport":     "31080",
						"dport":     "8080",
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer xiaoheiServer.Close()

	if err := deps.ConfigManager.UpdateXiaoheiAdmin(xiaoheiServer.URL, "admin-api-key", 15); err != nil {
		t.Fatalf("UpdateXiaoheiAdmin() error = %v", err)
	}

	graph := seedGraph(t, deps, entity.RouterTypeLevel2)
	graph.Router.BaseURL = ikuaiServer.URL
	if err := deps.DB.Save(&graph.Router).Error; err != nil {
		t.Fatalf("update router error = %v", err)
	}
	graph.Instance.ExternalSource = xiaoheiExternalSource
	graph.Instance.ExternalID = "8"
	graph.Instance.NatIP = "10.77.9.7"
	if err := deps.DB.Save(&graph.Instance).Error; err != nil {
		t.Fatalf("update instance error = %v", err)
	}

	svc := NewXiaoheiUserPortalService(deps)
	preferred := 45010
	created, err := svc.CreateAccelerateMapping(context.Background(), "user-token", CreateUserAccelerateMappingReq{
		VPSID:                 8,
		AccelerateIPID:        graph.AccelerateIP.ID,
		SourcePortMappingID:   990,
		PreferredExternalPort: &preferred,
	})
	if err != nil {
		t.Fatalf("CreateAccelerateMapping() error = %v", err)
	}

	updated, err := svc.UpdateAccelerateMapping(context.Background(), "user-token", created.MappingID, UpdateUserAccelerateMappingReq{
		VPSID:               8,
		AccelerateIPID:      graph.AccelerateIP.ID,
		SourcePortMappingID: 991,
		Name:                "用户 Web",
		ExternalPort:        45011,
	})
	if err != nil {
		t.Fatalf("UpdateAccelerateMapping() error = %v", err)
	}
	if updated.Address.Address != "speed.example.com:45011" {
		t.Fatalf("unexpected updated address %q", updated.Address.Address)
	}

	var mapping entity.PortMapping
	if err := deps.DB.First(&mapping, created.MappingID).Error; err != nil {
		t.Fatalf("load mapping error = %v", err)
	}
	if mapping.ExternalPort != 45011 || mapping.TargetPort != 8080 {
		t.Fatalf("expected updated external/target port, got external=%d target=%d", mapping.ExternalPort, mapping.TargetPort)
	}

	overview, err := svc.Overview(context.Background(), "user-token")
	if err != nil {
		t.Fatalf("Overview() error = %v", err)
	}
	if len(overview.Items) != 1 || len(overview.Items[0].Addresses) != 1 {
		t.Fatalf("expected one visible address, got %+v", overview.Items)
	}
	address := overview.Items[0].Addresses[0]
	if address.MappingID != created.MappingID || address.SourcePortMappingID != 991 || address.ExternalPort != 45011 {
		t.Fatalf("overview did not return editable address fields: %+v", address)
	}

	if err := svc.DeleteAccelerateMapping(context.Background(), "user-token", created.MappingID); err != nil {
		t.Fatalf("DeleteAccelerateMapping() error = %v", err)
	}

	var deleted entity.PortMapping
	if err := deps.DB.Unscoped().First(&deleted, created.MappingID).Error; err != nil {
		t.Fatalf("load deleted mapping error = %v", err)
	}
	if !deleted.DeletedAt.Valid || deleted.Status != entity.PortMappingDeleted {
		t.Fatalf("expected soft-deleted mapping, got status=%q deleted=%v", deleted.Status, deleted.DeletedAt.Valid)
	}

	overview, err = svc.Overview(context.Background(), "user-token")
	if err != nil {
		t.Fatalf("Overview() after delete error = %v", err)
	}
	if len(overview.Items) != 1 || len(overview.Items[0].Addresses) != 0 {
		t.Fatalf("expected no visible addresses after delete, got %+v", overview.Items)
	}
}
