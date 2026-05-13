package xiaoheiadmin

import (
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
	BaseURL   string
	APIKey    string
	Timeout   time.Duration
	UserAgent string
}

type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

type VPS struct {
	ID                   int64
	UserID               int64
	GoodsTypeID          int64
	AutomationInstanceID string
	Name                 string
	LineID               int64
	Status               string
	AdminStatus          string
	AccessInfo           map[string]any
}

type GoodsType struct {
	ID                   int64
	Code                 string
	Name                 string
	Active               bool
	SortOrder            int
	AutomationCategory   string
	AutomationPluginID   string
	AutomationInstanceID string
}

type LightboatPluginConfig struct {
	BaseURL    string `json:"base_url"`
	APIKey     string `json:"api_key"`
	TimeoutSec int    `json:"timeout_sec"`
	Retry      int    `json:"retry"`
	DryRun     bool   `json:"dry_run"`
}

type listVPSResponse struct {
	Items []json.RawMessage `json:"items"`
	Total int               `json:"total"`
}

type listGoodsTypesResponse struct {
	Items []json.RawMessage `json:"items"`
}

func NewClient(cfg Config) (*Client, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	apiKey := strings.TrimSpace(cfg.APIKey)
	if baseURL == "" {
		return nil, errors.New("xiaohei admin base url is required")
	}
	if apiKey == "" {
		return nil, errors.New("xiaohei admin api key is required")
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		http: &http.Client{
			Timeout: cfg.Timeout,
		},
	}, nil
}

func (c *Client) Test(ctx context.Context) (int, error) {
	items, _, err := c.ListVPS(ctx, 1, 0)
	if err != nil {
		return 0, err
	}
	return len(items), nil
}

func (c *Client) ListAllVPS(ctx context.Context, pageSize int) ([]VPS, error) {
	if pageSize <= 0 {
		pageSize = 200
	}

	offset := 0
	out := make([]VPS, 0, pageSize)
	for {
		items, total, err := c.ListVPS(ctx, pageSize, offset)
		if err != nil {
			return nil, err
		}
		out = append(out, items...)
		offset += len(items)
		if len(items) == 0 || offset >= total {
			break
		}
	}
	return out, nil
}

func (c *Client) ListVPS(ctx context.Context, limit, offset int) ([]VPS, int, error) {
	query := url.Values{}
	query.Set("limit", strconv.Itoa(limit))
	query.Set("offset", strconv.Itoa(offset))

	var payload listVPSResponse
	if err := c.get(ctx, "/admin/api/v1/vps", query, &payload); err != nil {
		return nil, 0, err
	}

	items := make([]VPS, 0, len(payload.Items))
	for _, raw := range payload.Items {
		item, err := parseVPS(raw)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, payload.Total, nil
}

func (c *Client) ListGoodsTypes(ctx context.Context) ([]GoodsType, error) {
	var payload listGoodsTypesResponse
	if err := c.get(ctx, "/admin/api/v1/goods-types", nil, &payload); err != nil {
		return nil, err
	}

	items := make([]GoodsType, 0, len(payload.Items))
	for _, raw := range payload.Items {
		item, err := parseGoodsType(raw)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (c *Client) GetPluginInstanceConfig(ctx context.Context, category, pluginID, instanceID string) (LightboatPluginConfig, error) {
	var payload struct {
		ConfigJSON string `json:"config_json"`
	}
	path := fmt.Sprintf(
		"/admin/api/v1/plugins/%s/%s/%s/config",
		url.PathEscape(strings.TrimSpace(category)),
		url.PathEscape(strings.TrimSpace(pluginID)),
		url.PathEscape(strings.TrimSpace(instanceID)),
	)
	if err := c.get(ctx, path, nil, &payload); err != nil {
		return LightboatPluginConfig{}, err
	}
	return ParseLightboatConfig(payload.ConfigJSON)
}

func ParseLightboatConfig(raw string) (LightboatPluginConfig, error) {
	var cfg LightboatPluginConfig
	if strings.TrimSpace(raw) == "" {
		return cfg, nil
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return cfg, err
	}
	cfg.BaseURL = strings.TrimSpace(cfg.BaseURL)
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	return cfg, nil
}

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	endpoint := c.baseURL + path
	if query != nil && len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	return c.do(req, out)
}

func (c *Client) do(req *http.Request, out any) error {
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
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
		var apiErr struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &apiErr) == nil && strings.TrimSpace(apiErr.Error) != "" {
			return fmt.Errorf("xiaohei admin api error: %s", apiErr.Error)
		}
		return fmt.Errorf("xiaohei admin api error: status %d", resp.StatusCode)
	}
	if out == nil || len(body) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return err
	}
	return nil
}

func parseVPS(raw json.RawMessage) (VPS, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return VPS{}, err
	}

	return VPS{
		ID:                   readInt64(obj, "id", "ID"),
		UserID:               readInt64(obj, "user_id", "UserID"),
		GoodsTypeID:          readInt64(obj, "goods_type_id", "GoodsTypeID"),
		AutomationInstanceID: readString(obj, "automation_instance_id", "AutomationInstanceID"),
		Name:                 readString(obj, "name", "Name"),
		LineID:               readInt64(obj, "line_id", "LineID"),
		Status:               readString(obj, "status", "Status"),
		AdminStatus:          readString(obj, "admin_status", "AdminStatus"),
		AccessInfo:           readMap(obj, "access_info", "AccessInfo"),
	}, nil
}

func parseGoodsType(raw json.RawMessage) (GoodsType, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return GoodsType{}, err
	}

	return GoodsType{
		ID:                   readInt64(obj, "id", "ID"),
		Code:                 readString(obj, "code", "Code"),
		Name:                 readString(obj, "name", "Name"),
		Active:               readBool(obj, "active", "Active"),
		SortOrder:            int(readInt64(obj, "sort_order", "SortOrder")),
		AutomationCategory:   readString(obj, "automation_category", "AutomationCategory"),
		AutomationPluginID:   readString(obj, "automation_plugin_id", "AutomationPluginID"),
		AutomationInstanceID: readString(obj, "automation_instance_id", "AutomationInstanceID"),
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

func readBool(obj map[string]json.RawMessage, keys ...string) bool {
	for _, key := range keys {
		raw, ok := obj[key]
		if !ok {
			continue
		}
		var asBool bool
		if err := json.Unmarshal(raw, &asBool); err == nil {
			return asBool
		}
		var asInt int
		if err := json.Unmarshal(raw, &asInt); err == nil {
			return asInt != 0
		}
		var asString string
		if err := json.Unmarshal(raw, &asString); err == nil {
			switch strings.ToLower(strings.TrimSpace(asString)) {
			case "true", "1", "yes", "enabled", "active":
				return true
			}
		}
	}
	return false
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
