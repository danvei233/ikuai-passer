package xiaoheiuser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	BaseURL string
	Timeout time.Duration
}

type Client struct {
	baseURL string
	http    *http.Client
}

type LoginResult struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
	User         User
}

type User struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	EmailMasked string `json:"email_masked"`
	PhoneMasked string `json:"phone_masked"`
	Role        string `json:"role"`
}

type VPS struct {
	ID                   int64
	Name                 string
	Status               string
	AdminStatus          string
	AutomationInstanceID string
	GoodsTypeID          int64
	LineID               int64
	AccessInfo           map[string]any
}

type PortMapping struct {
	ID       int64
	Name     string
	PortType string
	Sport    string
	Dport    string
	APIURL   string
	DIP      string
	System   int
}

func NewClient(cfg Config) (*Client, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		return nil, errors.New("xiaohei user base url is required")
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	return &Client{
		baseURL: baseURL,
		http: &http.Client{
			Timeout: cfg.Timeout,
		},
	}, nil
}

func (c *Client) Login(ctx context.Context, username, password string) (LoginResult, error) {
	payload := map[string]any{
		"username": username,
		"password": password,
	}

	var body struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		User         User   `json:"user"`
	}
	if err := c.postJSON(ctx, "/api/v1/auth/login", "", payload, &body); err != nil {
		return LoginResult{}, err
	}
	return LoginResult{
		AccessToken:  body.AccessToken,
		RefreshToken: body.RefreshToken,
		ExpiresIn:    body.ExpiresIn,
		User:         body.User,
	}, nil
}

func (c *Client) Me(ctx context.Context, accessToken string) (User, error) {
	var user User
	if err := c.get(ctx, "/api/v1/me", accessToken, nil, &user); err != nil {
		return User{}, err
	}
	return user, nil
}

func (c *Client) ListVPS(ctx context.Context, accessToken string) ([]VPS, error) {
	var payload struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := c.get(ctx, "/api/v1/vps", accessToken, nil, &payload); err != nil {
		return nil, err
	}

	items := make([]VPS, 0, len(payload.Items))
	for _, raw := range payload.Items {
		item, err := parseVPS(raw)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (c *Client) ListPortMappings(ctx context.Context, accessToken string, vpsID int64) ([]PortMapping, error) {
	path := fmt.Sprintf("/api/v1/vps/%d/ports", vpsID)
	var payload struct {
		Data []map[string]any `json:"data"`
	}
	if err := c.get(ctx, path, accessToken, nil, &payload); err != nil {
		return nil, err
	}

	items := make([]PortMapping, 0, len(payload.Data))
	for _, raw := range payload.Data {
		items = append(items, PortMapping{
			ID:       parseAnyInt64(raw["id"]),
			Name:     strings.TrimSpace(fmt.Sprintf("%v", raw["name"])),
			PortType: strings.TrimSpace(fmt.Sprintf("%v", raw["port_type"])),
			Sport:    strings.TrimSpace(fmt.Sprintf("%v", raw["sport"])),
			Dport:    strings.TrimSpace(fmt.Sprintf("%v", raw["dport"])),
			APIURL:   strings.TrimSpace(fmt.Sprintf("%v", raw["api_url"])),
			DIP:      strings.TrimSpace(fmt.Sprintf("%v", raw["dip"])),
			System:   int(parseAnyInt64(raw["sys"])),
		})
	}
	return items, nil
}

func (c *Client) get(ctx context.Context, path, accessToken string, query url.Values, out any) error {
	endpoint := c.baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	return c.do(req, accessToken, out)
}

func (c *Client) postJSON(ctx context.Context, path, accessToken string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.do(req, accessToken, out)
}

func (c *Client) do(req *http.Request, accessToken string, out any) error {
	if strings.TrimSpace(accessToken) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(accessToken))
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		var payload struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &payload) == nil && strings.TrimSpace(payload.Error) != "" {
			return fmt.Errorf("xiaohei user api error: %s", payload.Error)
		}
		return fmt.Errorf("xiaohei user api error: status %d", resp.StatusCode)
	}
	if out == nil || len(body) == 0 {
		return nil
	}
	return json.Unmarshal(body, out)
}

func parseVPS(raw json.RawMessage) (VPS, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return VPS{}, err
	}

	return VPS{
		ID:                   readInt64(obj, "id", "ID"),
		Name:                 readString(obj, "name", "Name"),
		Status:               readString(obj, "status", "Status"),
		AdminStatus:          readString(obj, "admin_status", "AdminStatus"),
		AutomationInstanceID: readString(obj, "automation_instance_id", "AutomationInstanceID"),
		GoodsTypeID:          readInt64(obj, "goods_type_id", "GoodsTypeID"),
		LineID:               readInt64(obj, "line_id", "LineID"),
		AccessInfo:           readMap(obj, "access_info", "AccessInfo"),
	}, nil
}

func readString(obj map[string]json.RawMessage, keys ...string) string {
	for _, key := range keys {
		raw, ok := obj[key]
		if !ok {
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err == nil {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func readInt64(obj map[string]json.RawMessage, keys ...string) int64 {
	for _, key := range keys {
		raw, ok := obj[key]
		if !ok {
			continue
		}
		var asInt int64
		if err := json.Unmarshal(raw, &asInt); err == nil {
			return asInt
		}
		var asFloat float64
		if err := json.Unmarshal(raw, &asFloat); err == nil {
			return int64(asFloat)
		}
		var asString string
		if err := json.Unmarshal(raw, &asString); err == nil {
			if parsed, err := strconv.ParseInt(strings.TrimSpace(asString), 10, 64); err == nil {
				return parsed
			}
		}
	}
	return 0
}

func readMap(obj map[string]json.RawMessage, keys ...string) map[string]any {
	for _, key := range keys {
		raw, ok := obj[key]
		if !ok || len(raw) == 0 || string(raw) == "null" {
			continue
		}
		var value map[string]any
		if err := json.Unmarshal(raw, &value); err == nil {
			return value
		}
	}
	return nil
}

func parseAnyInt64(value any) int64 {
	switch v := value.(type) {
	case int:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return n
	default:
		return 0
	}
}
