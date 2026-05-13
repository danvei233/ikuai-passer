package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"ikuaipasser/internal/domain/entity"
	"ikuaipasser/internal/httpapi/dto"
	"ikuaipasser/internal/support"
)

type AuthService struct {
	deps *Dependencies
}

type AdminService struct {
	deps *Dependencies
}

type DashboardSummary struct {
	IKuaiRouters    int64 `json:"ikuai_routers"`
	AccelerateIPs   int64 `json:"accelerate_ips"`
	Nodes           int64 `json:"nodes"`
	Instances       int64 `json:"instances"`
	ServiceRecords  int64 `json:"service_records"`
	ActiveMappings  int64 `json:"active_mappings"`
	ProblemMappings int64 `json:"problem_mappings"`
	PortRangeStart  int   `json:"port_range_start"`
	PortRangeEnd    int   `json:"port_range_end"`
}

type NodeAccelerateIPView struct {
	ID             uint   `json:"id"`
	AccelerateIPID uint   `json:"accelerate_ip_id"`
	Name           string `json:"name"`
	LineField      string `json:"line_field"`
	DisplayAddress string `json:"display_address"`
	RouterID       uint   `json:"ikuai_router_id"`
	RouterName     string `json:"ikuai_router_name"`
	Enabled        bool   `json:"enabled"`
	Visible        bool   `json:"visible"`
	DefaultVisible bool   `json:"default_visible"`
}

func NewAuthService(deps *Dependencies) *AuthService {
	return &AuthService{deps: deps}
}

func NewAdminService(deps *Dependencies) *AdminService {
	return &AdminService{deps: deps}
}

func (s *AuthService) Login(_ context.Context, req dto.AuthLoginReq) (string, error) {
	cfg := s.deps.ConfigManager.Get()
	if req.Username != cfg.AdminUsername || support.ComparePassword(cfg.AdminPasswordHash, req.Password) != nil {
		return "", support.Unauthorized("用户名或密码错误")
	}

	return support.SignAdminToken(cfg.JWTSecret, cfg.AdminUsername, 24*time.Hour)
}

func (s *AuthService) ParseToken(token string) (*support.AdminClaims, error) {
	return support.ParseAdminToken(s.deps.ConfigManager.Get().JWTSecret, token)
}

func (s *AuthService) UpdateAdminAccount(_ context.Context, req dto.UpdateAdminAccountReq) error {
	hash, err := support.HashPassword(req.Password)
	if err != nil {
		return err
	}
	return s.deps.ConfigManager.UpdateAdmin(req.Username, hash)
}

func (s *AdminService) DashboardSummary(ctx context.Context) (*DashboardSummary, error) {
	db := s.deps.DB.WithContext(ctx)
	cfg := s.deps.ConfigManager.Get()
	result := &DashboardSummary{
		PortRangeStart: cfg.PortRangeStart,
		PortRangeEnd:   cfg.PortRangeEnd,
	}
	if err := db.Model(&entity.IKuaiRouter{}).Count(&result.IKuaiRouters).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&entity.AccelerateIP{}).Count(&result.AccelerateIPs).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&entity.Node{}).Count(&result.Nodes).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&entity.Instance{}).Count(&result.Instances).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&entity.ServiceRecord{}).Count(&result.ServiceRecords).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&entity.PortMapping{}).Where("status = ?", entity.PortMappingActive).Count(&result.ActiveMappings).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&entity.PortMapping{}).Where("status IN ?", []string{
		entity.PortMappingFailed,
		entity.PortMappingOutOfSync,
		entity.PortMappingRemoteMiss,
	}).Count(&result.ProblemMappings).Error; err != nil {
		return nil, err
	}
	return result, nil
}

func (s *AdminService) ListRouters(ctx context.Context) ([]entity.IKuaiRouter, error) {
	return listAll[entity.IKuaiRouter](s.deps.DB.WithContext(ctx))
}

func (s *AdminService) GetRouter(ctx context.Context, id uint) (*entity.IKuaiRouter, error) {
	return getByID[entity.IKuaiRouter](s.deps.DB.WithContext(ctx), id)
}

