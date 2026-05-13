package lightboat

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClientParsesHostInfoAndMappings(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.php/api/cloud/hostinfo":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 1,
				"msg":  "succ",
				"data": map[string]any{
					"id":             68,
					"user_id":        1,
					"area_id":        2,
					"area_name":      "A",
					"line_name":      "LineA",
					"line_id":        3,
					"node_name":      "NodeA",
					"node_id":        4,
					"host_name":      "vm-a",
					"cpu":            8,
					"memory":         16,
					"hard_disks":     128,
					"bandwidth":      100,
					"ip":             "10.77.9.7",
					"local_ip":       "192.168.10.6",
					"remote_ip":      "c1.example.com:10011",
					"os_name":        "Windows Server 2022",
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
						"id":        10,
						"host_id":   68,
						"host_name": "vm-a",
						"name":      "ssh",
						"port_type": "all",
						"sport":     "10010",
						"dport":     "22",
						"api_url":   "c1.example.com",
						"dip":       "10.77.9.7",
						"sys":       2,
					},
				},
			})
		case "/index.php/api/cloud/findport":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code":    0,
				"type":    "success",
				"content": []int64{30000, 30001},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(Config{
		BaseURL: server.URL,
		APIKey:  "abc",
		Timeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	hostInfo, err := client.GetHostInfo(context.Background(), 68)
	if err != nil {
		t.Fatalf("GetHostInfo() error = %v", err)
	}
	if hostInfo.IP != "10.77.9.7" || hostInfo.LocalIP != "192.168.10.6" || hostInfo.NodeID != 4 || !hostInfo.IsNAT {
		t.Fatalf("unexpected host info: %+v", hostInfo)
	}

	mappings, err := client.ListPortMappings(context.Background(), 68)
	if err != nil {
		t.Fatalf("ListPortMappings() error = %v", err)
	}
	if len(mappings) != 1 || mappings[0].Dport != "22" {
		t.Fatalf("unexpected mappings: %+v", mappings)
	}

	ports, err := client.FindPortCandidates(context.Background(), 68, "30000")
	if err != nil {
		t.Fatalf("FindPortCandidates() error = %v", err)
	}
	if len(ports) != 2 || ports[0] != 30000 {
		t.Fatalf("unexpected ports: %+v", ports)
	}
}

func TestClientStatusErrorIncludesResponseMessage(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":    8,
			"message": "Trying to get property 'ip' of non-object",
		})
	}))
	defer server.Close()

	client, err := NewClient(Config{
		BaseURL: server.URL,
		APIKey:  "abc",
		Timeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	_, err = client.GetHostInfo(context.Background(), 68)
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "Trying to get property") {
		t.Fatalf("expected upstream message in error, got %v", err)
	}
}
