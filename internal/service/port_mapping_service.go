package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"ikuaipasser/internal/domain/entity"
	"ikuaipasser/internal/httpapi/dto"
	"ikuaipasser/internal/ikuai"
	"ikuaipasser/internal/support"
)

type PortMappingService struct {
	deps      *Dependencies
	allocator *PortAllocator
}

type RebuildResult struct {
	SuccessCount int              `json:"success_count"`
	FailureCount int              `json:"failure_count"`
	Failures     []RebuildFailure `json:"failures"`
}

type RebuildFailure struct {
	PortMappingID uint   `json:"port_mapping_id"`
	Reason        string `json:"reason"`
}

type SyncResult struct {
	Checked      int                       `json:"checked"`
	LocalMissing []ikuai.RemotePortMapping `json:"local_missing"`
}

type AccessAddressItem struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Protocol string `json:"protocol"`
}

func NewPortMappingService(deps *Dependencies) *PortMappingService {
	return &PortMappingService{
		deps:      deps,
		allocator: NewPortAllocator(deps),
	}
}

func (s *PortMappingService) SuggestPortsFromQuery(ctx context.Context, req dto.SuggestPortsQuery) ([]int, error) {
	return s.allocator.SuggestPortsFromQuery(ctx, req)
}

func (s *PortMappingService) List(ctx context.Context) ([]entity.PortMapping, error) {
	return listAll[entity.PortMapping](s.deps.DB.WithContext(ctx))
}

func (s *PortMappingService) Get(ctx context.Context, id uint) (*entity.PortMapping, error) {
	return getByID[entity.PortMapping](s.deps.DB.WithContext(ctx), id)
}

func (s *PortMappingService) Create(ctx context.Context, req dto.CreatePortMappingReq) (*entity.PortMapping, string, error) {
	serviceRecord, instance, node, accelerateIP, router, relation, targetIP, targetPort, err := s.resolveMapping(ctx, req.ServiceRecordID, req.AccelerateIPID, req.Protocol)
	if err != nil {
		return nil, "", err
	}
	_ = relation

	candidates, err := s.allocator.SuggestAvailablePorts(ctx, accelerateIP.ID, req.Protocol, req.PreferredExternalPort, 20)
	if err != nil {
		return nil, "", err
	}
	if err := validatePortSuggestions(candidates); err != nil {
		return nil, "", err
	}

	mapping, err := s.reservePortMapping(ctx, reservePortMappingInput{
		ServiceRecord: serviceRecord,
		Instance:      instance,
		Node:          node,
		AccelerateIP:  accelerateIP,
		Router:        router,
		Protocol:      req.Protocol,
		TargetIP:      targetIP,
		TargetPort:    targetPort,
		Candidates:    candidates,
	})
	if err != nil {
		return nil, "", err
	}

	accessAddress := fmt.Sprintf("%s:%d", mapping.DisplayAddress, mapping.ExternalPort)
	client, err := s.deps.IKuaiFactory.ClientFor(*router)
	if err != nil {
		return nil, "", err
	}

	remote, err := client.CreatePortMapping(ctx, ikuai.CreateRemotePortMappingReq{
		LineField:    accelerateIP.LineField,
		Protocol:     mapping.Protocol,
		ExternalPort: mapping.ExternalPort,
		TargetIP:     mapping.TargetIP,
		TargetPort:   mapping.TargetPort,
		Enabled:      true,
		Comment:      mappingComment(serviceRecord.Name, node.Name, instance.Name),
	})
	if err != nil {
		_ = s.deps.DB.WithContext(ctx).
			Model(&entity.PortMapping{}).
			Where("id = ?", mapping.ID).
			Updates(map[string]interface{}{
				"status":     entity.PortMappingFailed,
				"last_error": err.Error(),
			}).Error
		return mapping, accessAddress, support.BadRequest("iKuai 创建端口映射失败", err.Error())
	}

	now := time.Now()
	ruleID := remote.RuleID
	if err := s.deps.DB.WithContext(ctx).
		Model(&entity.PortMapping{}).
		Where("id = ?", mapping.ID).
		Updates(map[string]interface{}{
			"ikuai_rule_id": ruleID,
			"status":        entity.PortMappingActive,
			"last_sync_at":  &now,
			"last_error":    "",
		}).Error; err != nil {
		rollbackErr := client.DeletePortMapping(ctx, ruleID)
		detail := err.Error()
		if rollbackErr != nil {
			detail = fmt.Sprintf("%s; 删除远端规则失败: %v", detail, rollbackErr)
		}
		_ = s.deps.DB.WithContext(ctx).
			Model(&entity.PortMapping{}).
			Where("id = ?", mapping.ID).
			Updates(map[string]interface{}{
				"status":     entity.PortMappingFailed,
				"last_error": detail,
			}).Error
		if isUniqueError(err) {
			return mapping, accessAddress, support.Conflict("iKuai 规则编号冲突，创建已撤销", detail)
		}
		return mapping, accessAddress, support.Internal("iKuai 创建规则成功但本地写库失败，创建已撤销", errors.New(detail))
	}

	updated, _ := s.Get(ctx, mapping.ID)
	return updated, accessAddress, nil
}