func (s *AdminService) CreateRouter(ctx context.Context, req dto.CreateIKuaiRouterReq) (*entity.IKuaiRouter, error) {
	item := entity.IKuaiRouter{
		Name:       req.Name,
		RouterType: req.RouterType,
		BaseURL:    strings.TrimRight(req.BaseURL, "/"),
		Username:   req.Username,
		Password:   req.Password,
		Enabled:    defaultBool(req.Enabled, true),
		Remark:     req.Remark,
	}
	if err := s.deps.DB.WithContext(ctx).Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *AdminService) UpdateRouter(ctx context.Context, id uint, req dto.CreateIKuaiRouterReq) (*entity.IKuaiRouter, error) {
	item, err := s.GetRouter(ctx, id)
	if err != nil {
		return nil, err
	}
	item.Name = req.Name
	item.RouterType = req.RouterType
	item.BaseURL = strings.TrimRight(req.BaseURL, "/")
	item.Username = req.Username
	item.Password = req.Password
	item.Enabled = defaultBool(req.Enabled, true)
	item.Remark = req.Remark
	if err := s.deps.DB.WithContext(ctx).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *AdminService) DeleteRouter(ctx context.Context, id uint) error {
	return deleteByID[entity.IKuaiRouter](s.deps.DB.WithContext(ctx), id)
}

func (s *AdminService) ListAccelerateIPs(ctx context.Context) ([]entity.AccelerateIP, error) {
	return listAll[entity.AccelerateIP](s.deps.DB.WithContext(ctx))
}

func (s *AdminService) GetAccelerateIP(ctx context.Context, id uint) (*entity.AccelerateIP, error) {
	return getByID[entity.AccelerateIP](s.deps.DB.WithContext(ctx), id)
}

