package cstorage

import (
	"fmt"
	"net/http"
	"net/url"
)

// LimitType tells whether a quota is limited.
type LimitType string

const (
	LimitLimited   LimitType = "limited"
	LimitUnlimited LimitType = "unlimited"
)

// LimitSource is the level a computed limit comes from.
type LimitSource string

const (
	SourceAccount LimitSource = "account"
	SourceCos     LimitSource = "cos"
	SourceGlobal  LimitSource = "global"
)

// QuotaStatus is the state of an account relative to its limit. Only
// StatusUnderQuota has been observed; other values may be returned.
type QuotaStatus string

const StatusUnderQuota QuotaStatus = "UNDERQUOTA"

// Modules known to use storage, keys of AccountQuota.Modules.
const (
	ModuleMailbox = "mailbox"
	ModuleFiles   = "files"
	ModuleWSC     = "wsc"
)

// Limit is the quota set on an account or a COS. Build it with Limited or
// Unlimited.
//
// Unlike zimbraMailQuota, where 0 means unlimited, a Carbonio limit is a
// number of bytes greater than 0, and Unlimited is a distinct type.
type Limit struct {
	Type LimitType `json:"type"`
	// Value is the limit in bytes, only for LimitLimited.
	Value int64 `json:"value,omitempty"`
}

// Limited returns a limit of the given number of bytes, which must be
// greater than 0.
func Limited(bytes int64) Limit {
	return Limit{Type: LimitLimited, Value: bytes}
}

// Unlimited returns a limit without maximum.
func Unlimited() Limit {
	return Limit{Type: LimitUnlimited}
}

func (l Limit) validate() error {
	switch {
	case l.Type == LimitLimited && l.Value <= 0:
		return fmt.Errorf("%w: limited quota of %d bytes, must be greater than 0", ErrInvalidLimit, l.Value)
	case l.Type == LimitUnlimited && l.Value != 0:
		return fmt.Errorf("%w: unlimited quota with a value", ErrInvalidLimit)
	case l.Type != LimitLimited && l.Type != LimitUnlimited:
		return fmt.Errorf("%w: unknown type %q", ErrInvalidLimit, l.Type)
	}

	return nil
}

// ComputedLimit is the limit in force, and the level it comes from.
type ComputedLimit struct {
	Source LimitSource `json:"source"`
	Type   LimitType   `json:"type"`
	// Value is the limit in bytes, only for LimitLimited.
	Value int64 `json:"value,omitempty"`
}

// Usage is the storage used, in bytes.
type Usage struct {
	Used int64 `json:"used"`
}

// AccountQuota is the quota and usage of an account.
type AccountQuota struct {
	// Modules is the usage per module (ModuleMailbox, ModuleFiles…).
	Modules map[string]Usage `json:"modules"`
	Total   AccountTotal     `json:"total"`
}

// AccountTotal is the total usage of an account and its limit.
type AccountTotal struct {
	ComputedLimit ComputedLimit `json:"computedLimit"`
	Status        QuotaStatus   `json:"status"`
	Used          int64         `json:"used"`
}

// CosQuota is the quota of a class of service.
type CosQuota struct {
	ComputedLimit ComputedLimit `json:"computedLimit"`
}

// limitRequest is the body of the PUT calls.
type limitRequest struct {
	Limit Limit `json:"limit"`
}

const (
	kindAccounts = "accounts"
	kindCos      = "cos"
)

// GetAccountQuota returns the quota and usage of the account id (zimbraId).
// An account that does not exist gives an *Error with status 401.
func (c *Client) GetAccountQuota(id string) (*AccountQuota, error) {
	var resp AccountQuota
	if err := c.get(kindAccounts, id, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// SetAccountQuota sets the limit of the account id (zimbraId). The service
// does not check that the account exists.
func (c *Client) SetAccountQuota(id string, limit Limit) error {
	return c.set(kindAccounts, id, limit)
}

// ResetAccountQuota removes the limit of the account id (zimbraId), which
// then inherits the limit of its COS.
func (c *Client) ResetAccountQuota(id string) error {
	return c.reset(kindAccounts, id)
}

// GetCosQuota returns the quota of the class of service id (zimbraId). The
// service does not check that the COS exists: an unknown id gives the global
// limit.
func (c *Client) GetCosQuota(id string) (*CosQuota, error) {
	var resp CosQuota
	if err := c.get(kindCos, id, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// SetCosQuota sets the limit of the class of service id (zimbraId). The
// service does not check that the COS exists.
func (c *Client) SetCosQuota(id string, limit Limit) error {
	return c.set(kindCos, id, limit)
}

// ResetCosQuota removes the limit of the class of service id (zimbraId),
// which then inherits the global limit.
func (c *Client) ResetCosQuota(id string) error {
	return c.reset(kindCos, id)
}

func (c *Client) get(kind string, id string, response any) error {
	if id == "" {
		return ErrEmptyID
	}

	return c.invoke(http.MethodGet, "/"+kind+"/"+url.PathEscape(id), nil, response)
}

func (c *Client) set(kind string, id string, limit Limit) error {
	if id == "" {
		return ErrEmptyID
	}

	if err := limit.validate(); err != nil {
		return err
	}

	return c.invoke(http.MethodPut, "/config/"+kind+"/"+url.PathEscape(id), limitRequest{Limit: limit}, nil)
}

func (c *Client) reset(kind string, id string) error {
	if id == "" {
		return ErrEmptyID
	}

	return c.invoke(http.MethodDelete, "/config/"+kind+"/"+url.PathEscape(id), nil, nil)
}
