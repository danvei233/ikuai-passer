package dto

type AuthLoginReq struct {
	Username string `json:"username" binding:"required,min=1,max=128"`
	Password string `json:"password" binding:"required,min=1,max=256"`
}

type UpdateAdminAccountReq struct {
	Username string `json:"username" binding:"required,min=1,max=128"`
	Password string `json:"password" binding:"required,min=1,max=256"`
}

type CreateIKuaiRouterReq struct {
	Name       string `json:"name" binding:"required,min=1,max=64"`
	RouterType string `json:"router_type" binding:"required,oneof=level1 level2"`
	BaseURL    string `json:"base_url" binding:"required,httpurl"`
	Username   string `json:"username" binding:"required,min=1,max=128"`
	Password   string `json:"password" binding:"required,min=1,max=256"`
	Enabled    *bool  `json:"enabled"`
	Remark     string `json:"remark" binding:"max=255"`
}

type CreateAccelerateIPReq struct {
	IKuaiRouterID  uint   `json:"ikuai_router_id" binding:"required"`
	Name           string `json:"name" binding:"required,min=1,max=64"`
	LineField      string `json:"line_field" binding:"required,min=1,max=64,linefield"`
	DisplayAddress string `json:"display_address" binding:"required,min=1,max=255,displayaddr"`
	PortRangeStart *int   `json:"port_range_start" binding:"omitempty,min=1,max=65535"`
	PortRangeEnd   *int   `json:"port_range_end" binding:"omitempty,min=1,max=65535"`
	Enabled        *bool  `json:"enabled"`
	DefaultVisible *bool  `json:"default_visible"`
	Remark         string `json:"remark" binding:"max=255"`
}

type CreateNodeReq struct {
	Name    string `json:"name" binding:"required,min=1,max=64"`
	HostIP  string `json:"host_ip" binding:"required,ip"`
	Enabled *bool  `json:"enabled"`
	Remark  string `json:"remark" binding:"max=255"`
}

type UpdateNodeReq struct {
	Name    string `json:"name" binding:"required,min=1,max=64"`
	HostIP  string `json:"host_ip" binding:"omitempty,ip"`
	Enabled *bool  `json:"enabled"`
	Remark  string `json:"remark" binding:"max=255"`
}

type CreateInstanceReq struct {
	NodeID  uint   `json:"node_id" binding:"required"`
	Name    string `json:"name" binding:"required,min=1,max=64"`
	NatIP   string `json:"natip" binding:"required,ip"`
	Enabled *bool  `json:"enabled"`
	Remark  string `json:"remark" binding:"max=255"`
}

type CreateServiceRecordReq struct {
	InstanceID     uint   `json:"instance_id" binding:"required"`
	Name           string `json:"name" binding:"required,min=1,max=64"`
	Protocol       string `json:"protocol" binding:"required,oneof=tcp udp tcp_udp"`
	InternalPort   int    `json:"internal_port" binding:"required,min=1,max=65535"`
	HostMappedPort *int   `json:"host_mapped_port" binding:"omitempty,min=1,max=65535"`
	Enabled        *bool  `json:"enabled"`
	Remark         string `json:"remark" binding:"max=255"`
}

type UpdateNodeAccelerateIPsReq struct {
	Items []NodeAccelerateIPItemReq `json:"items" binding:"required,dive"`
}

type NodeAccelerateIPItemReq struct {
	AccelerateIPID uint `json:"accelerate_ip_id" binding:"required"`
	Enabled        bool `json:"enabled"`
	Visible        bool `json:"visible"`
}

type CreatePortMappingReq struct {
	ServiceRecordID       uint   `json:"service_record_id" binding:"required"`
	AccelerateIPID        uint   `json:"accelerate_ip_id" binding:"required"`
	Protocol              string `json:"protocol" binding:"required,oneof=tcp udp tcp_udp"`
	PreferredExternalPort *int   `json:"preferred_external_port" binding:"omitempty,min=1,max=65535"`
}

type UpdatePortMappingReq struct {
	ServiceRecordID uint   `json:"service_record_id" binding:"required"`
	AccelerateIPID  uint   `json:"accelerate_ip_id" binding:"required"`
	Protocol        string `json:"protocol" binding:"required,oneof=tcp udp tcp_udp"`
	ExternalPort    int    `json:"external_port" binding:"required,min=1,max=65535"`
}

type RebuildPortMappingsReq struct {
	IKuaiRouterID   *uint `json:"ikuai_router_id"`
	NodeID          *uint `json:"node_id"`
	ServiceRecordID *uint `json:"service_record_id"`
}

type SyncPortMappingsReq struct {
	IKuaiRouterID *uint `json:"ikuai_router_id"`
}

type SuggestPortsQuery struct {
	AccelerateIPID        uint   `form:"accelerate_ip_id" binding:"required"`
	Protocol              string `form:"protocol" binding:"required,oneof=tcp udp tcp_udp"`
	PreferredExternalPort *int   `form:"preferred_external_port" binding:"omitempty,min=1,max=65535"`
	Count                 int    `form:"count" binding:"omitempty,min=1,max=20"`
}

type UpdateXiaoheiAdminConfigReq struct {
	BaseURL    string `json:"base_url" binding:"required,httpurl"`
	APIKey     string `json:"api_key" binding:"required,min=1,max=512"`
	TimeoutSec *int   `json:"timeout_sec" binding:"omitempty,min=1,max=120"`
}

type XiaoheiPreviewQuery struct {
	Limit        int  `form:"limit" binding:"omitempty,min=1,max=500"`
	SyncServices bool `form:"sync_services"`
}

type SyncXiaoheiReq struct {
	Limit        *int  `json:"limit" binding:"omitempty,min=0,max=500"`
	SyncServices *bool `json:"sync_services"`
}

type IDURI struct {
	ID uint `uri:"id" binding:"required"`
}

type NodeIDURI struct {
	NodeID uint `uri:"nodeId" binding:"required"`
}

type InstanceIDURI struct {
	InstanceID uint `uri:"instanceId" binding:"required"`
}

type ServiceRecordIDURI struct {
	ServiceRecordID uint `uri:"serviceRecordId" binding:"required"`
}