func (s *AdminService) CreateAccelerateIP(ctx context.Context, req dto.CreateAccelerateIPReq) (*entity.AccelerateIP, error) {
	if _, err := s.GetRouter(ctx, req.IKuaiRouterID); err != nil {
		return nil, err
	}
	item := entity.AccelerateIP{
		IKuaiRouterID:  req.IKuaiRouterID,
		Name:           req.Name,
		LineField:      req.LineField,
		DisplayAddress: req.DisplayAddress,
		PortRangeStart: defaultInt(req.PortRangeStart, entity.DefaultAcceleratePortRangeStart),
		PortRangeEnd:   defaultInt(req.PortRangeEnd, entity.DefaultAcceleratePortRangeEnd),
		Enabled:        defaultBool(req.Enabled, true),
		DefaultVisible: defaultBool(req.DefaultVisible, true),
		Remark:         req.Remark,
	}
	if err := validateAcceleratePortRange(item.PortRangeStart, item.PortRangeEnd); err != nil {
		return nil, err
	}
	if err := s.deps.DB.WithContext(ctx).Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *AdminService) UpdateAccelerateIP(ctx context.Context, id uint, req dto.CreateAccelerateIPReq) (*entity.AccelerateIP, error) {
	item, err := s.GetAccelerateIP(ctx, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.GetRouter(ctx, req.IKuaiRouterID); err != nil {
		return nil, err
	}
	item.IKuaiRouterID = req.IKuaiRouterID
	item.Name = req.Name
	item.LineField = req.LineField
	item.DisplayAddress = req.DisplayAddress
	item.PortRangeStart = defaultInt(req.PortRangeStart, entity.DefaultAcceleratePortRangeStart)
	item.PortRangeEnd = defaultInt(req.PortRangeEnd, entity.DefaultAcceleratePortRangeEnd)
	item.Enabled = defaultBool(req.Enabled, true)
	item.DefaultVisible = defaultBool(req.DefaultVisible, true)
	item.Remark = req.Remark
	if err := validateAcceleratePortRange(item.PortRangeStart, item.PortRangeEnd); err != nil {
		return nil, err
	}
	if err := s.deps.DB.WithContext(ctx).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *AdminService) DeleteAccelerateIP(ctx context.Context, id uint) error {
	return deleteByID[entity.AccelerateIP](s.deps.DB.WithContext(ctx), id)
}

func (s *AdminService) ListNodes(ctx context.Context) ([]entity.Node, error) {
	return listAll[entity.Node](s.deps.DB.WithContext(ctx))
}

func (s *AdminService) GetNode(ctx context.Context, id uint) (*entity.Node, error) {
	return getByID[entity.Node](s.deps.DB.WithContext(ctx), id)
}

func (s *AdminService) CreateNode(ctx context.Context, req dto.CreateNodeReq) (*entity.Node, error) {
	item := entity.Node{
		Name:    req.Name,
		HostIP:  req.HostIP,
		Enabled: defaultBool(req.Enabled, true),
		Remark:  req.Remark,
	}
	if err := s.deps.DB.WithContext(ctx).Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *AdminService) UpdateNode(ctx context.Context, id uint, req dto.UpdateNodeReq) (*entity.Node, error) {
	item, err := s.GetNode(ctx, id)
	if err != nil {
		return nil, err
	}
	item.Name = req.Name
	item.HostIP = req.HostIP
	item.Enabled = defaultBool(req.Enabled, true)
	item.Remark = req.Remark
	if err := s.deps.DB.WithContext(ctx).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *AdminService) DeleteNode(ctx context.Context, id uint) error {
	return deleteByID[entity.Node](s.deps.DB.WithContext(ctx), id)
}

func (s *AdminService) ListInstances(ctx context.Context) ([]entity.Instance, error) {
	return listAll[entity.Instance](s.deps.DB.WithContext(ctx))
}

func (s *AdminService) GetInstance(ctx context.Context, id uint) (*entity.Instance, error) {
	return getByID[entity.Instance](s.deps.DB.WithContext(ctx), id)
}

func (s *AdminService) CreateInstance(ctx context.Context, req dto.CreateInstanceReq) (*entity.Instance, error) {
	if _, err := s.GetNode(ctx, req.NodeID); err != nil {
		return nil, err
	}
	item := entity.Instance{
		NodeID:  req.NodeID,
		Name:    req.Name,
		NatIP:   req.NatIP,
		Enabled: defaultBool(req.Enabled, true),
		Remark:  req.Remark,
	}
	if err := s.deps.DB.WithContext(ctx).Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *AdminService) UpdateInstance(ctx context.Context, id uint, req dto.CreateInstanceReq) (*entity.Instance, error) {
	item, err := s.GetInstance(ctx, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.GetNode(ctx, req.NodeID); err != nil {
		return nil, err
	}
	item.NodeID = req.NodeID
	item.Name = req.Name
	item.NatIP = req.NatIP
	item.Enabled = defaultBool(req.Enabled, true)
	item.Remark = req.Remark
	if err := s.deps.DB.WithContext(ctx).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *AdminService) DeleteInstance(ctx context.Context, id uint) error {
	return deleteByID[entity.Instance](s.deps.DB.WithContext(ctx), id)
}

func (s *AdminService) ListServiceRecords(ctx context.Context) ([]entity.ServiceRecord, error) {
	return listAll[entity.ServiceRecord](s.deps.DB.WithContext(ctx))
}

func (s *AdminService) GetServiceRecord(ctx context.Context, id uint) (*entity.ServiceRecord, error) {
	return getByID[entity.ServiceRecord](s.deps.DB.WithContext(ctx), id)
}

func (s *AdminService) CreateServiceRecord(ctx context.Context, req dto.CreateServiceRecordReq) (*entity.ServiceRecord, error) {
	if _, err := s.GetInstance(ctx, req.InstanceID); err != nil {
		return nil, err
	}
	item := entity.ServiceRecord{
		InstanceID:     req.InstanceID,
		Name:           req.Name,
		Protocol:       req.Protocol,
		InternalPort:   req.InternalPort,
		HostMappedPort: req.HostMappedPort,
		Enabled:        defaultBool(req.Enabled, true),
		Remark:         req.Remark,
	}
	if err := s.deps.DB.WithContext(ctx).Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *AdminService) UpdateServiceRecord(ctx context.Context, id uint, req dto.CreateServiceRecordReq) (*entity.ServiceRecord, error) {
	item, err := s.GetServiceRecord(ctx, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.GetInstance(ctx, req.InstanceID); err != nil {
		return nil, err
	}
	item.InstanceID = req.InstanceID
	item.Name = req.Name
	item.Protocol = req.Protocol
	item.InternalPort = req.InternalPort
	item.HostMappedPort = req.HostMappedPort
	item.Enabled = defaultBool(req.Enabled, true)
	item.Remark = req.Remark
	if err := s.deps.DB.WithContext(ctx).Save(item).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (s *AdminService) DeleteServiceRecord(ctx context.Context, id uint) error {
	return deleteByID[entity.ServiceRecord](s.deps.DB.WithContext(ctx), id)
}

func (s *AdminService) GetNodeAccelerateIPs(ctx context.Context, nodeID uint) ([]NodeAccelerateIPView, error) {
	if _, err := s.GetNode(ctx, nodeID); err != nil {
		return nil, err
	}

	var accelerateIPs []entity.AccelerateIP
	if err := s.deps.DB.WithContext(ctx).Find(&accelerateIPs).Error; err != nil {
		return nil, err
	}

	var relations []entity.NodeAccelerateIP
	if err := s.deps.DB.WithContext(ctx).Where("node_id = ?", nodeID).Find(&relations).Error; err != nil {
		return nil, err
	}

	var routers []entity.IKuaiRouter
	if err := s.deps.DB.WithContext(ctx).Find(&routers).Error; err != nil {
		return nil, err
	}
	routerNameMap := make(map[uint]string, len(routers))
	for _, router := range routers {
		routerNameMap[router.ID] = router.Name
	}

	relationMap := make(map[uint]entity.NodeAccelerateIP, len(relations))
	for _, relation := range relations {
		relationMap[relation.AccelerateIPID] = relation
	}

	views := make([]NodeAccelerateIPView, 0, len(accelerateIPs))
	for _, accelerateIP := range accelerateIPs {
		relation, ok := relationMap[accelerateIP.ID]
		view := NodeAccelerateIPView{
			AccelerateIPID: accelerateIP.ID,
			Name:           accelerateIP.Name,
			LineField:      accelerateIP.LineField,
			DisplayAddress: accelerateIP.DisplayAddress,
			RouterID:       accelerateIP.IKuaiRouterID,
			RouterName:     routerNameMap[accelerateIP.IKuaiRouterID],
			DefaultVisible: accelerateIP.DefaultVisible,
			Enabled:        false,
			Visible:        accelerateIP.DefaultVisible,
		}
		if ok {
			view.ID = relation.ID
			view.Enabled = relation.Enabled
			view.Visible = relation.Visible
		}
		views = append(views, view)
	}

	return views, nil
}

func (s *AdminService) UpdateNodeAccelerateIPs(ctx context.Context, nodeID uint, req dto.UpdateNodeAccelerateIPsReq) error {
	if _, err := s.GetNode(ctx, nodeID); err != nil {
		return err
	}

	return s.deps.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("node_id = ?", nodeID).Delete(&entity.NodeAccelerateIP{}).Error; err != nil {
			return err
		}

		for _, item := range req.Items {
			if _, err := getByIDWithDB[entity.AccelerateIP](tx, item.AccelerateIPID); err != nil {
				return err
			}
			relation := entity.NodeAccelerateIP{
				NodeID:         nodeID,
				AccelerateIPID: item.AccelerateIPID,
				Enabled:        item.Enabled,
				Visible:        item.Visible,
			}
			if err := tx.Create(&relation).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *AdminService) TestRouterLogin(ctx context.Context, id uint) error {
	router, err := s.GetRouter(ctx, id)
	if err != nil {
		return err
	}
	client, err := s.deps.IKuaiFactory.ClientFor(*router)
	if err != nil {
		return err
	}
	return client.Login(ctx)
}

func (s *AdminService) RouterStatus(ctx context.Context, id uint) (*entity.IKuaiRouter, error) {
	router, err := s.GetRouter(ctx, id)
	if err != nil {
		return nil, err
	}
	client, err := s.deps.IKuaiFactory.ClientFor(*router)
	if err != nil {
		return nil, err
	}
	if err := client.CheckLogin(ctx); err != nil {
		_ = err
	}
	return s.GetRouter(ctx, id)
}

func listAll[T any](db *gorm.DB) ([]T, error) {
	var items []T
	if err := db.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func getByID[T any](db *gorm.DB, id uint) (*T, error) {
	return getByIDWithDB[T](db, id)
}

func getByIDWithDB[T any](db *gorm.DB, id uint) (*T, error) {
	var item T
	if err := db.First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, support.NotFound("记录不存在")
		}
		return nil, err
	}
	return &item, nil
}

func deleteByID[T any](db *gorm.DB, id uint) error {
	var item T
	if err := db.First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return support.NotFound("记录不存在")
		}
		return err
	}
	return db.Delete(&item).Error
}

func defaultBool(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}

func defaultInt(value *int, fallback int) int {
	if value == nil || *value == 0 {
		return fallback
	}
	return *value
}

func validateAcceleratePortRange(start, end int) error {
	if start < 1 || start > 65535 || end < 1 || end > 65535 {
		return support.BadRequest("加速 IP 端口范围必须在 1-65535 之间", "")
	}
	if start > end {
		return support.BadRequest("加速 IP 端口范围起始值不能大于结束值", "")
	}
	return nil
}
