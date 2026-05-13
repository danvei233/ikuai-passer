package dto

import (
	"testing"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func validateStruct(t *testing.T, value interface{}) error {
	t.Helper()
	if err := RegisterValidations(); err != nil {
		t.Fatalf("RegisterValidations() error = %v", err)
	}
	engine := binding.Validator.Engine().(*validator.Validate)
	return engine.Struct(value)
}

func TestCreateRequestsValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		value   interface{}
		wantErr bool
	}{
		{
			name: "valid router",
			value: CreateIKuaiRouterReq{
				Name:       "r1",
				RouterType: "level1",
				BaseURL:    "http://192.168.1.1",
				Username:   "admin",
				Password:   "admin",
			},
		},
		{
			name: "invalid router type",
			value: CreateIKuaiRouterReq{
				Name:       "r1",
				RouterType: "level3",
				BaseURL:    "http://192.168.1.1",
				Username:   "admin",
				Password:   "admin",
			},
			wantErr: true,
		},
		{
			name: "invalid base url",
			value: CreateIKuaiRouterReq{
				Name:       "r1",
				RouterType: "level1",
				BaseURL:    "ftp://192.168.1.1",
				Username:   "admin",
				Password:   "admin",
			},
			wantErr: true,
		},
		{
			name: "invalid line field",
			value: CreateAccelerateIPReq{
				IKuaiRouterID:  1,
				Name:           "a1",
				LineField:      "wan 1",
				DisplayAddress: "speed.example.com",
			},
			wantErr: true,
		},
		{
			name: "invalid display address",
			value: CreateAccelerateIPReq{
				IKuaiRouterID:  1,
				Name:           "a1",
				LineField:      "wan1",
				DisplayAddress: "http://speed.example.com",
			},
			wantErr: true,
		},
		{
			name: "invalid node host ip",
			value: CreateNodeReq{
				Name:   "node1",
				HostIP: "not-ip",
			},
			wantErr: true,
		},
		{
			name: "update node allows empty host ip",
			value: UpdateNodeReq{
				Name:   "node1",
				HostIP: "",
			},
			wantErr: false,
		},
		{
			name: "update node rejects invalid host ip",
			value: UpdateNodeReq{
				Name:   "node1",
				HostIP: "not-ip",
			},
			wantErr: true,
		},
		{
			name: "invalid instance nat ip",
			value: CreateInstanceReq{
				NodeID: 1,
				Name:   "vps1",
				NatIP:  "bad-ip",
			},
			wantErr: true,
		},
		{
			name: "invalid service port",
			value: CreateServiceRecordReq{
				InstanceID:   1,
				Name:         "ssh",
				Protocol:     "tcp",
				InternalPort: 70000,
			},
			wantErr: true,
		},
		{
			name: "invalid mapping protocol",
			value: CreatePortMappingReq{
				ServiceRecordID: 1,
				AccelerateIPID:  1,
				Protocol:        "icmp",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateStruct(t, tt.value)
			if tt.wantErr && err == nil {
				t.Fatalf("expected validation error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
