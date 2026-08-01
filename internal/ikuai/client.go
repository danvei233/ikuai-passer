package ikuai

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"ikuaipasser/internal/domain/entity"
)

var ErrAuthExpired = errors.New("ikuai authentication expired")

type Client interface {
	Login(ctx context.Context) error
	EnsureLogin(ctx context.Context) error
	CheckLogin(ctx context.Context) error
	ListPortMappings(ctx context.Context) ([]RemotePortMapping, error)
	CreatePortMapping(ctx context.Context, req CreateRemotePortMappingReq) (*RemotePortMapping, error)
	UpdatePortMapping(ctx context.Context, ruleID string, req UpdateRemotePortMappingReq) (*RemotePortMapping, error)
	DeletePortMapping(ctx context.Context, ruleID string) error
}

type client struct {
	db         *gorm.DB
	httpClient *http.Client

	stateMu sync.RWMutex
	router  entity.IKuaiRouter

	loginMu            sync.Mutex
	lastSuccessfulAuth time.Time
}

func (f *Factory) ClientFor(router entity.IKuaiRouter) (Client, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.clients == nil {
		f.clients = make(map[uint]*client)
	}

	existing, ok := f.clients[router.ID]
	if ok {
		existing.setRouter(router)
		return existing, nil
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}

	c := &client{
		db: f.db,
		httpClient: &http.Client{
			Jar:     jar,
			Timeout: 15 * time.Second,
		},
		router: router,
	}
	f.clients[router.ID] = c
	return c, nil
}

func (c *client) setRouter(router entity.IKuaiRouter) {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	c.router = router
}

func (c *client) currentRouter() entity.IKuaiRouter {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.router
}

func (c *client) Login(ctx context.Context) error {
	return c.loginLocked(ctx, true)
}

func (c *client) EnsureLogin(ctx context.Context) error {
	c.stateMu.RLock()
	if time.Since(c.lastSuccessfulAuth) < 30*time.Second {
		c.stateMu.RUnlock()
		return nil
	}
	c.stateMu.RUnlock()

	if err := c.CheckLogin(ctx); err == nil {
		return nil
	} else if !errors.Is(err, ErrAuthExpired) {
		return err
	}

	return c.loginLocked(ctx, true)
}

func (c *client) CheckLogin(ctx context.Context) error {
	req := callRequest[webUserShowParam]{
		FuncName: "webuser",
		Action:   "show",
		Param:    webUserShowParam{Type: "mod_passwd"},
	}

	env, err := c.postJSON(ctx, "/Action/call", req)
	if err != nil {
		return err
	}
	if env.IsAuthExpired() {
		return ErrAuthExpired
	}
	if err := env.ErrorOrNil(); err != nil {
		return err
	}

	c.markAuthSuccess()
	return nil
}

func (c *client) ListPortMappings(ctx context.Context) ([]RemotePortMapping, error) {
	req := callRequest[listParam]{
		FuncName: "dnat",
		Action:   "show",
		Param: listParam{
			Type:    "total,data",
			Limit:   "0,1000",
			OrderBy: "",
			Order:   "",
		},
	}

	env, err := c.doAuthedCall(ctx, req)
	if err != nil {
		return nil, err
	}

	payload := env.DataPayload()
	if len(payload) == 0 {
		return []RemotePortMapping{}, nil
	}

	var rules []dnatRule
	if err := json.Unmarshal(payload, &rules); err != nil {
		return nil, err
	}

	items := make([]RemotePortMapping, 0, len(rules))
	for _, rule := range rules {
		items = append(items, rule.toRemote())
	}

	return items, nil
}

func (c *client) CreatePortMapping(ctx context.Context, req CreateRemotePortMappingReq) (*RemotePortMapping, error) {
	if _, err := c.doAuthedCall(ctx, callRequest[dnatCreateParam]{
		FuncName: "dnat",
		Action:   "add",
		Param: dnatCreateParam{
			Comment:   req.Comment,
			Enabled:   yesNo(req.Enabled),
			Interface: req.LineField,
			LanAddr:   req.TargetIP,
			LanPort:   strconv.Itoa(req.TargetPort),
			Protocol:  toRemoteProtocol(req.Protocol),
			WanPort:   strconv.Itoa(req.ExternalPort),
		},
	}); err != nil {
		return nil, err
	}

	// Some iKuai versions return the operation row number rather than the new
	// DNAT rule ID. Resolve the ID from the rule list using the full unique tuple.
	ruleID, err := c.findRuleID(ctx, req.LineField, req.TargetIP, req.TargetPort, req.ExternalPort, req.Protocol)
	if err != nil {
		return nil, err
	}

	return &RemotePortMapping{
		RuleID:          ruleID,
		LineField:       req.LineField,
		Protocol:        req.Protocol,
		ExternalPort:    req.ExternalPort,
		TargetIP:        req.TargetIP,
		TargetPort:      req.TargetPort,
		Enabled:         req.Enabled,
		Comment:         req.Comment,
		DisplayProtocol: displayProtocol(req.Protocol),
	}, nil
}

