package service

import (
	"context"
	"testing"

	"ikuaipasser/internal/domain/entity"
)

func TestSuggestPortsByKeywordMatchesLightboatStyle(t *testing.T) {
	t.Parallel()

	occupied := map[int]struct{}{
		21340: {},
	}

	got := suggestPortsByKeyword("2134", 10000, 59999, occupied, 5)
	want := []int{12134, 21341, 21342, 21343, 21344}

	if len(got) != len(want) {
		t.Fatalf("expected %d suggestions, got %d (%v)", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected suggestion[%d] = %d, got %d", i, want[i], got[i])
		}
	}
}

func TestSuggestPortsByKeywordSkipsOccupiedPorts(t *testing.T) {
	t.Parallel()

	occupied := map[int]struct{}{
		10005: {},
		10015: {},
	}

	got := suggestPortsByKeyword("5", 10000, 10060, occupied, 4)
	want := []int{10025, 10035, 10045, 10050}

	if len(got) != len(want) {
		t.Fatalf("expected keyword suggestions %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected keyword suggestion[%d] = %d, got %d", i, want[i], got[i])
		}
	}
}

func TestSuggestPortsByKeywordReturnsEmptyWhenNoMatch(t *testing.T) {
	t.Parallel()

	got := suggestPortsByKeyword("99999", 10000, 59999, nil, 5)
	if len(got) != 0 {
		t.Fatalf("expected no suggestions, got %v", got)
	}
}

func TestSuggestPortsByKeywordFallsBackAfterCompletePort(t *testing.T) {
	t.Parallel()

	got := suggestPortsByKeyword("35001", 20000, 60000, map[int]struct{}{35001: {}}, 4)
	want := []int{35002, 35003, 35004, 35005}

	if len(got) != len(want) {
		t.Fatalf("expected complete-port fallback suggestions %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected complete-port fallback suggestion[%d] = %d, got %d", i, want[i], got[i])
		}
	}
}

func TestPortAllocatorSuggestsSequentialWithoutConflicts(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	allocator := NewPortAllocator(deps)
	graph := seedGraph(t, deps, entity.RouterTypeLevel1)

	if err := deps.DB.Create(&entity.PortMapping{
		ServiceRecordID: graph.Service.ID,
		InstanceID:      graph.Instance.ID,
		NodeID:          graph.Node.ID,
		IKuaiRouterID:   graph.Router.ID,
		AccelerateIPID:  graph.AccelerateIP.ID,
		Protocol:        entity.ProtocolTCP,
		ExternalPort:    20000,
		Status:          entity.PortMappingActive,
	}).Error; err != nil {
		t.Fatalf("seed mapping error = %v", err)
	}

	got, err := allocator.SuggestAvailablePorts(context.Background(), graph.AccelerateIP.ID, entity.ProtocolTCP, nil, 5)
	if err != nil {
		t.Fatalf("SuggestAvailablePorts() error = %v", err)
	}
	want := []int{20001, 20002, 20003, 20004, 20005}
	if len(got) != len(want) {
		t.Fatalf("expected sequential suggestions %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected sequential suggestion[%d] = %d, got %d", i, want[i], got[i])
		}
	}
}

func TestPortAllocatorUsesAccelerateIPPortRange(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	allocator := NewPortAllocator(deps)
	graph := seedGraph(t, deps, entity.RouterTypeLevel1)

	if err := deps.DB.Model(&entity.AccelerateIP{}).
		Where("id = ?", graph.AccelerateIP.ID).
		Updates(map[string]interface{}{
			"port_range_start": 41000,
			"port_range_end":   41002,
		}).Error; err != nil {
		t.Fatalf("update accelerate ip range error = %v", err)
	}

	got, err := allocator.SuggestAvailablePorts(context.Background(), graph.AccelerateIP.ID, entity.ProtocolTCP, nil, 5)
	if err != nil {
		t.Fatalf("SuggestAvailablePorts() error = %v", err)
	}
	want := []int{41000, 41001, 41002}
	if len(got) != len(want) {
		t.Fatalf("expected ports in accelerate ip range %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected range suggestion[%d] = %d, got %d", i, want[i], got[i])
		}
	}
}

func TestPortAllocatorSearchesPreferredDigitsInsideAccelerateIPRange(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	allocator := NewPortAllocator(deps)
	graph := seedGraph(t, deps, entity.RouterTypeLevel1)

	if err := deps.DB.Model(&entity.AccelerateIP{}).
		Where("id = ?", graph.AccelerateIP.ID).
		Updates(map[string]interface{}{
			"port_range_start": 42000,
			"port_range_end":   42010,
		}).Error; err != nil {
		t.Fatalf("update accelerate ip range error = %v", err)
	}

	preferred := 3000
	got, err := allocator.SuggestAvailablePorts(context.Background(), graph.AccelerateIP.ID, entity.ProtocolTCP, &preferred, 5)
	if err != nil {
		t.Fatalf("SuggestAvailablePorts() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no digit-match suggestions inside range, got %v", got)
	}

	preferred = 4200
	got, err = allocator.SuggestAvailablePorts(context.Background(), graph.AccelerateIP.ID, entity.ProtocolTCP, &preferred, 5)
	if err != nil {
		t.Fatalf("SuggestAvailablePorts() error = %v", err)
	}
	want := []int{42000, 42001, 42002, 42003, 42004}
	if len(got) != len(want) {
		t.Fatalf("expected keyword range suggestions %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected keyword range suggestion[%d] = %d, got %d", i, want[i], got[i])
		}
	}
}

func TestResolveTarget(t *testing.T) {
	t.Parallel()

	hostMapped := 30222
	level1Node := &entity.Node{HostIP: "10.0.0.10"}
	level2Instance := &entity.Instance{NatIP: "172.16.0.8"}
	service := &entity.ServiceRecord{
		InternalPort:   22,
		HostMappedPort: &hostMapped,
	}

	ip, port, err := resolveTarget(entity.RouterTypeLevel1, level1Node, level2Instance, service)
	if err != nil {
		t.Fatalf("resolveTarget(level1) error = %v", err)
	}
	if ip != "10.0.0.10" || port != 30222 {
		t.Fatalf("unexpected level1 target %s:%d", ip, port)
	}

	ip, port, err = resolveTarget(entity.RouterTypeLevel2, level1Node, level2Instance, service)
	if err != nil {
		t.Fatalf("resolveTarget(level2) error = %v", err)
	}
	if ip != "172.16.0.8" || port != 22 {
		t.Fatalf("unexpected level2 target %s:%d", ip, port)
	}
}

func TestResolveTargetValidationErrors(t *testing.T) {
	t.Parallel()

	_, _, err := resolveTarget(entity.RouterTypeLevel2, &entity.Node{}, &entity.Instance{}, &entity.ServiceRecord{})
	if err == nil {
		t.Fatal("expected error for missing natip")
	}

	_, _, err = resolveTarget(entity.RouterTypeLevel1, &entity.Node{HostIP: "10.0.0.10"}, &entity.Instance{}, &entity.ServiceRecord{})
	if err == nil {
		t.Fatal("expected error for missing host mapped port")
	}
}
