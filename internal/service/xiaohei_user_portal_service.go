package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"ikuaipasser/internal/domain/entity"
	"ikuaipasser/internal/httpapi/dto"
	"ikuaipasser/internal/support"
	"ikuaipasser/internal/xiaoheiuser"
)

type XiaoheiUserPortalService struct {
	deps *Dependencies
}

type XiaoheiUserLoginReq struct {
	Username string `json:"username" binding:"required,min=1,max=128"`
	Password string `json:"password" binding:"required,min=1,max=256"`
}

type XiaoheiUserLoginResult struct {
	AccessToken  string           `json:"access_token"`
	RefreshToken string           `json:"refresh_token"`
	ExpiresIn    int              `json:"expires_in"`
	User         xiaoheiuser.User `json:"user"`
}

type UserAddressItem struct {
	MappingID           uint   `json:"mapping_id"`
	AccelerateIPID      uint   `json:"accelerate_ip_id"`
	ServiceRecordID     uint   `json:"service_record_id"`
	SourcePortMappingID int64  `json:"source_port_mapping_id"`
	Name                string `json:"name"`
	Address             string `json:"address"`
	DisplayAddress      string `json:"display_address"`
	ExternalPort        int    `json:"external_port"`
	Protocol            string `json:"protocol"`
}

type UserAccelerateOption struct {
	AccelerateIPID uint   `json:"accelerate_ip_id"`
	Name           string `json:"name"`
	DisplayAddress string `json:"display_address"`
	LineField      string `json:"line_field"`
}

type UserServiceOption struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
	Port     string `json:"port"`
}

type UserVPSAccessView struct {
	VPSID             int64                  `json:"vps_id"`
	Name              string                 `json:"name"`
	Status            string                 `json:"status"`
	AdminStatus       string                 `json:"admin_status"`
	RemoteIP          string                 `json:"remote_ip"`
	Addresses         []UserAddressItem      `json:"addresses"`
	AccelerateOptions []UserAccelerateOption `json:"accelerate_options"`
	ServiceOptions    []UserServiceOption    `json:"service_options"`
	CanCreateAddress  bool                   `json:"can_create_address"`
	UnavailableReason string                 `json:"unavailable_reason,omitempty"`
}

type UserPortalOverview struct {
	User  xiaoheiuser.User    `json:"user"`
	Items []UserVPSAccessView `json:"items"`
}

type CreateUserAccelerateMappingReq struct {
	VPSID                 int64  `json:"vps_id" binding:"required"`
	AccelerateIPID        uint   `json:"accelerate_ip_id" binding:"required"`
	SourcePortMappingID   int64  `json:"source_port_mapping_id" binding:"required"`
	Name                  string `json:"name" binding:"omitempty,max=64"`
	PreferredExternalPort *int   `json:"preferred_external_port" binding:"omitempty,min=1,max=65535"`
}

type CreateUserAccelerateMappingResult struct {
	MappingID uint            `json:"mapping_id"`
	Address   UserAddressItem `json:"address"`
}

type UpdateUserAccelerateMappingReq struct {
	VPSID               int64  `json:"vps_id" binding:"required"`
	AccelerateIPID      uint   `json:"accelerate_ip_id" binding:"required"`
	SourcePortMappingID int64  `json:"source_port_mapping_id" binding:"required"`
	Name                string `json:"name" binding:"omitempty,max=64"`
	ExternalPort        int    `json:"external_port" binding:"required,min=1,max=65535"`
}

type UpdateUserAccelerateMappingResult struct {
	MappingID uint            `json:"mapping_id"`
	Address   UserAddressItem `json:"address"`
}

type SuggestUserPortsReq struct {
	VPSID                 int64 `form:"vps_id" binding:"required"`
	AccelerateIPID        uint  `form:"accelerate_ip_id" binding:"required"`
	SourcePortMappingID   int64 `form:"source_port_mapping_id" binding:"required"`
	PreferredExternalPort *int  `form:"preferred_external_port" binding:"omitempty,min=1,max=65535"`
	Count                 int   `form:"count" binding:"omitempty,min=1,max=20"`
}

