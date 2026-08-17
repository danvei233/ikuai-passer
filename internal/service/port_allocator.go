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
)

type PortAllocator struct {
	deps *Dependencies
}

func NewPortAllocator(deps *Dependencies) *PortAllocator {
	return &PortAllocator{
		deps: deps,
	}
}

func (a *PortAllocator) SuggestAvailablePorts(ctx context.Context, accelerateIPID uint, protocol string, preferredPort *int, count int) ([]int, error) {
	if count <= 0 {
		count = 5
	}

	start, end, err := a.portRangeForAccelerateIP(ctx, accelerateIPID)
	if err != nil {
		return nil, err
	}
	occupied, err := a.loadOccupiedPorts(ctx, a.deps.DB.WithContext(ctx), accelerateIPID, protocol)
	if err != nil {
		return nil, err
	}

	if preferredPort != nil {
		return suggestPortsByKeyword(strconv.Itoa(*preferredPort), start, end, occupied, count), nil
	}

	return suggestSequentialPorts(start, end, occupied, count), nil
}

func (a *PortAllocator) portRangeForAccelerateIP(ctx context.Context, accelerateIPID uint) (int, int, error) {
	var accelerateIP entity.AccelerateIP
	if err := a.deps.DB.WithContext(ctx).First(&accelerateIP, accelerateIPID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, 0, support.NotFound("加速 IP 不存在")
		}
		return 0, 0, err
	}
	return normalizeAccelerateIPPortRange(accelerateIP)
}

func normalizeAccelerateIPPortRange(accelerateIP entity.AccelerateIP) (int, int, error) {
	start := accelerateIP.PortRangeStart
	end := accelerateIP.PortRangeEnd
	if start == 0 {
		start = entity.DefaultAcceleratePortRangeStart
	}
	if end == 0 {
		end = entity.DefaultAcceleratePortRangeEnd
	}
	if start < 1 || end > 65535 || start > end {
		return 0, 0, support.BadRequest("加速 IP 端口范围配置无效", "")
	}
	return start, end, nil
}

func validateAccelerateIPExternalPort(accelerateIP entity.AccelerateIP, externalPort int) error {
	start, end, err := normalizeAccelerateIPPortRange(accelerateIP)
	if err != nil {
		return err
	}
	if externalPort < start || externalPort > end {
		return support.BadRequest(
			fmt.Sprintf("公网端口必须在加速 IP 端口范围 %d-%d 内", start, end),
			fmt.Sprintf("external_port=%d", externalPort),
		)
	}
	return nil
}

func (a *PortAllocator) loadOccupiedPorts(ctx context.Context, db *gorm.DB, accelerateIPID uint, protocol string) (map[int]struct{}, error) {
	type slot struct {
		ExternalPort int
		Protocol     string
	}

	var slots []slot
	if err := db.WithContext(ctx).
		Model(&entity.PortMapping{}).
		Where("accelerate_ip_id = ?", accelerateIPID).
		Where("status <> ?", entity.PortMappingDeleted).
		Find(&slots).Error; err != nil {
		return nil, err
	}

	result := make(map[int]struct{}, len(slots))
	for _, slot := range slots {
		if protocolConflict(slot.Protocol, protocol) {
			result[slot.ExternalPort] = struct{}{}
		}
	}
	return result, nil
}

func suggestPortsByKeyword(keyword string, start, end int, occupied map[int]struct{}, count int) []int {
	results := make([]int, 0, count)
	keyword = strings.TrimSpace(keyword)
	if keyword == "" || start > end || count <= 0 {
		return results
	}
	seen := make(map[int]struct{}, count)

	for port := start; port <= end && len(results) < count; port++ {
		if strings.Contains(strconv.Itoa(port), keyword) {
			appendPortSuggestion(&results, seen, occupied, port, start, end, count)
		}
	}

	// When the user types a complete port number, keep the exact match first,
	// then provide deterministic fallbacks after it for concurrent claims.
	preferred, err := strconv.Atoi(keyword)
	if err == nil && len(keyword) >= 5 && preferred >= start && preferred <= end {
		for port := preferred + 1; port <= end && len(results) < count; port++ {
			appendPortSuggestion(&results, seen, occupied, port, start, end, count)
		}
	}

	return results
}

func suggestSequentialPorts(start, end int, occupied map[int]struct{}, count int) []int {
	if start > end || count <= 0 {
		return nil
	}
	results := make([]int, 0, count)
	seen := make(map[int]struct{}, count)
	for port := start; port <= end && len(results) < count; port++ {
		appendPortSuggestion(&results, seen, occupied, port, start, end, count)
	}
	return results
}

func appendPortSuggestion(results *[]int, seen map[int]struct{}, occupied map[int]struct{}, port, start, end, count int) {
	if len(*results) >= count || port < start || port > end {
		return
	}
	if _, ok := seen[port]; ok {
		return
	}
	seen[port] = struct{}{}
	if _, used := occupied[port]; used {
		return
	}
	*results = append(*results, port)
}

func protocolConflict(existing, requested string) bool {
	if existing == requested {
		return true
	}
	return existing == entity.ProtocolTCPUDP || requested == entity.ProtocolTCPUDP
}

func isUniqueError(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "unique") || strings.Contains(text, "constraint failed")
}

func validatePortSuggestions(ports []int) error {
	if len(ports) == 0 {
		return support.Conflict("端口被占用且没有找到可用推荐端口", "")
	}
	return nil
}

func (a *PortAllocator) SuggestPortsFromQuery(ctx context.Context, req dto.SuggestPortsQuery) ([]int, error) {
	return a.SuggestAvailablePorts(ctx, req.AccelerateIPID, req.Protocol, req.PreferredExternalPort, req.Count)
}
