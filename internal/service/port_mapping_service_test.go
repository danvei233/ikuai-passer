package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"ikuaipasser/internal/domain/entity"
	"ikuaipasser/internal/httpapi/dto"
)

type serviceMockIKuai struct {
	t *testing.T

	mu         sync.Mutex
	validSID   string
	failAdd    bool
	failDelete bool
	nextRuleID int
	rules      map[string]map[string]any
}

func newServiceMockIKuai(t *testing.T) (*serviceMockIKuai, *httptest.Server) {
	t.Helper()
	mock := &serviceMockIKuai{
		t:          t,
		nextRuleID: 1,
		rules:      map[string]map[string]any{},
	}
	server := httptest.NewServer(http.HandlerFunc(mock.serveHTTP))
	return mock, server
}

func (m *serviceMockIKuai) serveHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/Action/login":
		m.validSID = "ok"
		http.SetCookie(w, &http.Cookie{Name: "sid", Value: m.validSID, Path: "/"})
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10000, "ErrMsg": ""})
	case "/Action/call":
		m.handleCall(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (m *serviceMockIKuai) handleCall(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie("sid")
	if cookie == nil || cookie.Value != m.validSID {
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10014, "ErrMsg": "not logged"})
		return
	}

	var payload struct {
		FuncName string          `json:"func_name"`
		Action   string          `json:"action"`
		Param    json.RawMessage `json:"param"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		m.t.Fatalf("decode payload error = %v", err)
	}

	if payload.FuncName == "webuser" {
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10000, "ErrMsg": ""})
		return
	}

	switch payload.Action {
	case "show":
		m.mu.Lock()
		data := make([]map[string]any, 0, len(m.rules))
		for id, rule := range m.rules {
			item := map[string]any{"id": id}
			for key, value := range rule {
				item[key] = value
			}
			data = append(data, item)
		}
		m.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"Result": 10000,
			"Data": map[string]any{
				"total": len(data),
				"data":  data,
			},
		})
	case "add":
		if m.failAdd {
			_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10005, "ErrMsg": "add failed"})
			return
		}
		var param map[string]any
		if err := json.Unmarshal(payload.Param, &param); err != nil {
			m.t.Fatalf("decode add param error = %v", err)
		}
		m.mu.Lock()
		id := strconv.Itoa(m.nextRuleID)
		m.nextRuleID++
		m.rules[id] = param
		m.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10000, "rowid": id})
	case "edit":
		var param map[string]any
		if err := json.Unmarshal(payload.Param, &param); err != nil {
			m.t.Fatalf("decode edit param error = %v", err)
		}
		id := param["id"].(string)
		m.mu.Lock()
		m.rules[id] = param
		m.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10000})
	case "del":
		if m.failDelete {
			_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10009, "ErrMsg": "delete failed"})
			return
		}
		var param struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(payload.Param, &param); err != nil {
			m.t.Fatalf("decode delete param error = %v", err)
		}
		m.mu.Lock()
		delete(m.rules, param.ID)
		m.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10000})
	}
}

func TestPortMappingCreateSuccessSavesRuleID(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	mock, server := newServiceMockIKuai(t)
	defer server.Close()

	graph := seedGraph(t, deps, entity.RouterTypeLevel2)
	graph.Router.BaseURL = server.URL
	if err := deps.DB.Save(&graph.Router).Error; err != nil {
		t.Fatalf("update router base url error = %v", err)
	}

	svc := NewPortMappingService(deps)
	preferred := 30001
	item, address, err := svc.Create(context.Background(), dto.CreatePortMappingReq{
		ServiceRecordID:       graph.Service.ID,
		AccelerateIPID:        graph.AccelerateIP.ID,
		Protocol:              entity.ProtocolTCP,
		PreferredExternalPort: &preferred,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if address != "speed.example.com:30001" {
		t.Fatalf("unexpected access address %q", address)
	}
	if item.IKuaiRuleID == nil || *item.IKuaiRuleID == "" {
		t.Fatal("expected ikuai rule id")
	}
	if item.Status != entity.PortMappingActive {
		t.Fatalf("expected active status, got %q", item.Status)
	}
	if item.TargetIP != graph.Instance.NatIP || item.TargetPort != graph.Service.InternalPort {
		t.Fatalf("unexpected target %s:%d", item.TargetIP, item.TargetPort)
	}

	mock.mu.Lock()
	defer mock.mu.Unlock()
	if len(mock.rules) != 1 {
		t.Fatalf("expected one remote rule, got %d", len(mock.rules))
	}
}

func TestPortMappingCreateFailureMarksFailed(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	mock, server := newServiceMockIKuai(t)
	defer server.Close()
	mock.failAdd = true

	graph := seedGraph(t, deps, entity.RouterTypeLevel1)
	graph.Router.BaseURL = server.URL
	if err := deps.DB.Save(&graph.Router).Error; err != nil {
		t.Fatalf("update router base url error = %v", err)
	}

	svc := NewPortMappingService(deps)
	preferred := 31001
	_, _, err := svc.Create(context.Background(), dto.CreatePortMappingReq{
		ServiceRecordID:       graph.Service.ID,
		AccelerateIPID:        graph.AccelerateIP.ID,
		Protocol:              entity.ProtocolTCP,
		PreferredExternalPort: &preferred,
	})
	if err == nil {
		t.Fatal("expected create failure")
	}

	var mapping entity.PortMapping
	if err := deps.DB.First(&mapping).Error; err != nil {
		t.Fatalf("load mapping error = %v", err)
	}
	if mapping.Status != entity.PortMappingFailed {
		t.Fatalf("expected failed status, got %q", mapping.Status)
	}
}

func TestPortMappingCreateRuleIDConflictRollsBackRemoteRule(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	mock, server := newServiceMockIKuai(t)
	defer server.Close()

	graph := seedGraph(t, deps, entity.RouterTypeLevel1)
	graph.Router.BaseURL = server.URL
	if err := deps.DB.Save(&graph.Router).Error; err != nil {
		t.Fatalf("update router base url error = %v", err)
	}

	existingRuleID := "1"
	existing := entity.PortMapping{
		ServiceRecordID:    graph.Service.ID,
		InstanceID:         graph.Instance.ID,
		NodeID:             graph.Node.ID,
		IKuaiRouterID:      graph.Router.ID,
		AccelerateIPID:     graph.AccelerateIP.ID,
		RouterTypeSnapshot: graph.Router.RouterType,
		Protocol:           entity.ProtocolTCP,
		ExternalPort:       36000,
		IKuaiRuleID:        &existingRuleID,
		Status:             entity.PortMappingActive,
	}
	if err := deps.DB.Create(&existing).Error; err != nil {
		t.Fatalf("seed existing mapping error = %v", err)
	}

	preferred := 36001
	svc := NewPortMappingService(deps)
	created, _, err := svc.Create(context.Background(), dto.CreatePortMappingReq{
		ServiceRecordID:       graph.Service.ID,
		AccelerateIPID:        graph.AccelerateIP.ID,
		Protocol:              entity.ProtocolTCP,
		PreferredExternalPort: &preferred,
	})
	if err == nil {
		t.Fatal("expected rule id conflict")
	}

	mock.mu.Lock()
	remoteRuleCount := len(mock.rules)
	mock.mu.Unlock()
	if remoteRuleCount != 0 {
		t.Fatalf("expected conflicting remote rule to be rolled back, got %d rules", remoteRuleCount)
	}

	var reloaded entity.PortMapping
	if err := deps.DB.First(&reloaded, created.ID).Error; err != nil {
		t.Fatalf("load failed mapping error = %v", err)
	}
	if reloaded.Status != entity.PortMappingFailed {
		t.Fatalf("expected failed status after rollback, got %q", reloaded.Status)
	}
}

func TestPortMappingDeleteFailureStoresLastError(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	mock, server := newServiceMockIKuai(t)
	defer server.Close()

	graph := seedGraph(t, deps, entity.RouterTypeLevel1)
	graph.Router.BaseURL = server.URL
	if err := deps.DB.Save(&graph.Router).Error; err != nil {
		t.Fatalf("update router base url error = %v", err)
	}

	svc := NewPortMappingService(deps)
	preferred := 32001
	created, _, err := svc.Create(context.Background(), dto.CreatePortMappingReq{
		ServiceRecordID:       graph.Service.ID,
		AccelerateIPID:        graph.AccelerateIP.ID,
		Protocol:              entity.ProtocolTCP,
		PreferredExternalPort: &preferred,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	mock.failDelete = true
	if err := svc.Delete(context.Background(), created.ID); err == nil {
		t.Fatal("expected delete failure")
	}

	reloaded, err := svc.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if reloaded.LastError == "" {
		t.Fatal("expected delete error to be stored")
	}
}

func TestPortMappingRebuildUpdatesStatus(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	_, server := newServiceMockIKuai(t)
	defer server.Close()

	graph := seedGraph(t, deps, entity.RouterTypeLevel2)
	graph.Router.BaseURL = server.URL
	if err := deps.DB.Save(&graph.Router).Error; err != nil {
		t.Fatalf("update router base url error = %v", err)
	}

	mapping := entity.PortMapping{
		ServiceRecordID:    graph.Service.ID,
		InstanceID:         graph.Instance.ID,
		NodeID:             graph.Node.ID,
		IKuaiRouterID:      graph.Router.ID,
		AccelerateIPID:     graph.AccelerateIP.ID,
		RouterTypeSnapshot: graph.Router.RouterType,
		Protocol:           entity.ProtocolTCP,
		ExternalPort:       33001,
		TargetIP:           graph.Instance.NatIP,
		TargetPort:         graph.Service.InternalPort,
		DisplayAddress:     graph.AccelerateIP.DisplayAddress,
		Status:             entity.PortMappingFailed,
	}
	if err := deps.DB.Create(&mapping).Error; err != nil {
		t.Fatalf("seed port mapping error = %v", err)
	}

	svc := NewPortMappingService(deps)
	if err := svc.RebuildOne(context.Background(), mapping.ID); err != nil {
		t.Fatalf("RebuildOne() error = %v", err)
	}

	reloaded, err := svc.Get(context.Background(), mapping.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if reloaded.Status != entity.PortMappingActive {
		t.Fatalf("expected active after rebuild, got %q", reloaded.Status)
	}
	if reloaded.IKuaiRuleID == nil || *reloaded.IKuaiRuleID == "" {
		t.Fatal("expected rebuild to set ikuai rule id")
	}
}

func TestPortMappingSyncMarksOutOfSync(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	mock, server := newServiceMockIKuai(t)
	defer server.Close()

	graph := seedGraph(t, deps, entity.RouterTypeLevel2)
	graph.Router.BaseURL = server.URL
	if err := deps.DB.Save(&graph.Router).Error; err != nil {
		t.Fatalf("update router base url error = %v", err)
	}

	svc := NewPortMappingService(deps)
	preferred := 34001
	created, _, err := svc.Create(context.Background(), dto.CreatePortMappingReq{
		ServiceRecordID:       graph.Service.ID,
		AccelerateIPID:        graph.AccelerateIP.ID,
		Protocol:              entity.ProtocolTCP,
		PreferredExternalPort: &preferred,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	mock.mu.Lock()
	mock.rules[*created.IKuaiRuleID]["lan_port"] = "2022"
	mock.mu.Unlock()

	if _, err := svc.Sync(context.Background(), dto.SyncPortMappingsReq{IKuaiRouterID: &graph.Router.ID}); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}

	reloaded, err := svc.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if reloaded.Status != entity.PortMappingOutOfSync {
		t.Fatalf("expected out_of_sync, got %q", reloaded.Status)
	}
}

func TestConcurrentCreateDoesNotClaimSamePort(t *testing.T) {
	t.Parallel()

	deps := newTestDeps(t)
	_, server := newServiceMockIKuai(t)
	defer server.Close()

	graph := seedGraph(t, deps, entity.RouterTypeLevel1)
	graph.Router.BaseURL = server.URL
	if err := deps.DB.Save(&graph.Router).Error; err != nil {
		t.Fatalf("update router base url error = %v", err)
	}

	svc := NewPortMappingService(deps)
	preferred := 35001

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := svc.Create(context.Background(), dto.CreatePortMappingReq{
				ServiceRecordID:       graph.Service.ID,
				AccelerateIPID:        graph.AccelerateIP.ID,
				Protocol:              entity.ProtocolTCP,
				PreferredExternalPort: &preferred,
			})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent Create() error = %v", err)
		}
	}

	var mappings []entity.PortMapping
	if err := deps.DB.Find(&mappings).Error; err != nil {
		t.Fatalf("load mappings error = %v", err)
	}
	if len(mappings) != 2 {
		t.Fatalf("expected 2 mappings, got %d", len(mappings))
	}
	if mappings[0].ExternalPort == mappings[1].ExternalPort {
		t.Fatalf("expected distinct external ports, got %d and %d", mappings[0].ExternalPort, mappings[1].ExternalPort)
	}
}