func NewXiaoheiUserPortalService(deps *Dependencies) *XiaoheiUserPortalService {
	return &XiaoheiUserPortalService{deps: deps}
}

func (s *XiaoheiUserPortalService) Login(ctx context.Context, req XiaoheiUserLoginReq) (*XiaoheiUserLoginResult, error) {
	client, err := s.newClient()
	if err != nil {
		return nil, err
	}
	result, err := client.Login(ctx, req.Username, req.Password)
	if err != nil {
		return nil, support.Unauthorized("用户登录失败：" + sanitizeUpstreamError(err))
	}
	return &XiaoheiUserLoginResult{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
		User:         result.User,
	}, nil
}

func sanitizeUpstreamError(err error) string {
	msg := strings.TrimSpace(err.Error())
	msg = strings.TrimPrefix(msg, "xiaohei user api error: ")
	if msg == "" {
		return "请检查账号密码或小黑FS连接配置"
	}
	return msg
}

func (s *XiaoheiUserPortalService) Me(ctx context.Context, accessToken string) (xiaoheiuser.User, error) {
	client, err := s.newClient()
	if err != nil {
		return xiaoheiuser.User{}, err
	}
	return client.Me(ctx, accessToken)
}

func (s *XiaoheiUserPortalService) Overview(ctx context.Context, accessToken string) (*UserPortalOverview, error) {
	client, err := s.newClient()
	if err != nil {
		return nil, err
	}

	user, err := client.Me(ctx, accessToken)
	if err != nil {
		return nil, support.Unauthorized("登录状态已失效，请重新登录")
	}
	vpsItems, err := client.ListVPS(ctx, accessToken)
	if err != nil {
		return nil, err
	}

	items := make([]UserVPSAccessView, 0, len(vpsItems))
	for _, vpsItem := range vpsItems {
		mappings, err := client.ListPortMappings(ctx, accessToken, vpsItem.ID)
		if err != nil {
			return nil, err
		}

		addresses := make([]UserAddressItem, 0)
		serviceOptions := userServiceOptions(mappings)
		accelerateOptions := []UserAccelerateOption{}
		unavailableReason := ""
		instance, _, err := s.localInstanceForVPS(ctx, vpsItem.ID)
		if err != nil {
			return nil, err
		}
		if instance == nil {
			instance, err = s.ensureLocalInstanceForVPS(ctx, vpsItem.ID)
			if err != nil {
				unavailableReason = "这台机器还没完成线路同步：" + err.Error()
			}
		}
		if instance != nil {
			localAddresses, err := s.localAddresses(ctx, instance.ID)
			if err != nil {
				return nil, err
			}
			addresses = append(addresses, localAddresses...)
			accelerateOptions, err = s.visibleAccelerateOptions(ctx, instance.NodeID)
			if err != nil {
				return nil, err
			}
			if len(serviceOptions) == 0 {
				unavailableReason = "这台机器没有可选择的原服务记录"
			} else if len(accelerateOptions) == 0 {
				unavailableReason = "管理员尚未给这台机器所在节点启用可见加速线路"
			}
		}

		items = append(items, UserVPSAccessView{
			VPSID:             vpsItem.ID,
			Name:              vpsItem.Name,
			Status:            vpsItem.Status,
			AdminStatus:       vpsItem.AdminStatus,
			RemoteIP:          stringValue(vpsItem.AccessInfo["remote_ip"]),
			Addresses:         addresses,
			AccelerateOptions: accelerateOptions,
			ServiceOptions:    serviceOptions,
			CanCreateAddress:  len(accelerateOptions) > 0 && len(serviceOptions) > 0,
			UnavailableReason: unavailableReason,
		})
	}

	return &UserPortalOverview{
		User:  user,
		Items: items,
	}, nil
}

