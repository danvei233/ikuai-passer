package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ikuaipasser/internal/domain/entity"
)

func TestXiaoheiIntegrationServicePreviewAndSync(t *testing.T) {
	t.Parallel()

	lightboatServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.php/api/cloud/hostinfo":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 1,
				"msg":  "succ",
				"data": map[string]any{
					"id":             68,
					"user_id":        22,
					"area_id":        1,
					"area_name":      "A",
					"line_name":      "Line A",
					"line_id":        3,
					"node_name":      "Node A",
					"node_id":        99,
					"host_name":      "vm-79ak47",
					"cpu":            4,
					"memory":         8,
					"hard_disks":     80,
					"bandwidth":      100,
					"ip":             "10.77.9.7",
					"local_ip":       "192.168.10.6",
					"remote_ip":      "c1.example.com:10011",
					"os_name":        "Debian 12",
					"state":          2,
					"is_nat":         1,
					"port_num":       20,
					"panel_password": "panel",
					"vnc_password":   "vnc",
					"os_password":    "os",
				},
			})
		case "/index.php/api/cloud/nat_acl_list":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 1,
				"msg":  "succ",
				"data": []map[string]any{
					{
						"id":        1149,
						"host_id":   68,
						"host_name": "vm-79ak47",
						"name":      "minecraft",
						"port_type": "all",
						"sport":     "30001",
						"dport":     "25565",
						"api_url":   "c1.example.com",
						"dip":       "10.77.9.7",
						"sys":       1,
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer lightboatServer.Close()

	xiaoheiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/admin/api/v1/vps":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"id":                     501,
						"user_id":                88,
						"goods_type_id":          1,
						"automation_instance_id": "68",
						"name":                   "vm-a",
						"line_id":                3,
						"status":                 "running",
						"admin_status":           "normal",
						"access_info": map[string]any{
							"remote_ip": "c1.example.com:10011",
						},
					},
				},
				"total": 1,
			})
		case "/admin/api/v1/goods-types":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"ID":                   1,
						"Name":                 "NAT VPS",
						"AutomationCategory":   "automation",
						"AutomationPluginID":   "lightboat",
						"AutomationInstanceID": "default",
						"Active":               true,
						"SortOrder":            1,
					},
				},
			})
		case "/admin/api/v1/plugins/automation/lightboat/default/config":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"config_json": `{"base_url":"` + lightboatServer.URL + `","api_key":"lb-key","timeout_sec":15}`,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer xiaoheiServer.Close()

	deps := newTestDeps(t)
	if err := deps.ConfigManager.UpdateXiaoheiAdmin(xiaoheiServer.URL, "xh-key", 15); err != nil {
		t.Fatalf("UpdateXiaoheiAdmin() error = %v", err)
	}

	svc := NewXiaoheiIntegrationService(deps)
	preview, err := svc.Preview(context.Background(), XiaoheiSyncPreviewReq{
		Limit:        10,
		SyncServices: true,
	})
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	if len(preview.Items) != 1 {
		t.Fatalf("expected one preview item, got %d", len(preview.Items))
	}
	if preview.Items[0].NatIP != "10.77.9.7" || preview.Items[0].NodeName != "Node A" || preview.Items[0].PortMappingCount != 1 {
		t.Fatalf("unexpected preview item: %+v", preview.Items[0])
	}

	result, err := svc.Sync(context.Background(), XiaoheiSyncReq{
		Limit:        10,
		SyncServices: true,
	})
	if err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	if result.InstanceCreated != 1 || result.NodeCreated != 1 || result.ServiceCreated != 1 {
		t.Fatalf("unexpected sync result: %+v", result)
	}

	var nodes []entity.Node
	if err := deps.DB.Find(&nodes).Error; err != nil {
		t.Fatalf("load nodes error = %v", err)
	}
	if len(nodes) != 1 || nodes[0].ExternalSource != xiaoheiExternalSource {
		t.Fatalf("unexpected nodes: %+v", nodes)
	}
	if nodes[0].HostIP != "" {
		t.Fatalf("sync must not infer node host_ip, got %q", nodes[0].HostIP)
	}
	nodes[0].HostIP = "10.203.18.66"
	if err := deps.DB.Save(&nodes[0]).Error; err != nil {
		t.Fatalf("save manual node host ip error = %v", err)
	}
	if _, err := svc.Sync(context.Background(), XiaoheiSyncReq{Limit: 10}); err != nil {
		t.Fatalf("second Sync() error = %v", err)
	}
	var reloadedNode entity.Node
	if err := deps.DB.First(&reloadedNode, nodes[0].ID).Error; err != nil {
		t.Fatalf("reload node error = %v", err)
	}
	if reloadedNode.HostIP != "10.203.18.66" {
		t.Fatalf("sync must preserve manual node host_ip, got %q", reloadedNode.HostIP)
	}

	var instances []entity.Instance
	if err := deps.DB.Find(&instances).Error; err != nil {
		t.Fatalf("load instances error = %v", err)
	}
	if len(instances) != 1 {
		t.Fatalf("expected one instance, got %d", len(instances))
	}
	if instances[0].NatIP != "10.77.9.7" || instances[0].ExternalHostID != "68" {
		t.Fatalf("unexpected instance: %+v", instances[0])
	}

	var services []entity.ServiceRecord
	if err := deps.DB.Find(&services).Error; err != nil {
		t.Fatalf("load services error = %v", err)
	}
	if len(services) != 1 || services[0].InternalPort != 25565 || services[0].Protocol != entity.ProtocolTCPUDP {
		t.Fatalf("unexpected services: %+v", services)
	}
}

