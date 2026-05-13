package ikuai

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type CreateRemotePortMappingReq struct {
	LineField    string
	Protocol     string
	ExternalPort int
	TargetIP     string
	TargetPort   int
	Enabled      bool
	Comment      string
}

type UpdateRemotePortMappingReq = CreateRemotePortMappingReq

type RemotePortMapping struct {
	RuleID          string
	LineField       string
	Protocol        string
	DisplayProtocol string
	ExternalPort    int
	TargetIP        string
	TargetPort      int
	Enabled         bool
	Comment         string
	RawExternalPort string
	RawTargetPort   string
	LanAddrInt      *int
}

type loginRequest struct {
	Username string `json:"username"`
	Passwd   string `json:"passwd"`
	Pass     string `json:"pass"`
}

type callRequest[T any] struct {
	FuncName string `json:"func_name"`
	Action   string `json:"action"`
	Param    T      `json:"param"`
}

type webUserShowParam struct {
	Type string `json:"TYPE"`
}

type listParam struct {
	Type    string `json:"TYPE"`
	Limit   string `json:"limit"`
	OrderBy string `json:"ORDER_BY"`
	Order   string `json:"ORDER"`
}

type dnatUpsertParam struct {
	ID         string `json:"id,omitempty"`
	Comment    string `json:"comment"`
	Enabled    string `json:"enabled"`
	Interface  string `json:"interface"`
	LanAddr    string `json:"lan_addr"`
	LanAddrInt *int   `json:"lan_addr_int,omitempty"`
	LanPort    string `json:"lan_port"`
	Protocol   string `json:"protocol"`
	WanPort    string `json:"wan_port"`
}

type deleteParam struct {
	ID string `json:"id"`
}

type responseEnvelope struct {
	HTTPStatus int             `json:"-"`
	Code       *int            `json:"code"`
	Message    string          `json:"message"`
	Results    *responseData   `json:"results"`
	RowID      json.RawMessage `json:"rowid"`
	Result     *int            `json:"Result"`
	ErrMsg     string          `json:"ErrMsg"`
	Data       *responseData   `json:"Data"`
}

type responseData struct {
	Total int             `json:"total"`
	Data  json.RawMessage `json:"data"`
}

type dnatRule struct {
	ID         flexibleString `json:"id"`
	Enabled    string         `json:"enabled"`
	Interface  string         `json:"interface"`
	LanAddr    string         `json:"lan_addr"`
	LanAddrInt *int           `json:"lan_addr_int"`
	LanPort    string         `json:"lan_port"`
	Protocol   string         `json:"protocol"`
	WanPort    string         `json:"wan_port"`
	Comment    string         `json:"comment"`
}

func (e *responseEnvelope) ErrorOrNil() error {
	if e == nil {
		return nil
	}
	if e.IsAuthExpired() {
		return ErrAuthExpired
	}
	if e.Code != nil && *e.Code != 0 {
		return errors.New(strings.TrimSpace(e.Message))
	}
	if e.Result != nil && !isSuccessfulResult(*e.Result) {
		return errors.New(strings.TrimSpace(e.ErrMsg))
	}
	if e.HTTPStatus >= 400 {
		if msg := e.errorMessage(); msg != "" {
			return errors.New(msg)
		}
		return fmt.Errorf("ikuai request failed with status %d", e.HTTPStatus)
	}
	return nil
}

func isSuccessfulResult(code int) bool {
	switch code {
	case 10000, 30000:
		return true
	default:
		return false
	}
}

func (e *responseEnvelope) IsAuthExpired() bool {
	if e == nil {
		return false
	}
	msg := strings.ToLower(strings.TrimSpace(e.errorMessage()))
	if e.HTTPStatus == 401 {
		return true
	}
	if e.Result != nil && *e.Result == 10014 {
		return true
	}
	return strings.Contains(msg, "not logged") ||
		strings.Contains(msg, "login") ||
		strings.Contains(msg, "token") ||
		strings.Contains(msg, "cookie") ||
		strings.Contains(msg, "sess")
}

func (e *responseEnvelope) errorMessage() string {
	if e.Message != "" {
		return e.Message
	}
	return e.ErrMsg
}

func (e *responseEnvelope) DataPayload() json.RawMessage {
	if e.Results != nil && len(e.Results.Data) > 0 {
		return e.Results.Data
	}
	if e.Data != nil && len(e.Data.Data) > 0 {
		return e.Data.Data
	}
	return nil
}

func (e *responseEnvelope) RowIDString() string {
	if e == nil || len(e.RowID) == 0 {
		return ""
	}
	var asString string
	if err := json.Unmarshal(e.RowID, &asString); err == nil {
		return asString
	}
	var asInt int
	if err := json.Unmarshal(e.RowID, &asInt); err == nil {
		return strconv.Itoa(asInt)
	}
	return ""
}

func (r dnatRule) toRemote() RemotePortMapping {
	externalPort, rawExternalPort := parsePortField(r.WanPort)
	targetPort, rawTargetPort := parsePortField(r.LanPort)
	return RemotePortMapping{
		RuleID:          r.ID.String(),
		LineField:       r.Interface,
		Protocol:        fromRemoteProtocol(r.Protocol),
		DisplayProtocol: displayProtocol(fromRemoteProtocol(r.Protocol)),
		ExternalPort:    externalPort,
		TargetIP:        r.LanAddr,
		TargetPort:      targetPort,
		Enabled:         strings.EqualFold(r.Enabled, "yes"),
		Comment:         r.Comment,
		RawExternalPort: rawExternalPort,
		RawTargetPort:   rawTargetPort,
		LanAddrInt:      r.LanAddrInt,
	}
}

func parsePortField(value string) (int, string) {
	raw := strings.TrimSpace(value)
	first := raw
	if idx := strings.Index(first, ","); idx >= 0 {
		first = first[:idx]
	}
	port, _ := strconv.Atoi(strings.TrimSpace(first))
	return port, raw
}

type flexibleString string

func (s *flexibleString) UnmarshalJSON(data []byte) error {
	var asString string
	if err := json.Unmarshal(data, &asString); err == nil {
		*s = flexibleString(asString)
		return nil
	}

	var asInt int
	if err := json.Unmarshal(data, &asInt); err == nil {
		*s = flexibleString(strconv.Itoa(asInt))
		return nil
	}

	return fmt.Errorf("unsupported flexible string: %s", string(data))
}

func (s flexibleString) String() string {
	return string(s)
}