func (s *PortMappingService) Update(ctx context.Context, id uint, req dto.UpdatePortMappingReq) (*entity.PortMapping, string, error) {
	mapping, err := s.Get(ctx, id)
	if err != nil {
		return nil, "", err
	}
	if mapping.IKuaiRuleID == nil || *mapping.IKuaiRuleID == "" {
		return nil, "", support.BadRequest("缺少 iKuai 规则 ID，无法直接修改，请先执行重建", "")
	}

	serviceRecord, instance, node, accelerateIP, router, _, targetIP, targetPort, err := s.resolveMapping(ctx, req.ServiceRecordID, req.AccelerateIPID, req.Protocol)
	if err != nil {
		return nil, "", err
	}
	if err := validateAccelerateIPExternalPort(*accelerateIP, req.ExternalPort); err != nil {
		return nil, "", err
	}

	if err := s.deps.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		mapping.ServiceRecordID = serviceRecord.ID
		mapping.InstanceID = instance.ID
		mapping.NodeID = node.ID
		mapping.IKuaiRouterID = router.ID
		mapping.AccelerateIPID = accelerateIP.ID
		mapping.RouterTypeSnapshot = router.RouterType
		mapping.Protocol = req.Protocol
		mapping.ExternalPort = req.ExternalPort
		mapping.TargetIP = targetIP
		mapping.TargetPort = targetPort
		mapping.DisplayAddress = accelerateIP.DisplayAddress
		mapping.Status = entity.PortMappingPending
		mapping.LastError = ""
		if err := tx.Save(mapping).Error; err != nil {
			if isUniqueError(err) {
				return support.Conflict("端口已被占用", err.Error())
			}
			return err
		}
		return nil
	}); err != nil {
		return nil, "", err
	}

	client, err := s.deps.IKuaiFactory.ClientFor(*router)
	if err != nil {
		return nil, "", err
	}

	_, err = client.UpdatePortMapping(ctx, *mapping.IKuaiRuleID, ikuai.UpdateRemotePortMappingReq{
		LineField:    accelerateIP.LineField,
		Protocol:     mapping.Protocol,
		ExternalPort: mapping.ExternalPort,
		TargetIP:     mapping.TargetIP,
		TargetPort:   mapping.TargetPort,
		Enabled:      true,
		Comment:      mappingComment(serviceRecord.Name, node.Name, instance.Name),
	})
	if err != nil {
		_ = s.deps.DB.WithContext(ctx).Model(&entity.PortMapping{}).
			Where("id = ?", mapping.ID).
			Updates(map[string]interface{}{
				"status":     entity.PortMappingFailed,
				"last_error": err.Error(),
			}).Error
		return mapping, "", support.BadRequest("iKuai 更新端口映射失败", err.Error())
	}

	now := time.Now()
	if err := s.deps.DB.WithContext(ctx).Model(&entity.PortMapping{}).
		Where("id = ?", mapping.ID).
		Updates(map[string]interface{}{
			"status":       entity.PortMappingActive,
			"last_sync_at": &now,
			"last_error":   "",
		}).Error; err != nil {
		return nil, "", err
	}

	updated, _ := s.Get(ctx, id)
	return updated, fmt.Sprintf("%s:%d", updated.DisplayAddress, updated.ExternalPort), nil
}

