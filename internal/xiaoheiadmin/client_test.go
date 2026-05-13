package xiaoheiadmin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientParsesVPSAndGoodsTypes(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/admin/api/v1/vps":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"id":                     11,
						"user_id":                22,
						"goods_type_id":          33,
						"automation_instance_id": "44",
						"name":                   "vm-a",
						"line_id":                55,
						"status":                 "running",
						"admin_status":           "normal",
						"access_info": map[string]any{
							"remote_ip": "example.com:10011",
						},
					},
				},
				"total": 1,
			})
		case "/admin/api/v1/goods-types":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"ID":                   33,
						"Name":                 "Lightboat",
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
				"config_json": `{"base_url":"https://idc.example.com/index.php/api/cloud","api_key":"abc","timeout_sec":18}`,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(Config{
		BaseURL: server.URL,
		APIKey:  "admin-key",
		Timeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	vpsItems, total, err := client.ListVPS(context.Background(), 20, 0)
	if err != nil {
		t.Fatalf("ListVPS() error = %v", err)
	}
	if total != 1 || len(vpsItems) != 1 {
		t.Fatalf("unexpected vps result total=%d items=%d", total, len(vpsItems))
	}
	if vpsItems[0].AutomationInstanceID != "44" || vpsItems[0].AccessInfo["remote_ip"] != "example.com:10011" {
		t.Fatalf("unexpected vps payload: %+v", vpsItems[0])
	}

	goodsTypes, err := client.ListGoodsTypes(context.Background())
	if err != nil {
		t.Fatalf("ListGoodsTypes() error = %v", err)
	}
	if len(goodsTypes) != 1 || goodsTypes[0].AutomationPluginID != "lightboat" {
		t.Fatalf("unexpected goods types: %+v", goodsTypes)
	}

	cfg, err := client.GetPluginInstanceConfig(context.Background(), "automation", "lightboat", "default")
	if err != nil {
		t.Fatalf("GetPluginInstanceConfig() error = %v", err)
	}
	if cfg.BaseURL != "https://idc.example.com/index.php/api/cloud" || cfg.APIKey != "abc" {
		t.Fatalf("unexpected plugin config: %+v", cfg)
	}
}