func TestXiaoheiIntegrationServicePreviewKeepsGoodItemsWhenHostInfoFails(t *testing.T) {
	t.Parallel()

	lightboatServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.php/api/cloud/hostinfo":
			if r.FormValue("host_id") == "69" {
				http.Error(w, `{"code":8,"message":"Trying to get property 'ip' of non-object"}`, http.StatusInternalServerError)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 1,
				"msg":  "succ",
				"data": map[string]any{
					"id":         68,
					"line_id":    3,
					"node_name":  "Node A",
					"node_id":    99,
					"host_name":  "vm-ok",
					"ip":         "10.77.9.7",
					"local_ip":   "192.168.10.6",
					"remote_ip":  "c1.example.com:10011",
					"state":      2,
					"is_nat":     1,
					"port_num":   20,
					"memory":     4,
					"hard_disks": 40,
				},
			})
		case "/index.php/api/cloud/nat_acl_list":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 1,
				"msg":  "succ",
				"data": []map[string]any{},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer lightboatServer.Close()

	xiaoheiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/admin/api/v1/vps":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"id":                     501,
						"user_id":                88,
						"goods_type_id":          1,
						"automation_instance_id": "68",
						"name":                   "vm-ok",
					},
					{
						"id":                     502,
						"user_id":                89,
						"goods_type_id":          1,
						"automation_instance_id": "69",
						"name":                   "vm-broken",
					},
				},
				"total": 2,
			})
		case "/admin/api/v1/goods-types":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"ID":                   1,
						"Name":                 "NAT VPS",
						"AutomationCategory":   "automation",
						"AutomationPluginID":   "lightboat",
						"AutomationInstanceID": "default",
						"Active":               true,
					},
				},
			})
		case "/admin/api/v1/plugins/automation/lightboat/default/config":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"config_json": `{"base_url":"` + lightboatServer.URL + `","api_key":"lb-key","timeout_sec":15}`,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer xiaoheiServer.Close()

	deps := newTestDeps(t)
	if err := deps.ConfigManager.UpdateXiaoheiAdmin(xiaoheiServer.URL, "xh-key", 15); err != nil {
		t.Fatalf("UpdateXiaoheiAdmin() error = %v", err)
	}

	svc := NewXiaoheiIntegrationService(deps)
	preview, err := svc.Preview(context.Background(), XiaoheiSyncPreviewReq{
		Limit:        10,
		SyncServices: true,
	})
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	if preview.Checked != 2 || len(preview.Items) != 1 || len(preview.Failures) != 1 {
		t.Fatalf("unexpected preview result: %+v", preview)
	}
	if preview.Items[0].XiaoheiVPSID != 501 {
		t.Fatalf("expected good item to remain, got %+v", preview.Items[0])
	}
	if preview.Failures[0].XiaoheiVPSID != 502 || preview.Failures[0].Reason == "" {
		t.Fatalf("unexpected failure: %+v", preview.Failures[0])
	}
}