func (s *PortMappingService) Delete(ctx context.Context, id uint) error {
	mapping, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if mapping.IKuaiRuleID == nil || *mapping.IKuaiRuleID == "" {
		return support.BadRequest("ikuai_rule_id 为空，无法删除远端规则", "")
	}

	router, err := getByID[entity.IKuaiRouter](s.deps.DB.WithContext(ctx), mapping.IKuaiRouterID)
	if err != nil {
		return err
	}
	client, err := s.deps.IKuaiFactory.ClientFor(*router)
	if err != nil {
		return err
	}

	if err := client.DeletePortMapping(ctx, *mapping.IKuaiRuleID); err != nil {
		_ = s.deps.DB.WithContext(ctx).Model(&entity.PortMapping{}).
			Where("id = ?", mapping.ID).
			Update("last_error", err.Error()).Error
		return support.BadRequest("iKuai 删除端口映射失败", err.Error())
	}

	mapping.Status = entity.PortMappingDeleted
	if err := s.deps.DB.WithContext(ctx).Save(mapping).Error; err != nil {
		return err
	}
	return s.deps.DB.WithContext(ctx).Delete(mapping).Error
}

func (s *PortMappingService) Rebuild(ctx context.Context, req dto.RebuildPortMappingsReq) (*RebuildResult, error) {
	var mappings []entity.PortMapping
	query := s.deps.DB.WithContext(ctx).Where("status IN ?", []string{
		entity.PortMappingActive,
		entity.PortMappingFailed,
		entity.PortMappingOutOfSync,
		entity.PortMappingRemoteMiss,
	})
	if req.IKuaiRouterID != nil {
		query = query.Where("ikuai_router_id = ?", *req.IKuaiRouterID)
	}
	if req.NodeID != nil {
		query = query.Where("node_id = ?", *req.NodeID)
	}
	if req.ServiceRecordID != nil {
		query = query.Where("service_record_id = ?", *req.ServiceRecordID)
	}
	if err := query.Find(&mappings).Error; err != nil {
		return nil, err
	}

	result := &RebuildResult{}
	for _, mapping := range mappings {
		if err := s.rebuildOne(ctx, &mapping); err != nil {
			result.FailureCount++
			result.Failures = append(result.Failures, RebuildFailure{
				PortMappingID: mapping.ID,
				Reason:        err.Error(),
			})
			continue
		}
		result.SuccessCount++
	}

	return result, nil
}

func (s *PortMappingService) RebuildOne(ctx context.Context, id uint) error {
	mapping, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	return s.rebuildOne(ctx, mapping)
}

func (s *PortMappingService) rebuildOne(ctx context.Context, mapping *entity.PortMapping) error {
	serviceRecord, instance, node, accelerateIP, router, _, targetIP, targetPort, err := s.resolveMapping(ctx, mapping.ServiceRecordID, mapping.AccelerateIPID, mapping.Protocol)
	if err != nil {
		return err
	}
	if err := validateAccelerateIPExternalPort(*accelerateIP, mapping.ExternalPort); err != nil {
		return err
	}

	client, err := s.deps.IKuaiFactory.ClientFor(*router)
	if err != nil {
		return err
	}

	if mapping.IKuaiRuleID == nil || *mapping.IKuaiRuleID == "" {
		remote, err := client.CreatePortMapping(ctx, ikuai.CreateRemotePortMappingReq{
			LineField:    accelerateIP.LineField,
			Protocol:     mapping.Protocol,
			ExternalPort: mapping.ExternalPort,
			TargetIP:     targetIP,
			TargetPort:   targetPort,
			Enabled:      true,
			Comment:      mappingComment(serviceRecord.Name, node.Name, instance.Name),
		})
		if err != nil {
			_ = s.markMappingFailure(ctx, mapping.ID, err)
			return err
		}
		now := time.Now()
		return s.deps.DB.WithContext(ctx).Model(&entity.PortMapping{}).
			Where("id = ?", mapping.ID).
			Updates(map[string]interface{}{
				"ikuai_rule_id":        remote.RuleID,
				"target_ip":            targetIP,
				"target_port":          targetPort,
				"router_type_snapshot": router.RouterType,
				"display_address":      accelerateIP.DisplayAddress,
				"status":               entity.PortMappingActive,
				"last_sync_at":         &now,
				"last_error":           "",
			}).Error
	}

	_, err = client.UpdatePortMapping(ctx, *mapping.IKuaiRuleID, ikuai.UpdateRemotePortMappingReq{
		LineField:    accelerateIP.LineField,
		Protocol:     mapping.Protocol,
		ExternalPort: mapping.ExternalPort,
		TargetIP:     targetIP,
		TargetPort:   targetPort,
		Enabled:      true,
		Comment:      mappingComment(serviceRecord.Name, node.Name, instance.Name),
	})
	if err != nil {
		_ = s.markMappingFailure(ctx, mapping.ID, err)
		return err
	}

	now := time.Now()
	return s.deps.DB.WithContext(ctx).Model(&entity.PortMapping{}).
		Where("id = ?", mapping.ID).
		Updates(map[string]interface{}{
			"target_ip":            targetIP,
			"target_port":          targetPort,
			"router_type_snapshot": router.RouterType,
			"display_address":      accelerateIP.DisplayAddress,
			"status":               entity.PortMappingActive,
			"last_sync_at":         &now,
			"last_error":           "",
		}).Error
}