func (s *XiaoheiUserPortalService) CreateAccelerateMapping(ctx context.Context, accessToken string, req CreateUserAccelerateMappingReq) (*CreateUserAccelerateMappingResult, error) {
	client, err := s.newClient()
	if err != nil {
		return nil, err
	}
	vpsItems, err := client.ListVPS(ctx, accessToken)
	if err != nil {
		return nil, support.Unauthorized("登录状态已失效，请重新登录")
	}
	vpsItem, ok := findUserVPS(vpsItems, req.VPSID)
	if !ok {
		return nil, support.NotFound("未找到这台机器")
	}

	instance, _, err := s.localInstanceForVPS(ctx, vpsItem.ID)
	if err != nil {
		return nil, err
	}
	if instance == nil {
		instance, err = s.ensureLocalInstanceForVPS(ctx, vpsItem.ID)
		if err != nil {
			return nil, support.BadRequest("这台机器暂时不能创建访问地址："+err.Error(), "")
		}
	}

	if ok, err := s.nodeCanUseAccelerateIP(ctx, instance.NodeID, req.AccelerateIPID); err != nil {
		return nil, err
	} else if !ok {
		return nil, support.BadRequest("这台机器未启用所选加速 IP", "")
	}

	router, err := s.routerForAccelerateIP(ctx, req.AccelerateIPID)
	if err != nil {
		return nil, err
	}
	remoteMappings, err := client.ListPortMappings(ctx, accessToken, vpsItem.ID)
	if err != nil {
		return nil, err
	}
	sourceMapping, ok := findUserPortMapping(remoteMappings, req.SourcePortMappingID)
	if !ok {
		return nil, support.BadRequest("未找到所选原服务记录，请刷新后重试", "")
	}

	serviceRecord, err := s.findOrCreateUserServiceRecord(ctx, instance.ID, router.RouterType, req, sourceMapping)
	if err != nil {
		return nil, err
	}

	protocol := mapPortType(sourceMapping.PortType)
	mapping, address, err := NewPortMappingService(s.deps).Create(ctx, dto.CreatePortMappingReq{
		ServiceRecordID:       serviceRecord.ID,
		AccelerateIPID:        req.AccelerateIPID,
		Protocol:              protocol,
		PreferredExternalPort: req.PreferredExternalPort,
	})
	if err != nil {
		return nil, err
	}
	return &CreateUserAccelerateMappingResult{
		MappingID: mapping.ID,
		Address: UserAddressItem{
			MappingID:           mapping.ID,
			AccelerateIPID:      mapping.AccelerateIPID,
			ServiceRecordID:     mapping.ServiceRecordID,
			SourcePortMappingID: req.SourcePortMappingID,
			Name:                serviceRecord.Name,
			Address:             address,
			DisplayAddress:      mapping.DisplayAddress,
			ExternalPort:        mapping.ExternalPort,
			Protocol:            mapUserProtocol(protocol),
		},
	}, nil
}

