package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"ikuaipasser/internal/httpapi/dto"
	"ikuaipasser/internal/service"
)

func TestBindJSONRejectsUnknownCreateFields(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{
			name: "declared create fields",
			body: `{"service_record_id":1,"accelerate_ip_id":2,"protocol":"tcp"}`,
		},
		{
			name:    "resource id is server generated",
			body:    `{"id":99,"service_record_id":1,"accelerate_ip_id":2,"protocol":"tcp"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest(http.MethodPost, "/api/admin/port-mappings", strings.NewReader(tt.body))
			ctx.Request.Header.Set("Content-Type", "application/json")

			_, err := bindJSON[dto.CreatePortMappingReq](ctx)
			if (err != nil) != tt.wantErr {
				t.Fatalf("bindJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBindJSONRejectsUserMappingIDOnCreate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(
		http.MethodPost,
		"/api/user/accelerate-mappings",
		strings.NewReader(`{"id":99,"vps_id":8,"accelerate_ip_id":2,"source_port_mapping_id":990}`),
	)
	ctx.Request.Header.Set("Content-Type", "application/json")

	if _, err := bindJSON[service.CreateUserAccelerateMappingReq](ctx); err == nil {
		t.Fatal("expected server-generated mapping id to be rejected in create body")
	}
}