func (s *PortMappingService) Sync(ctx context.Context, req dto.SyncPortMappingsReq) (*SyncResult, error) {
	var routers []entity.IKuaiRouter
	routerQuery := s.deps.DB.WithContext(ctx)
	if req.IKuaiRouterID != nil {
		routerQuery = routerQuery.Where("id = ?", *req.IKuaiRouterID)
	}
	if err := routerQuery.Find(&routers).Error; err != nil {
		return nil, err
	}

	result := &SyncResult{}
	for _, router := range routers {
		if err := s.syncRouter(ctx, router, result); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (s *PortMappingService) AccessByNode(ctx context.Context, nodeID uint) ([]AccessAddressItem, error) {
	return s.accessQuery(ctx, "port_mappings.node_id = ?", nodeID)
}

func (s *PortMappingService) AccessByInstance(ctx context.Context, instanceID uint) ([]AccessAddressItem, error) {
	return s.accessQuery(ctx, "port_mappings.instance_id = ?", instanceID)
}

func (s *PortMappingService) AccessByServiceRecord(ctx context.Context, serviceRecordID uint) ([]AccessAddressItem, error) {
	return s.accessQuery(ctx, "port_mappings.service_record_id = ?", serviceRecordID)
}

func (s *PortMappingService) accessQuery(ctx context.Context, condition string, value uint) ([]AccessAddressItem, error) {
	var rows []struct {
		Name           string
		DisplayAddress string
		ExternalPort   int
		Protocol       string
	}

	err := s.deps.DB.WithContext(ctx).
		Table("port_mappings").
		Select("accelerate_ips.name, port_mappings.display_address, port_mappings.external_port, port_mappings.protocol").
		Joins("join accelerate_ips on accelerate_ips.id = port_mappings.accelerate_ip_id").
		Joins("join node_accelerate_ips on node_accelerate_ips.node_id = port_mappings.node_id and node_accelerate_ips.accelerate_ip_id = port_mappings.accelerate_ip_id").
		Where(condition, value).
		Where("port_mappings.status = ?", entity.PortMappingActive).
		Where("node_accelerate_ips.enabled = ?", true).
		Where("node_accelerate_ips.visible = ?", true).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	items := make([]AccessAddressItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, AccessAddressItem{
			Name:     row.Name,
			Address:  fmt.Sprintf("%s:%d", row.DisplayAddress, row.ExternalPort),
			Protocol: row.Protocol,
		})
	}
	return items, nil
}

type reservePortMappingInput struct {
	ServiceRecord *entity.ServiceRecord
	Instance      *entity.Instance
	Node          *entity.Node
	AccelerateIP  *entity.AccelerateIP
	Router        *entity.IKuaiRouter
	Protocol      string
	TargetIP      string
	TargetPort    int
	Candidates    []int
}

func (s *PortMappingService) reservePortMapping(ctx context.Context, input reservePortMappingInput) (*entity.PortMapping, error) {
	var created entity.PortMapping
	err := s.deps.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, port := range input.Candidates {
			item := entity.PortMapping{
				ServiceRecordID:    input.ServiceRecord.ID,
				InstanceID:         input.Instance.ID,
				NodeID:             input.Node.ID,
				IKuaiRouterID:      input.Router.ID,
				AccelerateIPID:     input.AccelerateIP.ID,
				RouterTypeSnapshot: input.Router.RouterType,
				Protocol:           input.Protocol,
				ExternalPort:       port,
				TargetIP:           input.TargetIP,
				TargetPort:         input.TargetPort,
				DisplayAddress:     input.AccelerateIP.DisplayAddress,
				Status:             entity.PortMappingPending,
			}
			if err := tx.Create(&item).Error; err != nil {
				if isUniqueError(err) {
					continue
				}
				return err
			}
			created = item
			return nil
		}
		return support.Conflict("端口被占用且找不到相近可用端口", "")
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

func (s *PortMappingService) resolveMapping(ctx context.Context, serviceRecordID, accelerateIPID uint, protocol string) (*entity.ServiceRecord, *entity.Instance, *entity.Node, *entity.AccelerateIP, *entity.IKuaiRouter, *entity.NodeAccelerateIP, string, int, error) {
	serviceRecord, err := getByID[entity.ServiceRecord](s.deps.DB.WithContext(ctx), serviceRecordID)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, "", 0, err
	}
	instance, err := getByID[entity.Instance](s.deps.DB.WithContext(ctx), serviceRecord.InstanceID)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, "", 0, err
	}
	node, err := getByID[entity.Node](s.deps.DB.WithContext(ctx), instance.NodeID)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, "", 0, err
	}
	accelerateIP, err := getByID[entity.AccelerateIP](s.deps.DB.WithContext(ctx), accelerateIPID)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, "", 0, err
	}
	router, err := getByID[entity.IKuaiRouter](s.deps.DB.WithContext(ctx), accelerateIP.IKuaiRouterID)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, "", 0, err
	}
	var relation entity.NodeAccelerateIP
	if err := s.deps.DB.WithContext(ctx).
		Where("node_id = ? and accelerate_ip_id = ?", node.ID, accelerateIP.ID).
		First(&relation).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, nil, nil, nil, nil, "", 0, support.BadRequest("节点未启用该加速 IP", "")
		}
		return nil, nil, nil, nil, nil, nil, "", 0, err
	}
	if !relation.Enabled {
		return nil, nil, nil, nil, nil, nil, "", 0, support.BadRequest("节点未启用该加速 IP", "")
	}
	if !node.Enabled {
		return nil, nil, nil, nil, nil, nil, "", 0, support.BadRequest("节点已禁用", "")
	}
	if !instance.Enabled {
		return nil, nil, nil, nil, nil, nil, "", 0, support.BadRequest("VPS/用户机器已禁用", "")
	}
	if !serviceRecord.Enabled {
		return nil, nil, nil, nil, nil, nil, "", 0, support.BadRequest("服务记录已禁用", "")
	}
	if !accelerateIP.Enabled {
		return nil, nil, nil, nil, nil, nil, "", 0, support.BadRequest("加速 IP 已禁用", "")
	}
	if !router.Enabled {
		return nil, nil, nil, nil, nil, nil, "", 0, support.BadRequest("IKuaiRouter 已禁用", "")
	}
	if !protocolCompatible(serviceRecord.Protocol, protocol) {
		return nil, nil, nil, nil, nil, nil, "", 0, support.BadRequest("服务记录协议与端口映射协议不兼容", "")
	}

	targetIP, targetPort, err := resolveTarget(router.RouterType, node, instance, serviceRecord)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, "", 0, err
	}

	return serviceRecord, instance, node, accelerateIP, router, &relation, targetIP, targetPort, nil
}