func (s *XiaoheiUserPortalService) UpdateAccelerateMapping(ctx context.Context, accessToken string, mappingID uint, req UpdateUserAccelerateMappingReq) (*UpdateUserAccelerateMappingResult, error) {
	client, err := s.newClient()
	if err != nil {
		return nil, err
	}
	vpsItem, instance, err := s.ensureUserOwnsMapping(ctx, client, accessToken, mappingID, req.VPSID)
	if err != nil {
		return nil, err
	}
	if ok, err := s.nodeCanUseAccelerateIP(ctx, instance.NodeID, req.AccelerateIPID); err != nil {
		return nil, err
	} else if !ok {
		return nil, support.BadRequest("这台机器未启用所选加速 IP", "")
	}

	router, err := s.routerForAccelerateIP(ctx, req.AccelerateIPID)
	if err != nil {
		return nil, err
	}
	remoteMappings, err := client.ListPortMappings(ctx, accessToken, vpsItem.ID)
	if err != nil {
		return nil, err
	}
	sourceMapping, ok := findUserPortMapping(remoteMappings, req.SourcePortMappingID)
	if !ok {
		return nil, support.BadRequest("未找到所选原服务记录，请刷新后重试", "")
	}

	serviceRecord, err := s.findOrCreateUserServiceRecord(ctx, instance.ID, router.RouterType, CreateUserAccelerateMappingReq{
		VPSID:               req.VPSID,
		AccelerateIPID:      req.AccelerateIPID,
		SourcePortMappingID: req.SourcePortMappingID,
		Name:                req.Name,
	}, sourceMapping)
	if err != nil {
		return nil, err
	}

	protocol := mapPortType(sourceMapping.PortType)
	mapping, address, err := NewPortMappingService(s.deps).Update(ctx, mappingID, dto.UpdatePortMappingReq{
		ServiceRecordID: serviceRecord.ID,
		AccelerateIPID:  req.AccelerateIPID,
		Protocol:        protocol,
		ExternalPort:    req.ExternalPort,
	})
	if err != nil {
		return nil, err
	}
	return &UpdateUserAccelerateMappingResult{
		MappingID: mapping.ID,
		Address: UserAddressItem{
			MappingID:           mapping.ID,
			AccelerateIPID:      mapping.AccelerateIPID,
			ServiceRecordID:     mapping.ServiceRecordID,
			SourcePortMappingID: req.SourcePortMappingID,
			Name:                serviceRecord.Name,
			Address:             address,
			DisplayAddress:      mapping.DisplayAddress,
			ExternalPort:        mapping.ExternalPort,
			Protocol:            mapUserProtocol(protocol),
		},
	}, nil
}

func (s *XiaoheiUserPortalService) DeleteAccelerateMapping(ctx context.Context, accessToken string, mappingID uint) error {
	client, err := s.newClient()
	if err != nil {
		return err
	}
	if _, _, err := s.ensureUserOwnsMapping(ctx, client, accessToken, mappingID, 0); err != nil {
		return err
	}
	return NewPortMappingService(s.deps).Delete(ctx, mappingID)
}

func (s *XiaoheiUserPortalService) SuggestPorts(ctx context.Context, accessToken string, req SuggestUserPortsReq) ([]int, error) {
	client, err := s.newClient()
	if err != nil {
		return nil, err
	}
	vpsItems, err := client.ListVPS(ctx, accessToken)
	if err != nil {
		return nil, support.Unauthorized("登录状态已失效，请重新登录")
	}
	vpsItem, ok := findUserVPS(vpsItems, req.VPSID)
	if !ok {
		return nil, support.NotFound("未找到这台机器")
	}

	instance, _, err := s.localInstanceForVPS(ctx, vpsItem.ID)
	if err != nil {
		return nil, err
	}
	if instance == nil {
		instance, err = s.ensureLocalInstanceForVPS(ctx, vpsItem.ID)
		if err != nil {
			return nil, support.BadRequest("这台机器暂时不能推荐访问端口："+err.Error(), "")
		}
	}
	if ok, err := s.nodeCanUseAccelerateIP(ctx, instance.NodeID, req.AccelerateIPID); err != nil {
		return nil, err
	} else if !ok {
		return nil, support.BadRequest("这台机器未启用所选加速 IP", "")
	}

	remoteMappings, err := client.ListPortMappings(ctx, accessToken, vpsItem.ID)
	if err != nil {
		return nil, err
	}
	sourceMapping, ok := findUserPortMapping(remoteMappings, req.SourcePortMappingID)
	if !ok {
		return nil, support.BadRequest("未找到所选原服务记录，请刷新后重试", "")
	}

	count := req.Count
	if count == 0 {
		count = 6
	}
	return NewPortAllocator(s.deps).SuggestAvailablePorts(ctx, req.AccelerateIPID, mapPortType(sourceMapping.PortType), req.PreferredExternalPort, count)
}

func (s *XiaoheiUserPortalService) newClient() (*xiaoheiuser.Client, error) {
	cfg := s.deps.ConfigManager.Get()
	if strings.TrimSpace(cfg.XiaoheiAdminBaseURL) == "" {
		return nil, support.BadRequest("管理员尚未配置小黑FS地址", "")
	}
	return xiaoheiuser.NewClient(xiaoheiuser.Config{
		BaseURL: cfg.XiaoheiAdminBaseURL,
		Timeout: timeSeconds(cfg.XiaoheiAdminTimeoutSec),
	})
}

