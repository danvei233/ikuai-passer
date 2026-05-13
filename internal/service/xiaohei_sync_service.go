package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"ikuaipasser/internal/domain/entity"
	"ikuaipasser/internal/lightboat"
	"ikuaipasser/internal/support"
	"ikuaipasser/internal/xiaoheiadmin"
)

const xiaoheiExternalSource = "xiaohei_admin"

type XiaoheiAdminConfigView struct {
	BaseURL    string `json:"base_url"`
	APIKey     string `json:"api_key"`
	TimeoutSec int    `json:"timeout_sec"`
	Configured bool   `json:"configured"`
}

type UpdateXiaoheiAdminConfigReq struct {
	BaseURL    string `json:"base_url"`
	APIKey     string `json:"api_key"`
	TimeoutSec int    `json:"timeout_sec"`
}

type XiaoheiSyncPreviewReq struct {
	Limit        int  `json:"limit"`
	SyncServices bool `json:"sync_services"`
}

type XiaoheiPreviewItem struct {
	XiaoheiVPSID         int64    `json:"xiaohei_vps_id"`
	UserID               int64    `json:"user_id"`
	GoodsTypeID          int64    `json:"goods_type_id"`
	GoodsTypeName        string   `json:"goods_type_name"`
	AutomationInstanceID string   `json:"automation_instance_id"`
	PluginID             string   `json:"plugin_id"`
	PluginInstanceID     string   `json:"plugin_instance_id"`
	HostName             string   `json:"host_name"`
	NodeID               int64    `json:"node_id"`
	NodeName             string   `json:"node_name"`
	LineID               int64    `json:"line_id"`
	NatIP                string   `json:"natip"`
	RemoteAddress        string   `json:"remote_address"`
	NATEnabled           bool     `json:"nat_enabled"`
	PortMappingCount     int      `json:"port_mapping_count"`
	PortCandidates       []int64  `json:"port_candidates,omitempty"`
	ServiceNames         []string `json:"service_names,omitempty"`
}

type XiaoheiPreviewResult struct {
	Checked  int                  `json:"checked"`
	Items    []XiaoheiPreviewItem `json:"items"`
	Failures []XiaoheiSyncFailure `json:"failures"`
}

type XiaoheiSyncReq struct {
	Limit        int  `json:"limit"`
	SyncServices bool `json:"sync_services"`
}

type XiaoheiSyncFailure struct {
	XiaoheiVPSID int64  `json:"xiaohei_vps_id"`
	Reason       string `json:"reason"`
}

type XiaoheiSyncResult struct {
	Checked         int                  `json:"checked"`
	NodeCreated     int                  `json:"node_created"`
	NodeUpdated     int                  `json:"node_updated"`
	InstanceCreated int                  `json:"instance_created"`
	InstanceUpdated int                  `json:"instance_updated"`
	ServiceCreated  int                  `json:"service_created"`
	ServiceUpdated  int                  `json:"service_updated"`
	Items           []XiaoheiPreviewItem `json:"items"`
	Failures        []XiaoheiSyncFailure `json:"failures"`
}

type XiaoheiIntegrationService struct {
	deps *Dependencies
}

type lightboatBinding struct {
	GoodsType xiaoheiadmin.GoodsType
	Config    xiaoheiadmin.LightboatPluginConfig
	Client    *lightboat.Client
}

func NewXiaoheiIntegrationService(deps *Dependencies) *XiaoheiIntegrationService {
	return &XiaoheiIntegrationService{deps: deps}
}

func (s *XiaoheiIntegrationService) GetConfig() XiaoheiAdminConfigView {
	cfg := s.deps.ConfigManager.Get()
	return XiaoheiAdminConfigView{
		BaseURL:    cfg.XiaoheiAdminBaseURL,
		APIKey:     cfg.XiaoheiAdminAPIKey,
		TimeoutSec: cfg.XiaoheiAdminTimeoutSec,
		Configured: strings.TrimSpace(cfg.XiaoheiAdminBaseURL) != "" && strings.TrimSpace(cfg.XiaoheiAdminAPIKey) != "",
	}
}

func (s *XiaoheiIntegrationService) UpdateConfig(req UpdateXiaoheiAdminConfigReq) error {
	return s.deps.ConfigManager.UpdateXiaoheiAdmin(req.BaseURL, req.APIKey, req.TimeoutSec)
}