func (c *client) UpdatePortMapping(ctx context.Context, ruleID string, req UpdateRemotePortMappingReq) (*RemotePortMapping, error) {
	existing, err := c.getRuleByID(ctx, ruleID)
	if err != nil {
		return nil, err
	}

	param := dnatUpdateParam{
		ID: ruleID,
		dnatRuleParam: dnatRuleParam{
			Comment:    req.Comment,
			Enabled:    yesNo(req.Enabled),
			Interface:  req.LineField,
			LanAddr:    req.TargetIP,
			LanAddrInt: existing.LanAddrInt,
			LanPort:    strconv.Itoa(req.TargetPort),
			Protocol:   toRemoteProtocol(req.Protocol),
			WanPort:    strconv.Itoa(req.ExternalPort),
		},
	}

	if _, err := c.doAuthedCall(ctx, callRequest[dnatUpdateParam]{
		FuncName: "dnat",
		Action:   "edit",
		Param:    param,
	}); err != nil {
		return nil, err
	}

	return &RemotePortMapping{
		RuleID:          ruleID,
		LineField:       req.LineField,
		Protocol:        req.Protocol,
		ExternalPort:    req.ExternalPort,
		TargetIP:        req.TargetIP,
		TargetPort:      req.TargetPort,
		Enabled:         req.Enabled,
		Comment:         req.Comment,
		DisplayProtocol: displayProtocol(req.Protocol),
	}, nil
}

func (c *client) DeletePortMapping(ctx context.Context, ruleID string) error {
	_, err := c.doAuthedCall(ctx, callRequest[deleteParam]{
		FuncName: "dnat",
		Action:   "del",
		Param: deleteParam{
			ID: ruleID,
		},
	})
	return err
}

func (c *client) doAuthedCall(ctx context.Context, req interface{}) (*responseEnvelope, error) {
	if err := c.EnsureLogin(ctx); err != nil {
		return nil, err
	}

	env, err := c.postJSON(ctx, "/Action/call", req)
	if err != nil {
		return nil, err
	}
	if env.IsAuthExpired() || env.HTTPStatus == http.StatusUnauthorized {
		if err := c.loginLocked(ctx, true); err != nil {
			return nil, err
		}
		env, err = c.postJSON(ctx, "/Action/call", req)
		if err != nil {
			return nil, err
		}
	}
	if err := env.ErrorOrNil(); err != nil {
		return nil, err
	}

	c.markAuthSuccess()
	return env, nil
}

func (c *client) loginLocked(ctx context.Context, force bool) error {
	c.loginMu.Lock()
	defer c.loginMu.Unlock()

	if !force {
		c.stateMu.RLock()
		if time.Since(c.lastSuccessfulAuth) < 30*time.Second {
			c.stateMu.RUnlock()
			return nil
		}
		c.stateMu.RUnlock()
	}

	router := c.currentRouter()
	req := loginRequest{
		Username: router.Username,
		Passwd:   md5String(router.Password),
		Pass:     base64.StdEncoding.EncodeToString([]byte("salt_11" + router.Password)),
	}

	env, err := c.postJSON(ctx, "/Action/login", req)
	if err != nil {
		c.updateRouterLoginStatus(nil, err.Error())
		return err
	}
	if err := env.ErrorOrNil(); err != nil {
		c.updateRouterLoginStatus(nil, err.Error())
		return err
	}

	now := time.Now()
	c.stateMu.Lock()
	c.lastSuccessfulAuth = now
	c.stateMu.Unlock()
	c.updateRouterLoginStatus(&now, "")
	return nil
}

func (c *client) postJSON(ctx context.Context, path string, body interface{}) (*responseEnvelope, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	router := c.currentRouter()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(router.BaseURL, "/")+path, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	env := &responseEnvelope{HTTPStatus: resp.StatusCode}
	if len(raw) == 0 {
		return env, nil
	}
	if err := json.Unmarshal(raw, env); err != nil {
		return nil, err
	}
	return env, nil
}

func (c *client) findRuleID(ctx context.Context, lineField, targetIP string, targetPort, externalPort int, protocol string) (string, error) {
	items, err := c.ListPortMappings(ctx)
	if err != nil {
		return "", err
	}

	for _, item := range items {
		if item.LineField == lineField &&
			item.TargetIP == targetIP &&
			item.TargetPort == targetPort &&
			item.ExternalPort == externalPort &&
			item.Protocol == protocol {
			return item.RuleID, nil
		}
	}

	return "", errors.New("ikuai rule created but rule id was not returned")
}

func (c *client) getRuleByID(ctx context.Context, ruleID string) (*dnatRule, error) {
	items, err := c.ListPortMappings(ctx)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.RuleID == ruleID {
			lanAddrInt := item.LanAddrInt
			return &dnatRule{
				ID:         flexibleString(item.RuleID),
				Interface:  item.LineField,
				LanAddr:    item.TargetIP,
				LanAddrInt: lanAddrInt,
				LanPort:    item.RawTargetPort,
				WanPort:    item.RawExternalPort,
				Protocol:   toRemoteProtocol(item.Protocol),
				Comment:    item.Comment,
				Enabled:    yesNo(item.Enabled),
			}, nil
		}
	}
	return nil, errors.New("ikuai rule not found")
}

func (c *client) updateRouterLoginStatus(lastLoginAt *time.Time, lastLoginError string) {
	_ = c.db.Model(&entity.IKuaiRouter{}).
		Where("id = ?", c.currentRouter().ID).
		Updates(map[string]interface{}{
			"last_login_at":    lastLoginAt,
			"last_login_error": lastLoginError,
		}).Error
}

func (c *client) markAuthSuccess() {
	c.stateMu.Lock()
	c.lastSuccessfulAuth = time.Now()
	c.stateMu.Unlock()
}

func md5String(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}

func toRemoteProtocol(value string) string {
	if value == entity.ProtocolTCPUDP {
		return "tcp+udp"
	}
	return value
}

func fromRemoteProtocol(value string) string {
	switch strings.ToLower(value) {
	case "tcp+udp":
		return entity.ProtocolTCPUDP
	case "tcp":
		return entity.ProtocolTCP
	case "udp":
		return entity.ProtocolUDP
	default:
		return value
	}
}

func displayProtocol(value string) string {
	switch value {
	case entity.ProtocolTCPUDP:
		return "tcp/udp"
	default:
		return value
	}
}
