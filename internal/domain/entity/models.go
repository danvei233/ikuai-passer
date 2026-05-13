package entity

import (
	"time"

	"gorm.io/gorm"
)

const (
	RouterTypeLevel1 = "level1"
	RouterTypeLevel2 = "level2"

	ProtocolTCP    = "tcp"
	ProtocolUDP    = "udp"
	ProtocolTCPUDP = "tcp_udp"

	PortMappingPending    = "pending"
	PortMappingActive     = "active"
	PortMappingFailed     = "failed"
	PortMappingDeleted    = "deleted"
	PortMappingOutOfSync  = "out_of_sync"
	PortMappingRemoteMiss = "remote_missing"
	PortMappingLocalMiss  = "local_missing"

	DefaultAcceleratePortRangeStart = 20000
	DefaultAcceleratePortRangeEnd   = 60000
)

type IKuaiRouter struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	Name           string     `json:"name"`
	RouterType     string     `json:"router_type"`
	BaseURL        string     `json:"base_url"`
	Username       string     `json:"username"`
	Password       string     `json:"password"`
	Enabled        bool       `gorm:"default:true" json:"enabled"`
	LastLoginAt    *time.Time `json:"last_login_at"`
	LastLoginError string     `json:"last_login_error"`
	Remark         string     `json:"remark"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type AccelerateIP struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	IKuaiRouterID  uint      `gorm:"column:ikuai_router_id;index;not null" json:"ikuai_router_id"`
	Name           string    `json:"name"`
	LineField      string    `json:"line_field"`
	DisplayAddress string    `json:"display_address"`
	PortRangeStart int       `gorm:"default:20000" json:"port_range_start"`
	PortRangeEnd   int       `gorm:"default:60000" json:"port_range_end"`
	Enabled        bool      `gorm:"default:true" json:"enabled"`
	DefaultVisible bool      `gorm:"default:true" json:"default_visible"`
	Remark         string    `json:"remark"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Node struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Name           string    `json:"name"`
	HostIP         string    `json:"host_ip"`
	Enabled        bool      `gorm:"default:true" json:"enabled"`
	Remark         string    `json:"remark"`
	ExternalSource string    `gorm:"column:external_source;index" json:"-"`
	ExternalID     string    `gorm:"column:external_id;index" json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Instance struct {
	ID                  uint      `gorm:"primaryKey" json:"id"`
	NodeID              uint      `gorm:"index;not null" json:"node_id"`
	Name                string    `json:"name"`
	NatIP               string    `gorm:"column:natip" json:"natip"`
	Enabled             bool      `gorm:"default:true" json:"enabled"`
	Remark              string    `json:"remark"`
	ExternalSource      string    `gorm:"column:external_source;index" json:"-"`
	ExternalID          string    `gorm:"column:external_id;index" json:"-"`
	ExternalUserID      int64     `gorm:"column:external_user_id;index" json:"-"`
	ExternalGoodsTypeID int64     `gorm:"column:external_goods_type_id;index" json:"-"`
	ExternalHostID      string    `gorm:"column:external_host_id" json:"-"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type ServiceRecord struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	InstanceID     uint      `gorm:"index;not null" json:"instance_id"`
	Name           string    `json:"name"`
	Protocol       string    `json:"protocol"`
	InternalPort   int       `json:"internal_port"`
	HostMappedPort *int      `json:"host_mapped_port"`
	Enabled        bool      `gorm:"default:true" json:"enabled"`
	Remark         string    `json:"remark"`
	ExternalSource string    `gorm:"column:external_source;index" json:"-"`
	ExternalID     string    `gorm:"column:external_id;index" json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type NodeAccelerateIP struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	NodeID         uint      `gorm:"not null;uniqueIndex:uk_node_accelerate" json:"node_id"`
	AccelerateIPID uint      `gorm:"not null;uniqueIndex:uk_node_accelerate" json:"accelerate_ip_id"`
	Enabled        bool      `gorm:"default:false" json:"enabled"`
	Visible        bool      `gorm:"default:true" json:"visible"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type PortMapping struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`
	ServiceRecordID    uint           `gorm:"not null;index" json:"service_record_id"`
	InstanceID         uint           `gorm:"not null;index" json:"instance_id"`
	NodeID             uint           `gorm:"not null;index" json:"node_id"`
	IKuaiRouterID      uint           `gorm:"column:ikuai_router_id;not null;index" json:"ikuai_router_id"`
	AccelerateIPID     uint           `gorm:"not null;index" json:"accelerate_ip_id"`
	RouterTypeSnapshot string         `json:"router_type_snapshot"`
	Protocol           string         `gorm:"not null;index" json:"protocol"`
	ExternalPort       int            `gorm:"not null;index" json:"external_port"`
	TargetIP           string         `json:"target_ip"`
	TargetPort         int            `json:"target_port"`
	DisplayAddress     string         `json:"display_address"`
	IKuaiRuleID        *string        `gorm:"column:ikuai_rule_id;index" json:"ikuai_rule_id"`
	Status             string         `gorm:"index;default:'pending'" json:"status"`
	LastSyncAt         *time.Time     `json:"last_sync_at"`
	LastError          string         `json:"last_error"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (IKuaiRouter) TableName() string {
	return "ikuai_routers"
}

func (AccelerateIP) TableName() string {
	return "accelerate_ips"
}

func (Node) TableName() string {
	return "nodes"
}

func (Instance) TableName() string {
	return "instances"
}

func (ServiceRecord) TableName() string {
	return "service_records"
}

func (NodeAccelerateIP) TableName() string {
	return "node_accelerate_ips"
}

func (PortMapping) TableName() string {
	return "port_mappings"
}