func (s *XiaoheiIntegrationService) Test(ctx context.Context) (map[string]any, error) {
	client, err := s.newXiaoheiClient()
	if err != nil {
		return nil, err
	}

	vpsItems, total, err := client.ListVPS(ctx, 1, 0)
	if err != nil {
		return nil, err
	}
	goodsTypes, err := client.ListGoodsTypes(ctx)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"vps_total":        total,
		"vps_sample_count": len(vpsItems),
		"goods_type_count": len(goodsTypes),
	}, nil
}

func (s *XiaoheiIntegrationService) Preview(ctx context.Context, req XiaoheiSyncPreviewReq) (*XiaoheiPreviewResult, error) {
	items, _, failures, checked, err := s.collectPreviewItems(ctx, req)
	if err != nil {
		return nil, err
	}
	return &XiaoheiPreviewResult{
		Checked:  checked,
		Items:    items,
		Failures: failures,
	}, nil
}

func (s *XiaoheiIntegrationService) Sync(ctx context.Context, req XiaoheiSyncReq) (*XiaoheiSyncResult, error) {
	previewItems, remoteItems, collectFailures, checked, err := s.collectPreviewItems(ctx, XiaoheiSyncPreviewReq{
		Limit:        req.Limit,
		SyncServices: req.SyncServices,
	})
	if err != nil {
		return nil, err
	}

	result := &XiaoheiSyncResult{
		Checked:  checked,
		Items:    previewItems,
		Failures: collectFailures,
	}

	s.applySyncItems(ctx, result, previewItems, remoteItems, req.SyncServices)
	return result, nil
}

func (s *XiaoheiIntegrationService) SyncOneVPS(ctx context.Context, vpsID int64, syncServices bool) (*XiaoheiSyncResult, error) {
	if vpsID <= 0 {
		return nil, support.BadRequest("小黑 VPS ID 非法", "")
	}

	previewItems, remoteItems, collectFailures, checked, err := s.collectPreviewItems(ctx, XiaoheiSyncPreviewReq{
		SyncServices: syncServices,
	})
	if err != nil {
		return nil, err
	}

	filteredPreviews := make([]XiaoheiPreviewItem, 0, 1)
	filteredRemotes := make([]remotePreview, 0, 1)
	filteredFailures := make([]XiaoheiSyncFailure, 0)
	for idx, preview := range previewItems {
		if preview.XiaoheiVPSID != vpsID {
			continue
		}
		filteredPreviews = append(filteredPreviews, preview)
		filteredRemotes = append(filteredRemotes, remoteItems[idx])
	}
	for _, failure := range collectFailures {
		if failure.XiaoheiVPSID == vpsID {
			filteredFailures = append(filteredFailures, failure)
		}
	}

	result := &XiaoheiSyncResult{
		Checked:  checked,
		Items:    filteredPreviews,
		Failures: filteredFailures,
	}
	if len(filteredPreviews) == 0 {
		if len(result.Failures) == 0 {
			result.Failures = append(result.Failures, XiaoheiSyncFailure{
				XiaoheiVPSID: vpsID,
				Reason:       "未从小黑FS管理后台找到这台机器",
			})
		}
		return result, nil
	}

	s.applySyncItems(ctx, result, filteredPreviews, filteredRemotes, syncServices)
	return result, nil
}

func (s *XiaoheiIntegrationService) applySyncItems(ctx context.Context, result *XiaoheiSyncResult, previewItems []XiaoheiPreviewItem, remoteItems []remotePreview, syncServices bool) {
	for idx, preview := range previewItems {
		remote := remoteItems[idx]
		if err := s.deps.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			node, createdNode, err := upsertNode(tx, remote)
			if err != nil {
				return err
			}
			if createdNode {
				result.NodeCreated++
			} else {
				result.NodeUpdated++
			}

			instance, createdInstance, err := upsertInstance(tx, node, remote)
			if err != nil {
				return err
			}
			if createdInstance {
				result.InstanceCreated++
			} else {
				result.InstanceUpdated++
			}

			if !syncServices {
				return nil
			}
			for _, mapping := range remote.PortMappings {
				createdService, err := upsertServiceRecord(tx, instance, mapping)
				if err != nil {
					return err
				}
				if createdService {
					result.ServiceCreated++
				} else {
					result.ServiceUpdated++
				}
			}
			return nil
		}); err != nil {
			result.Failures = append(result.Failures, XiaoheiSyncFailure{
				XiaoheiVPSID: preview.XiaoheiVPSID,
				Reason:       err.Error(),
			})
		}
	}
}

type remotePreview struct {
	VPS          xiaoheiadmin.VPS
	GoodsType    xiaoheiadmin.GoodsType
	Binding      lightboatBinding
	HostInfo     lightboat.HostInfo
	PortMappings []lightboat.PortMapping
}