func (s *XiaoheiUserPortalService) localInstanceForVPS(ctx context.Context, vpsID int64) (*entity.Instance, *entity.Node, error) {
	var instance entity.Instance
	err := s.deps.DB.WithContext(ctx).
		Where("external_source = ? AND external_id = ?", xiaoheiExternalSource, fmt.Sprintf("%d", vpsID)).
		First(&instance).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var node entity.Node
	if err := s.deps.DB.WithContext(ctx).First(&node, instance.NodeID).Error; err != nil {
		return nil, nil, err
	}
	return &instance, &node, nil
}

func (s *XiaoheiUserPortalService) ensureLocalInstanceForVPS(ctx context.Context, vpsID int64) (*entity.Instance, error) {
	result, err := NewXiaoheiIntegrationService(s.deps).SyncOneVPS(ctx, vpsID, false)
	if err != nil {
		return nil, err
	}
	if len(result.Failures) > 0 {
		return nil, errors.New(result.Failures[0].Reason)
	}

	instance, _, err := s.localInstanceForVPS(ctx, vpsID)
	if err != nil {
		return nil, err
	}
	if instance == nil {
		return nil, errors.New("本地尚未同步到这台机器")
	}
	return instance, nil
}

func (s *XiaoheiUserPortalService) localAddresses(ctx context.Context, instanceID uint) ([]UserAddressItem, error) {
	var rows []struct {
		MappingID         uint
		AccelerateIPID    uint
		ServiceRecordID   uint
		ServiceExternalID string
		Name              string
		Protocol          string
		DisplayAddress    string
		ExternalPort      int
	}
	if err := s.deps.DB.WithContext(ctx).
		Table("port_mappings").
		Select("port_mappings.id AS mapping_id, port_mappings.accelerate_ip_id, port_mappings.service_record_id, service_records.external_id AS service_external_id, service_records.name, port_mappings.protocol, port_mappings.display_address, port_mappings.external_port").
		Joins("JOIN service_records ON service_records.id = port_mappings.service_record_id").
		Where("port_mappings.instance_id = ? AND port_mappings.status = ? AND port_mappings.deleted_at IS NULL", instanceID, entity.PortMappingActive).
		Order("port_mappings.created_at DESC").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]UserAddressItem, 0, len(rows))
	for _, row := range rows {
		sourcePortMappingID, _ := strconv.ParseInt(strings.TrimSpace(row.ServiceExternalID), 10, 64)
		items = append(items, UserAddressItem{
			MappingID:           row.MappingID,
			AccelerateIPID:      row.AccelerateIPID,
			ServiceRecordID:     row.ServiceRecordID,
			SourcePortMappingID: sourcePortMappingID,
			Name:                firstNonEmpty(row.Name, "加速访问"),
			Address:             fmt.Sprintf("%s:%d", row.DisplayAddress, row.ExternalPort),
			DisplayAddress:      row.DisplayAddress,
			ExternalPort:        row.ExternalPort,
			Protocol:            mapUserProtocol(row.Protocol),
		})
	}
	return items, nil
}