func resolveTarget(routerType string, node *entity.Node, instance *entity.Instance, serviceRecord *entity.ServiceRecord) (string, int, error) {
	switch routerType {
	case entity.RouterTypeLevel1:
		if strings.TrimSpace(node.HostIP) == "" {
			return "", 0, support.BadRequest("一级路由缺少宿主机 IP", "level1 但 node.host_ip 为空")
		}
		if serviceRecord.HostMappedPort == nil || *serviceRecord.HostMappedPort == 0 {
			return "", 0, support.BadRequest("一级路由缺少宿主机映射端口", "level1 但 service_record.host_mapped_port 为空")
		}
		return node.HostIP, *serviceRecord.HostMappedPort, nil
	case entity.RouterTypeLevel2:
		if strings.TrimSpace(instance.NatIP) == "" {
			return "", 0, support.BadRequest("二级路由缺少 natip", "level2 但 instance.natip 为空")
		}
		if serviceRecord.InternalPort == 0 {
			return "", 0, support.BadRequest("二级路由缺少内网端口", "level2 但 service_record.internal_port 为空")
		}
		return instance.NatIP, serviceRecord.InternalPort, nil
	default:
		return "", 0, support.BadRequest("未知的路由类型", routerType)
	}
}

func mappingComment(serviceName, nodeName, instanceName string) string {
	return fmt.Sprintf("ikuaipasser:%s:%s:%s", serviceName, nodeName, instanceName)
}