func (s *XiaoheiIntegrationService) collectPreviewItems(ctx context.Context, req XiaoheiSyncPreviewReq) ([]XiaoheiPreviewItem, []remotePreview, []XiaoheiSyncFailure, int, error) {
	client, err := s.newXiaoheiClient()
	if err != nil {
		return nil, nil, nil, 0, err
	}

	goodsTypes, err := client.ListGoodsTypes(ctx)
	if err != nil {
		return nil, nil, nil, 0, err
	}
	goodsTypeMap := make(map[int64]xiaoheiadmin.GoodsType, len(goodsTypes))
	for _, item := range goodsTypes {
		goodsTypeMap[item.ID] = item
	}

	vpsItems, err := client.ListAllVPS(ctx, 200)
	if err != nil {
		return nil, nil, nil, 0, err
	}
	if req.Limit > 0 && len(vpsItems) > req.Limit {
		vpsItems = vpsItems[:req.Limit]
	}

	bindingCache := make(map[string]lightboatBinding)
	previews := make([]XiaoheiPreviewItem, 0, len(vpsItems))
	remotes := make([]remotePreview, 0, len(vpsItems))
	failures := make([]XiaoheiSyncFailure, 0)
	for _, vpsItem := range vpsItems {
		gt, ok := goodsTypeMap[vpsItem.GoodsTypeID]
		if !ok {
			failures = append(failures, XiaoheiSyncFailure{
				XiaoheiVPSID: vpsItem.ID,
				Reason:       fmt.Sprintf("goods_type_id=%d 无法解析", vpsItem.GoodsTypeID),
			})
			continue
		}
		binding, err := s.resolveLightboatBinding(ctx, client, gt, bindingCache)
		if err != nil {
			failures = append(failures, XiaoheiSyncFailure{
				XiaoheiVPSID: vpsItem.ID,
				Reason:       "解析 lightboat 插件配置失败：" + err.Error(),
			})
			continue
		}

		hostID, err := strconv.ParseInt(strings.TrimSpace(vpsItem.AutomationInstanceID), 10, 64)
		if err != nil || hostID <= 0 {
			failures = append(failures, XiaoheiSyncFailure{
				XiaoheiVPSID: vpsItem.ID,
				Reason:       "automation_instance_id 非法：" + vpsItem.AutomationInstanceID,
			})
			continue
		}

		hostInfo, err := binding.Client.GetHostInfo(ctx, hostID)
		if err != nil {
			failures = append(failures, XiaoheiSyncFailure{
				XiaoheiVPSID: vpsItem.ID,
				Reason:       fmt.Sprintf("lightboat hostinfo(host_id=%d) 失败：%s", hostID, err.Error()),
			})
			continue
		}

		portMappings := []lightboat.PortMapping{}
		if req.SyncServices {
			portMappings, err = binding.Client.ListPortMappings(ctx, hostID)
			if err != nil {
				failures = append(failures, XiaoheiSyncFailure{
					XiaoheiVPSID: vpsItem.ID,
					Reason:       fmt.Sprintf("lightboat nat_acl_list(host_id=%d) 失败：%s", hostID, err.Error()),
				})
				continue
			}
		}

		serviceNames := make([]string, 0, len(portMappings))
		for _, mapping := range portMappings {
			if strings.TrimSpace(mapping.Name) != "" {
				serviceNames = append(serviceNames, mapping.Name)
			}
		}

		previews = append(previews, XiaoheiPreviewItem{
			XiaoheiVPSID:         vpsItem.ID,
			UserID:               vpsItem.UserID,
			GoodsTypeID:          vpsItem.GoodsTypeID,
			GoodsTypeName:        gt.Name,
			AutomationInstanceID: vpsItem.AutomationInstanceID,
			PluginID:             gt.AutomationPluginID,
			PluginInstanceID:     gt.AutomationInstanceID,
			HostName:             firstNonEmpty(hostInfo.HostName, vpsItem.Name),
			NodeID:               hostInfo.NodeID,
			NodeName:             firstNonEmpty(hostInfo.NodeName, fmt.Sprintf("node-%d", hostInfo.NodeID)),
			LineID:               firstPositive(hostInfo.LineID, vpsItem.LineID),
			NatIP:                lightboatNatIP(hostInfo),
			RemoteAddress:        firstNonEmpty(hostInfo.RemoteIP, stringValue(vpsItem.AccessInfo["remote_ip"])),
			NATEnabled:           hostInfo.IsNAT,
			PortMappingCount:     len(portMappings),
			ServiceNames:         serviceNames,
		})
		remotes = append(remotes, remotePreview{
			VPS:          vpsItem,
			GoodsType:    gt,
			Binding:      binding,
			HostInfo:     hostInfo,
			PortMappings: portMappings,
		})
	}

	return previews, remotes, failures, len(vpsItems), nil
}