func (s *XiaoheiUserPortalService) ensureUserOwnsMapping(ctx context.Context, client *xiaoheiuser.Client, accessToken string, mappingID uint, vpsID int64) (xiaoheiuser.VPS, *entity.Instance, error) {
	mapping, err := NewPortMappingService(s.deps).Get(ctx, mappingID)
	if err != nil {
		return xiaoheiuser.VPS{}, nil, err
	}
	if mapping.Status == entity.PortMappingDeleted {
		return xiaoheiuser.VPS{}, nil, support.NotFound("访问地址不存在")
	}

	var instance entity.Instance
	if err := s.deps.DB.WithContext(ctx).First(&instance, mapping.InstanceID).Error; err != nil {
		return xiaoheiuser.VPS{}, nil, err
	}
	if instance.ExternalSource != xiaoheiExternalSource || strings.TrimSpace(instance.ExternalID) == "" {
		return xiaoheiuser.VPS{}, nil, support.NotFound("访问地址不存在")
	}
	mappingVPSID, err := strconv.ParseInt(strings.TrimSpace(instance.ExternalID), 10, 64)
	if err != nil {
		return xiaoheiuser.VPS{}, nil, support.NotFound("访问地址不存在")
	}
	if vpsID > 0 && mappingVPSID != vpsID {
		return xiaoheiuser.VPS{}, nil, support.NotFound("访问地址不存在")
	}

	vpsItems, err := client.ListVPS(ctx, accessToken)
	if err != nil {
		return xiaoheiuser.VPS{}, nil, support.Unauthorized("登录状态已失效，请重新登录")
	}
	vpsItem, ok := findUserVPS(vpsItems, mappingVPSID)
	if !ok {
		return xiaoheiuser.VPS{}, nil, support.NotFound("访问地址不存在")
	}
	return vpsItem, &instance, nil
}

func (s *XiaoheiUserPortalService) visibleAccelerateOptions(ctx context.Context, nodeID uint) ([]UserAccelerateOption, error) {
	var rows []UserAccelerateOption
	if err := s.deps.DB.WithContext(ctx).
		Table("node_accelerate_ips").
		Select("accelerate_ips.id AS accelerate_ip_id, accelerate_ips.name, accelerate_ips.display_address, accelerate_ips.line_field").
		Joins("JOIN accelerate_ips ON accelerate_ips.id = node_accelerate_ips.accelerate_ip_id").
		Joins("JOIN ikuai_routers ON ikuai_routers.id = accelerate_ips.ikuai_router_id").
		Where("node_accelerate_ips.node_id = ? AND node_accelerate_ips.enabled = ? AND node_accelerate_ips.visible = ? AND accelerate_ips.enabled = ? AND ikuai_routers.enabled = ?", nodeID, true, true, true, true).
		Order("accelerate_ips.id ASC").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (s *XiaoheiUserPortalService) nodeCanUseAccelerateIP(ctx context.Context, nodeID uint, accelerateIPID uint) (bool, error) {
	var count int64
	err := s.deps.DB.WithContext(ctx).
		Table("node_accelerate_ips").
		Joins("JOIN accelerate_ips ON accelerate_ips.id = node_accelerate_ips.accelerate_ip_id").
		Joins("JOIN ikuai_routers ON ikuai_routers.id = accelerate_ips.ikuai_router_id").
		Where("node_accelerate_ips.node_id = ? AND node_accelerate_ips.accelerate_ip_id = ? AND node_accelerate_ips.enabled = ? AND node_accelerate_ips.visible = ? AND accelerate_ips.enabled = ? AND ikuai_routers.enabled = ?", nodeID, accelerateIPID, true, true, true, true).
		Count(&count).Error
	return count > 0, err
}

func (s *XiaoheiUserPortalService) routerForAccelerateIP(ctx context.Context, accelerateIPID uint) (*entity.IKuaiRouter, error) {
	accelerateIP, err := getByID[entity.AccelerateIP](s.deps.DB.WithContext(ctx), accelerateIPID)
	if err != nil {
		return nil, err
	}
	return getByID[entity.IKuaiRouter](s.deps.DB.WithContext(ctx), accelerateIP.IKuaiRouterID)
}

func (s *XiaoheiUserPortalService) findOrCreateUserServiceRecord(ctx context.Context, instanceID uint, routerType string, req CreateUserAccelerateMappingReq, source xiaoheiuser.PortMapping) (*entity.ServiceRecord, error) {
	protocol := mapPortType(source.PortType)
	internalPort, internalOK := parseMappingPort(source.Dport)
	hostMappedPort, hostOK := parseMappingPort(source.Sport)
	if routerType == entity.RouterTypeLevel2 && !internalOK {
		return nil, support.BadRequest("所选原服务记录缺少有效 dport，二级路由无法创建访问地址", "")
	}
	if routerType == entity.RouterTypeLevel1 && !hostOK {
		return nil, support.BadRequest("所选原服务记录缺少有效 sport，一级路由无法创建访问地址", "")
	}
	if !internalOK {
		internalPort = 0
	}

	name := firstNonEmpty(strings.TrimSpace(req.Name), strings.TrimSpace(source.Name), fmt.Sprintf("port-%d", firstPositiveInt(internalPort, hostMappedPort)))
	var hostMappedPortPtr *int
	if hostOK {
		hostMappedPortPtr = &hostMappedPort
	}

	var serviceRecord entity.ServiceRecord
	err := s.deps.DB.WithContext(ctx).
		Where("external_source = ? AND external_id = ?", xiaoheiExternalSource, fmt.Sprintf("%d", source.ID)).
		First(&serviceRecord).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		serviceRecord = entity.ServiceRecord{
			InstanceID:     instanceID,
			Name:           name,
			Protocol:       protocol,
			InternalPort:   internalPort,
			HostMappedPort: hostMappedPortPtr,
			Enabled:        true,
			Remark:         buildServiceRemarkFromUser(source, routerType),
			ExternalSource: xiaoheiExternalSource,
			ExternalID:     fmt.Sprintf("%d", source.ID),
		}
		if err := s.deps.DB.WithContext(ctx).Create(&serviceRecord).Error; err != nil {
			return nil, err
		}
		return &serviceRecord, nil
	}
	if err != nil {
		return nil, err
	}
	serviceRecord.InstanceID = instanceID
	serviceRecord.Name = name
	serviceRecord.Protocol = protocol
	serviceRecord.InternalPort = internalPort
	serviceRecord.HostMappedPort = hostMappedPortPtr
	serviceRecord.Enabled = true
	serviceRecord.Remark = buildServiceRemarkFromUser(source, routerType)
	if err := s.deps.DB.WithContext(ctx).Save(&serviceRecord).Error; err != nil {
		return nil, err
	}
	return &serviceRecord, nil
}

