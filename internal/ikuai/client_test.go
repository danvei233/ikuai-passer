package ikuai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"ikuaipasser/internal/domain/entity"
)

type mockIKuai struct {
	t *testing.T

	mu sync.Mutex

	validSID      string
	loginCalls    int
	addCalls      int
	editCalls     int
	deleteCalls   int
	failLogin     bool
	failDelete    bool
	expireAddOnce bool
	failRelogin   bool
	returnedRowID string
	nextRuleID    int
	rules         map[string]dnatUpdateParam
	lastLogin     loginRequest
	lastAdd       dnatCreateParam
	lastEdit      dnatUpdateParam
	lastDelete    deleteParam
}

func newMockIKuai(t *testing.T) (*mockIKuai, *httptest.Server) {
	t.Helper()
	mock := &mockIKuai{
		t:          t,
		nextRuleID: 1,
		rules:      map[string]dnatUpdateParam{},
	}
	server := httptest.NewServer(http.HandlerFunc(mock.serveHTTP))
	return mock, server
}

func (m *mockIKuai) serveHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/Action/login":
		m.handleLogin(w, r)
	case "/Action/call":
		m.handleCall(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (m *mockIKuai) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		m.t.Fatalf("decode login request error = %v", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastLogin = req
	m.loginCalls++
	if m.failLogin || (m.failRelogin && m.loginCalls > 1) {
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10001, "ErrMsg": "login failed"})
		return
	}
	m.validSID = "sid-ok"
	http.SetCookie(w, &http.Cookie{Name: "sid", Value: m.validSID, Path: "/"})
	_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10000, "ErrMsg": ""})
}

func (m *mockIKuai) handleCall(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cookie, _ := r.Cookie("sid")
	if cookie == nil || cookie.Value != m.validSID {
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10014, "ErrMsg": "not logged"})
		return
	}

	var envelope struct {
		FuncName string          `json:"func_name"`
		Action   string          `json:"action"`
		Param    json.RawMessage `json:"param"`
	}
	if err := json.NewDecoder(r.Body).Decode(&envelope); err != nil {
		m.t.Fatalf("decode call request error = %v", err)
	}

	if envelope.FuncName == "webuser" && envelope.Action == "show" {
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10000, "ErrMsg": ""})
		return
	}

	if envelope.FuncName != "dnat" {
		m.t.Fatalf("unexpected func_name %q", envelope.FuncName)
	}

	switch envelope.Action {
	case "show":
		var data []map[string]any
		for id, rule := range m.rules {
			data = append(data, map[string]any{
				"id":           id,
				"enabled":      rule.Enabled,
				"interface":    rule.Interface,
				"lan_addr":     rule.LanAddr,
				"lan_port":     rule.LanPort,
				"protocol":     rule.Protocol,
				"wan_port":     rule.WanPort,
				"comment":      rule.Comment,
				"lan_addr_int": rule.LanAddrInt,
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"Result": 10000,
			"ErrMsg": "",
			"Data": map[string]any{
				"total": len(data),
				"data":  data,
			},
		})
	case "add":
		if m.expireAddOnce {
			m.expireAddOnce = false
			m.validSID = "expired"
			_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10014, "ErrMsg": "not logged"})
			return
		}
		var param dnatCreateParam
		if err := json.Unmarshal(envelope.Param, &param); err != nil {
			m.t.Fatalf("decode add param error = %v", err)
		}
		m.addCalls++
		m.lastAdd = param
		id := m.nextRuleID
		m.nextRuleID++
		m.rules[strconv.Itoa(id)] = dnatUpdateParam{
			ID:            strconv.Itoa(id),
			dnatRuleParam: param,
		}
		rowID := strconv.Itoa(id)
		if m.returnedRowID != "" {
			rowID = m.returnedRowID
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10000, "ErrMsg": "", "rowid": rowID})
	case "edit":
		var param dnatUpdateParam
		if err := json.Unmarshal(envelope.Param, &param); err != nil {
			m.t.Fatalf("decode edit param error = %v", err)
		}
		m.editCalls++
		m.lastEdit = param
		m.rules[param.ID] = param
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10000, "ErrMsg": ""})
	case "del":
		if m.failDelete {
			_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10002, "ErrMsg": "delete failed"})
			return
		}
		var param deleteParam
		if err := json.Unmarshal(envelope.Param, &param); err != nil {
			m.t.Fatalf("decode delete param error = %v", err)
		}
		m.deleteCalls++
		m.lastDelete = param
		delete(m.rules, param.ID)
		_ = json.NewEncoder(w).Encode(map[string]any{"Result": 10000, "ErrMsg": ""})
	default:
		m.t.Fatalf("unexpected action %q", envelope.Action)
	}
}

func newTestClient(t *testing.T, baseURL string) Client {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open gorm error = %v", err)
	}
	if err := db.AutoMigrate(&entity.IKuaiRouter{}); err != nil {
		t.Fatalf("migrate router error = %v", err)
	}

	router := entity.IKuaiRouter{
		Name:       "router",
		RouterType: entity.RouterTypeLevel1,
		BaseURL:    baseURL,
		Username:   "admin",
		Password:   "admin",
		Enabled:    true,
	}
	if err := db.Create(&router).Error; err != nil {
		t.Fatalf("seed router error = %v", err)
	}

	factory := NewFactory(db)
	client, err := factory.ClientFor(router)
	if err != nil {
		t.Fatalf("ClientFor() error = %v", err)
	}
	return client
}