func (s *XiaoheiIntegrationService) resolveLightboatBinding(ctx context.Context, client *xiaoheiadmin.Client, goodsType xiaoheiadmin.GoodsType, cache map[string]lightboatBinding) (lightboatBinding, error) {
	key := goodsType.AutomationPluginID + ":" + goodsType.AutomationInstanceID
	if binding, ok := cache[key]; ok {
		return binding, nil
	}

	cfg, err := client.GetPluginInstanceConfig(ctx, firstNonEmpty(goodsType.AutomationCategory, "automation"), goodsType.AutomationPluginID, goodsType.AutomationInstanceID)
	if err != nil {
		return lightboatBinding{}, err
	}
	if strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(cfg.APIKey) == "" {
		return lightboatBinding{}, support.BadRequest("lightboat 插件配置不完整", key)
	}

	timeout := timeSeconds(cfg.TimeoutSec)
	lightboatClient, err := lightboat.NewClient(lightboat.Config{
		BaseURL: cfg.BaseURL,
		APIKey:  cfg.APIKey,
		Timeout: timeout,
	})
	if err != nil {
		return lightboatBinding{}, err
	}

	binding := lightboatBinding{
		GoodsType: goodsType,
		Config:    cfg,
		Client:    lightboatClient,
	}
	cache[key] = binding
	return binding, nil
}

func (s *XiaoheiIntegrationService) newXiaoheiClient() (*xiaoheiadmin.Client, error) {
	cfg := s.deps.ConfigManager.Get()
	return xiaoheiadmin.NewClient(xiaoheiadmin.Config{
		BaseURL: cfg.XiaoheiAdminBaseURL,
		APIKey:  cfg.XiaoheiAdminAPIKey,
		Timeout: timeSeconds(cfg.XiaoheiAdminTimeoutSec),
	})
}

func upsertNode(tx *gorm.DB, remote remotePreview) (*entity.Node, bool, error) {
	externalID := nodeExternalID(remote)

	var node entity.Node
	err := tx.Where("external_source = ? AND external_id = ?", xiaoheiExternalSource, externalID).First(&node).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		node = entity.Node{
			Name:           firstNonEmpty(remote.HostInfo.NodeName, fmt.Sprintf("node-%d", remote.HostInfo.NodeID)),
			HostIP:         "",
			Enabled:        true,
			Remark:         buildNodeRemark(remote),
			ExternalSource: xiaoheiExternalSource,
			ExternalID:     externalID,
		}
		if err := tx.Create(&node).Error; err != nil {
			return nil, false, err
		}
		return &node, true, nil
	}
	if err != nil {
		return nil, false, err
	}

	node.Name = firstNonEmpty(remote.HostInfo.NodeName, node.Name)
	// Node.host_ip is the manually maintained independent host IP used by level1 routing.
	// Do not infer or overwrite it from Lightboat host info during sync.
	node.Enabled = true
	node.Remark = buildNodeRemark(remote)
	if err := tx.Save(&node).Error; err != nil {
		return nil, false, err
	}
	return &node, false, nil
}

func upsertInstance(tx *gorm.DB, node *entity.Node, remote remotePreview) (*entity.Instance, bool, error) {
	natIP := lightboatNatIP(remote.HostInfo)
	if natIP == "" {
		return nil, false, support.BadRequest("lightboat hostinfo 未返回 ip，无法写入 natip", strconv.FormatInt(remote.VPS.ID, 10))
	}

	var instance entity.Instance
	err := tx.Where("external_source = ? AND external_id = ?", xiaoheiExternalSource, strconv.FormatInt(remote.VPS.ID, 10)).First(&instance).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		instance = entity.Instance{
			NodeID:              node.ID,
			Name:                firstNonEmpty(remote.HostInfo.HostName, remote.VPS.Name),
			NatIP:               natIP,
			Enabled:             true,
			Remark:              buildInstanceRemark(remote),
			ExternalSource:      xiaoheiExternalSource,
			ExternalID:          strconv.FormatInt(remote.VPS.ID, 10),
			ExternalUserID:      remote.VPS.UserID,
			ExternalGoodsTypeID: remote.VPS.GoodsTypeID,
			ExternalHostID:      remote.VPS.AutomationInstanceID,
		}
		if err := tx.Create(&instance).Error; err != nil {
			return nil, false, err
		}
		return &instance, true, nil
	}
	if err != nil {
		return nil, false, err
	}

	instance.NodeID = node.ID
	instance.Name = firstNonEmpty(remote.HostInfo.HostName, remote.VPS.Name)
	instance.NatIP = natIP
	instance.Enabled = true
	instance.Remark = buildInstanceRemark(remote)
	instance.ExternalUserID = remote.VPS.UserID
	instance.ExternalGoodsTypeID = remote.VPS.GoodsTypeID
	instance.ExternalHostID = remote.VPS.AutomationInstanceID
	if err := tx.Save(&instance).Error; err != nil {
		return nil, false, err
	}
	return &instance, false, nil
}