func findUserVPS(items []xiaoheiuser.VPS, vpsID int64) (xiaoheiuser.VPS, bool) {
	for _, item := range items {
		if item.ID == vpsID {
			return item, true
		}
	}
	return xiaoheiuser.VPS{}, false
}

func findUserPortMapping(items []xiaoheiuser.PortMapping, id int64) (xiaoheiuser.PortMapping, bool) {
	for _, item := range items {
		if item.ID == id {
			return item, true
		}
	}
	return xiaoheiuser.PortMapping{}, false
}

func userServiceOptions(mappings []xiaoheiuser.PortMapping) []UserServiceOption {
	items := make([]UserServiceOption, 0, len(mappings))
	for _, mapping := range mappings {
		if mapping.ID <= 0 {
			continue
		}
		items = append(items, UserServiceOption{
			ID:       mapping.ID,
			Name:     firstNonEmpty(strings.TrimSpace(mapping.Name), fmt.Sprintf("端口 %s", strings.TrimSpace(mapping.Sport))),
			Protocol: mapUserProtocol(mapping.PortType),
			Port:     strings.TrimSpace(mapping.Sport),
		})
	}
	return items
}

func mapUserProtocol(portType string) string {
	switch strings.ToLower(strings.TrimSpace(portType)) {
	case "tcp":
		return "tcp"
	case "udp":
		return "udp"
	default:
		return "tcp/udp"
	}
}

func parseMappingPort(raw string) (int, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, false
	}
	port, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, false
	}
	return port, port >= 1 && port <= 65535
}

func firstPositiveInt(values ...int) int {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}

func buildServiceRemarkFromUser(source xiaoheiuser.PortMapping, routerType string) string {
	return fmt.Sprintf(
		"用户选择轻舟端口记录创建；source_mapping_id=%d；router_type=%s；sport=%s；dport=%s；api_url=%s",
		source.ID,
		routerType,
		source.Sport,
		source.Dport,
		source.APIURL,
	)
}
