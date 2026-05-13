package xiaoheiuser

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientLoginAndOverviewParsing(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/auth/login":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "token-a",
				"refresh_token": "token-r",
				"expires_in":    86400,
				"user": map[string]any{
					"id":       1,
					"username": "alice",
					"role":     "user",
				},
			})
		case "/api/v1/me":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":       1,
				"username": "alice",
				"role":     "user",
			})
		case "/api/v1/vps":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"id":                     8,
						"name":                   "vm-a",
						"status":                 "running",
						"admin_status":           "normal",
						"automation_instance_id": "68",
						"goods_type_id":          1,
						"line_id":                3,
						"access_info": map[string]any{
							"remote_ip": "c1.example.com:10011",
						},
					},
				},
			})
		case "/api/v1/vps/8/ports":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{
						"id":        30,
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
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(Config{
		BaseURL: server.URL,
		Timeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	login, err := client.Login(context.Background(), "alice", "secret")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if login.AccessToken != "token-a" || login.User.Username != "alice" {
		t.Fatalf("unexpected login result: %+v", login)
	}

	vpsItems, err := client.ListVPS(context.Background(), "token-a")
	if err != nil {
		t.Fatalf("ListVPS() error = %v", err)
	}
	if len(vpsItems) != 1 || vpsItems[0].AccessInfo["remote_ip"] != "c1.example.com:10011" {
		t.Fatalf("unexpected vps items: %+v", vpsItems)
	}

	mappings, err := client.ListPortMappings(context.Background(), "token-a", 8)
	if err != nil {
		t.Fatalf("ListPortMappings() error = %v", err)
	}
	if len(mappings) != 1 || mappings[0].Sport != "10010" {
		t.Fatalf("unexpected mappings: %+v", mappings)
	}
}