func upsertServiceRecord(tx *gorm.DB, instance *entity.Instance, mapping lightboat.PortMapping) (bool, error) {
	internalPort, err := strconv.Atoi(strings.TrimSpace(mapping.Dport))
	if err != nil || internalPort <= 0 {
		return false, support.BadRequest("lightboat 端口映射 dport 非法", mapping.Dport)
	}

	var serviceRecord entity.ServiceRecord
	err = tx.Where("external_source = ? AND external_id = ?", xiaoheiExternalSource, strconv.FormatInt(mapping.ID, 10)).First(&serviceRecord).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		serviceRecord = entity.ServiceRecord{
			InstanceID:     instance.ID,
			Name:           firstNonEmpty(strings.TrimSpace(mapping.Name), fmt.Sprintf("port-%s", mapping.Sport)),
			Protocol:       mapPortType(mapping.PortType),
			InternalPort:   internalPort,
			HostMappedPort: nil,
			Enabled:        true,
			Remark:         buildServiceRemark(mapping),
			ExternalSource: xiaoheiExternalSource,
			ExternalID:     strconv.FormatInt(mapping.ID, 10),
		}
		if err := tx.Create(&serviceRecord).Error; err != nil {
			return false, err
		}
		return true, nil
	}
	if err != nil {
		return false, err
	}

	serviceRecord.InstanceID = instance.ID
	serviceRecord.Name = firstNonEmpty(strings.TrimSpace(mapping.Name), serviceRecord.Name)
	serviceRecord.Protocol = mapPortType(mapping.PortType)
	serviceRecord.InternalPort = internalPort
	serviceRecord.Enabled = true
	serviceRecord.Remark = buildServiceRemark(mapping)
	if err := tx.Save(&serviceRecord).Error; err != nil {
		return false, err
	}
	return false, nil
}

func nodeExternalID(remote remotePreview) string {
	if remote.HostInfo.NodeID > 0 {
		return fmt.Sprintf("goods_type:%d:node:%d", remote.VPS.GoodsTypeID, remote.HostInfo.NodeID)
	}
	return fmt.Sprintf("goods_type:%d:node_name:%s", remote.VPS.GoodsTypeID, strings.ToLower(strings.TrimSpace(remote.HostInfo.NodeName)))
}

func lightboatNatIP(info lightboat.HostInfo) string {
	return strings.TrimSpace(info.IP)
}

func buildNodeRemark(remote remotePreview) string {
	return fmt.Sprintf(
		"来源 xiaoheifs/lightboat；goods_type_id=%d；node_id=%d；line_id=%d；lightboat_ip=%s",
		remote.VPS.GoodsTypeID,
		remote.HostInfo.NodeID,
		firstPositive(remote.HostInfo.LineID, remote.VPS.LineID),
		remote.HostInfo.IP,
	)
}

func buildInstanceRemark(remote remotePreview) string {
	return fmt.Sprintf(
		"来源 xiaoheifs/lightboat；xiaohei_vps_id=%d；user_id=%d；host_id=%s；natip=%s；remote=%s",
		remote.VPS.ID,
		remote.VPS.UserID,
		remote.VPS.AutomationInstanceID,
		lightboatNatIP(remote.HostInfo),
		firstNonEmpty(remote.HostInfo.RemoteIP, stringValue(remote.VPS.AccessInfo["remote_ip"])),
	)
}

func buildServiceRemark(mapping lightboat.PortMapping) string {
	return fmt.Sprintf("来源 lightboat nat_acl_list；sport=%s；dport=%s；api_url=%s；dip=%s", mapping.Sport, mapping.Dport, mapping.APIURL, mapping.DIP)
}

func mapPortType(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "tcp":
		return entity.ProtocolTCP
	case "udp":
		return entity.ProtocolUDP
	default:
		return entity.ProtocolTCPUDP
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func firstPositive(values ...int64) int64 {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprintf("%v", value))
}

func timeSeconds(seconds int) time.Duration {
	if seconds <= 0 {
		seconds = 15
	}
	return time.Duration(seconds) * time.Second
}