func protocolCompatible(serviceProtocol, requested string) bool {
	if serviceProtocol == requested {
		return true
	}
	return serviceProtocol == entity.ProtocolTCPUDP &&
		(requested == entity.ProtocolTCP || requested == entity.ProtocolUDP)
}

func (s *PortMappingService) markMappingFailure(ctx context.Context, id uint, err error) error {
	return s.deps.DB.WithContext(ctx).Model(&entity.PortMapping{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     entity.PortMappingFailed,
			"last_error": err.Error(),
		}).Error
}

func (s *PortMappingService) syncRouter(ctx context.Context, router entity.IKuaiRouter, result *SyncResult) error {
	client, err := s.deps.IKuaiFactory.ClientFor(router)
	if err != nil {
		return err
	}
	remoteItems, err := client.ListPortMappings(ctx)
	if err != nil {
		return err
	}

	var localMappings []entity.PortMapping
	if err := s.deps.DB.WithContext(ctx).
		Where("ikuai_router_id = ?", router.ID).
		Find(&localMappings).Error; err != nil {
		return err
	}

	remoteByRuleID := make(map[string]ikuai.RemotePortMapping, len(remoteItems))
	for _, item := range remoteItems {
		remoteByRuleID[item.RuleID] = item
	}

	matched := make(map[string]struct{})
	now := time.Now()
	for _, local := range localMappings {
		result.Checked++
		if local.IKuaiRuleID == nil || *local.IKuaiRuleID == "" {
			_ = s.deps.DB.WithContext(ctx).Model(&entity.PortMapping{}).
				Where("id = ?", local.ID).
				Updates(map[string]interface{}{
					"status":       entity.PortMappingRemoteMiss,
					"last_sync_at": &now,
					"last_error":   "本地缺少 ikuai_rule_id，无法匹配远端规则",
				}).Error
			continue
		}

		remote, ok := remoteByRuleID[*local.IKuaiRuleID]
		if !ok {
			_ = s.deps.DB.WithContext(ctx).Model(&entity.PortMapping{}).
				Where("id = ?", local.ID).
				Updates(map[string]interface{}{
					"status":       entity.PortMappingRemoteMiss,
					"last_sync_at": &now,
					"last_error":   "本地有记录但 iKuai 规则不存在",
				}).Error
			continue
		}

		matched[remote.RuleID] = struct{}{}
		status := entity.PortMappingActive
		lastError := ""
		if remote.LineField != "" && remote.ExternalPort == local.ExternalPort &&
			remote.TargetIP == local.TargetIP &&
			remote.TargetPort == local.TargetPort &&
			remote.Protocol == local.Protocol {
			status = entity.PortMappingActive
		} else {
			status = entity.PortMappingOutOfSync
			lastError = "本地和远端规则不一致"
		}

		_ = s.deps.DB.WithContext(ctx).Model(&entity.PortMapping{}).
			Where("id = ?", local.ID).
			Updates(map[string]interface{}{
				"status":       status,
				"last_sync_at": &now,
				"last_error":   lastError,
			}).Error
	}

	for _, remote := range remoteItems {
		if _, ok := matched[remote.RuleID]; ok {
			continue
		}
		result.LocalMissing = append(result.LocalMissing, remote)
	}

	return nil
}
