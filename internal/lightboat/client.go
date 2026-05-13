package lightboat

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
	BaseURL string
	APIKey  string
	Timeout time.Duration
}

type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

type HostInfo struct {
	HostID        int64
	UserID        int64
	AreaID        int64
	AreaName      string
	LineName      string
	LineID        int64
	NodeName      string
	NodeID        int64
	HostName      string
	CPU           int
	MemoryGB      int
	DiskGB        int
	Bandwidth     int
	IP            string
	LocalIP       string
	RemoteIP      string
	OSName        string
	State         int
	IsNAT         bool
	PortNum       int
	PanelPassword string
	VNCPassword   string
	OSPassword    string
}

type PortMapping struct {
	ID       int64
	HostID   int64
	HostName string
	Name     string
	PortType string
	Sport    string
	Dport    string
	APIURL   string
	DIP      string
	System   int
}

func NewClient(cfg Config) (*Client, error) {
	baseURL := normalizeBaseURL(cfg.BaseURL)
	apiKey := strings.TrimSpace(cfg.APIKey)
	if baseURL == "" {
		return nil, errors.New("lightboat base url is required")
	}
	if apiKey == "" {
		return nil, errors.New("lightboat api key is required")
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

func (c *Client) GetHostInfo(ctx context.Context, hostID int64) (HostInfo, error) {
	form := url.Values{}
	form.Set("host_id", strconv.FormatInt(hostID, 10))
	form.Set("hostid", strconv.FormatInt(hostID, 10))

	var payload struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err := c.postForm(ctx, "/hostinfo", form, &payload); err != nil {
		return HostInfo{}, err
	}
	if payload.Code != 1 {
		return HostInfo{}, fmt.Errorf("lightboat hostinfo error: %s", payload.Msg)
	}

	var raw struct {
		ID            int64  `json:"id"`
		UserID        int64  `json:"user_id"`
		AreaID        int64  `json:"area_id"`
		AreaName      string `json:"area_name"`
		LineName      string `json:"line_name"`
		LineID        int64  `json:"line_id"`
		NodeName      string `json:"node_name"`
		NodeID        int64  `json:"node_id"`
		HostName      string `json:"host_name"`
		CPU           int    `json:"cpu"`
		Memory        int    `json:"memory"`
		HardDisks     int    `json:"hard_disks"`
		Bandwidth     int    `json:"bandwidth"`
		IP            string `json:"ip"`
		LocalIP       string `json:"local_ip"`
		RemoteIP      string `json:"remote_ip"`
		OSName        string `json:"os_name"`
		State         int    `json:"state"`
		IsNAT         int    `json:"is_nat"`
		PortNum       int    `json:"port_num"`
		PanelPassword string `json:"panel_password"`
		VNCPassword   string `json:"vnc_password"`
		OSPassword    string `json:"os_password"`
	}
	if err := json.Unmarshal(payload.Data, &raw); err != nil {
		return HostInfo{}, err
	}

	return HostInfo{
		HostID:        raw.ID,
		UserID:        raw.UserID,
		AreaID:        raw.AreaID,
		AreaName:      raw.AreaName,
		LineName:      raw.LineName,
		LineID:        raw.LineID,
		NodeName:      raw.NodeName,
		NodeID:        raw.NodeID,
		HostName:      raw.HostName,
		CPU:           raw.CPU,
		MemoryGB:      raw.Memory,
		DiskGB:        raw.HardDisks,
		Bandwidth:     raw.Bandwidth,
		IP:            raw.IP,
		LocalIP:       raw.LocalIP,
		RemoteIP:      raw.RemoteIP,
		OSName:        raw.OSName,
		State:         raw.State,
		IsNAT:         raw.IsNAT == 1,
		PortNum:       raw.PortNum,
		PanelPassword: raw.PanelPassword,
		VNCPassword:   raw.VNCPassword,
		OSPassword:    raw.OSPassword,
	}, nil
}

func (c *Client) ListPortMappings(ctx context.Context, hostID int64) ([]PortMapping, error) {
	query := url.Values{}
	query.Set("host_id", strconv.FormatInt(hostID, 10))
	query.Set("hostid", strconv.FormatInt(hostID, 10))

	var payload struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err := c.get(ctx, "/nat_acl_list", query, &payload); err != nil {
		return nil, err
	}
	if payload.Code != 1 {
		return nil, fmt.Errorf("lightboat nat_acl_list error: %s", payload.Msg)
	}

	var items []struct {
		ID       int64  `json:"id"`
		HostID   int64  `json:"host_id"`
		HostName string `json:"host_name"`
		Name     string `json:"name"`
		PortType string `json:"port_type"`
		Sport    string `json:"sport"`
		Dport    string `json:"dport"`
		APIURL   string `json:"api_url"`
		DIP      string `json:"dip"`
		System   int    `json:"sys"`
	}
	if err := json.Unmarshal(payload.Data, &items); err != nil {
		return nil, err
	}

	out := make([]PortMapping, 0, len(items))
	for _, item := range items {
		out = append(out, PortMapping{
			ID:       item.ID,
			HostID:   item.HostID,
			HostName: item.HostName,
			Name:     item.Name,
			PortType: item.PortType,
			Sport:    item.Sport,
			Dport:    item.Dport,
			APIURL:   item.APIURL,
			DIP:      item.DIP,
			System:   item.System,
		})
	}
	return out, nil
}

func (c *Client) FindPortCandidates(ctx context.Context, hostID int64, keywords string) ([]int64, error) {
	query := url.Values{}
	query.Set("host_id", strconv.FormatInt(hostID, 10))
	query.Set("hostid", strconv.FormatInt(hostID, 10))
	if strings.TrimSpace(keywords) != "" {
		query.Set("keywords", strings.TrimSpace(keywords))
	}

	var payload struct {
		Code    int     `json:"code"`
		Msg     string  `json:"msg"`
		Content []int64 `json:"content"`
		Type    string  `json:"type"`
	}
	if err := c.get(ctx, "/findport", query, &payload); err != nil {
		return nil, err
	}
	if payload.Code != 0 {
		msg := strings.TrimSpace(payload.Msg)
		if msg == "" {
			msg = "findport failed"
		}
		return nil, fmt.Errorf("lightboat findport error: %s", msg)
	}
	return payload.Content, nil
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

func (c *Client) postForm(ctx context.Context, path string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return c.do(req, out)
}

func (c *Client) do(req *http.Request, out any) error {
	req.Header.Set("apikey", c.apiKey)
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
		return fmt.Errorf("lightboat api error: status %d: %s", resp.StatusCode, summarizeErrorBody(body))
	}
	if out == nil || len(body) == 0 {
		return nil
	}
	return json.Unmarshal(body, out)
}

func summarizeErrorBody(body []byte) string {
	var payload struct {
		Message string `json:"message"`
		Error   string `json:"error"`
		Msg     string `json:"msg"`
	}
	if json.Unmarshal(body, &payload) == nil {
		for _, value := range []string{payload.Message, payload.Error, payload.Msg} {
			if text := strings.TrimSpace(value); text != "" {
				return text
			}
		}
	}
	text := strings.TrimSpace(string(body))
	if len(text) > 160 {
		return text[:160]
	}
	if text == "" {
		return "empty response"
	}
	return text
}

func normalizeBaseURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return strings.TrimRight(trimmed, "/")
	}
	if parsed.Path == "" || parsed.Path == "/" {
		parsed.Path = "/index.php/api/cloud"
	}
	return strings.TrimRight(parsed.String(), "/")
}