func TestClientAutoLoginAndCreatePortMapping(t *testing.T) {
	t.Parallel()

	mock, server := newMockIKuai(t)
	defer server.Close()

	client := newTestClient(t, server.URL)
	remote, err := client.CreatePortMapping(context.Background(), CreateRemotePortMappingReq{
		LineField:    "wan1",
		Protocol:     entity.ProtocolTCP,
		ExternalPort: 30001,
		TargetIP:     "10.0.0.2",
		TargetPort:   22,
		Enabled:      true,
		Comment:      "ssh",
	})
	if err != nil {
		t.Fatalf("CreatePortMapping() error = %v", err)
	}

	mock.mu.Lock()
	defer mock.mu.Unlock()
	if mock.loginCalls != 1 {
		t.Fatalf("expected one login call, got %d", mock.loginCalls)
	}
	if mock.lastAdd.Interface != "wan1" || mock.lastAdd.LanAddr != "10.0.0.2" || mock.lastAdd.WanPort != "30001" {
		t.Fatalf("unexpected add payload: %+v", mock.lastAdd)
	}
	if remote.RuleID == "" {
		t.Fatal("expected remote rule id")
	}
}

func TestClientCreateIgnoresUnreliableResponseRowID(t *testing.T) {
	t.Parallel()

	mock, server := newMockIKuai(t)
	defer server.Close()
	mock.returnedRowID = "1"

	client := newTestClient(t, server.URL)
	for i, externalPort := range []int{30001, 30002} {
		remote, err := client.CreatePortMapping(context.Background(), CreateRemotePortMappingReq{
			LineField:    "wan1",
			Protocol:     entity.ProtocolTCP,
			ExternalPort: externalPort,
			TargetIP:     "10.0.0.2",
			TargetPort:   22,
			Enabled:      true,
		})
		if err != nil {
			t.Fatalf("CreatePortMapping() #%d error = %v", i+1, err)
		}
		wantRuleID := strconv.Itoa(i + 1)
		if remote.RuleID != wantRuleID {
			t.Fatalf("CreatePortMapping() #%d rule id = %q, want %q", i+1, remote.RuleID, wantRuleID)
		}
	}
}

func TestClientReloginAndRetryOnceOnExpiredCookie(t *testing.T) {
	t.Parallel()

	mock, server := newMockIKuai(t)
	defer server.Close()
	mock.expireAddOnce = true

	client := newTestClient(t, server.URL)
	if _, err := client.CreatePortMapping(context.Background(), CreateRemotePortMappingReq{
		LineField:    "wan1",
		Protocol:     entity.ProtocolTCP,
		ExternalPort: 30001,
		TargetIP:     "10.0.0.2",
		TargetPort:   22,
		Enabled:      true,
		Comment:      "ssh",
	}); err != nil {
		t.Fatalf("CreatePortMapping() error = %v", err)
	}

	mock.mu.Lock()
	defer mock.mu.Unlock()
	if mock.loginCalls != 2 {
		t.Fatalf("expected relogin, got %d login calls", mock.loginCalls)
	}
	if mock.addCalls != 1 {
		t.Fatalf("expected successful add call count to be 1, got %d", mock.addCalls)
	}
}

func TestClientReloginFailureReturnsError(t *testing.T) {
	t.Parallel()

	mock, server := newMockIKuai(t)
	defer server.Close()
	mock.expireAddOnce = true
	mock.failRelogin = true

	client := newTestClient(t, server.URL)
	_, err := client.CreatePortMapping(context.Background(), CreateRemotePortMappingReq{
		LineField:    "wan1",
		Protocol:     entity.ProtocolTCP,
		ExternalPort: 30001,
		TargetIP:     "10.0.0.2",
		TargetPort:   22,
		Enabled:      true,
		Comment:      "ssh",
	})
	if err == nil {
		t.Fatal("expected relogin failure")
	}
}

func TestClientUpdateAndDeletePortMapping(t *testing.T) {
	t.Parallel()

	mock, server := newMockIKuai(t)
	defer server.Close()

	client := newTestClient(t, server.URL)
	created, err := client.CreatePortMapping(context.Background(), CreateRemotePortMappingReq{
		LineField:    "wan1",
		Protocol:     entity.ProtocolTCP,
		ExternalPort: 30001,
		TargetIP:     "10.0.0.2",
		TargetPort:   22,
		Enabled:      true,
		Comment:      "ssh",
	})
	if err != nil {
		t.Fatalf("CreatePortMapping() error = %v", err)
	}

	if _, err := client.UpdatePortMapping(context.Background(), created.RuleID, UpdateRemotePortMappingReq{
		LineField:    "wan2",
		Protocol:     entity.ProtocolUDP,
		ExternalPort: 31001,
		TargetIP:     "10.0.0.3",
		TargetPort:   53,
		Enabled:      true,
		Comment:      "dns",
	}); err != nil {
		t.Fatalf("UpdatePortMapping() error = %v", err)
	}

	if err := client.DeletePortMapping(context.Background(), created.RuleID); err != nil {
		t.Fatalf("DeletePortMapping() error = %v", err)
	}

	mock.mu.Lock()
	defer mock.mu.Unlock()
	if mock.lastEdit.ID != created.RuleID || mock.lastEdit.Interface != "wan2" || mock.lastEdit.WanPort != "31001" {
		t.Fatalf("unexpected edit payload: %+v", mock.lastEdit)
	}
	if mock.lastDelete.ID != created.RuleID {
		t.Fatalf("unexpected delete payload: %+v", mock.lastDelete)
	}
}

func TestResponseEnvelopeTreats30000AsSuccess(t *testing.T) {
	t.Parallel()

	env := &responseEnvelope{
		Result: intPtr(30000),
		ErrMsg: "Success",
	}

	if err := env.ErrorOrNil(); err != nil {
		t.Fatalf("expected 30000 to be treated as success, got %v", err)
	}
}

func intPtr(value int) *int {
	return &value
}
