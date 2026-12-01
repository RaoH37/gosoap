package zimbraAdmin

import (
	"encoding/json"
	"strings"
)

type SearchType string

const (
	SearchTypeAccounts          SearchType = "accounts"
	SearchTypeDistributionLists SearchType = "distributionlists"
	SearchTypeAliases           SearchType = "aliases"
	SearchTypeResources         SearchType = "resources"
	SearchTypeDomains           SearchType = "domains"
	SearchTypeCoses             SearchType = "coses"
)

type SearchTypeList []SearchType

func (l SearchTypeList) String() string {
	if len(l) == 0 {
		return ""
	}
	s := make([]string, len(l))
	for i, v := range l {
		s[i] = string(v)
	}
	return strings.Join(s, ",")
}

func (l SearchTypeList) MarshalJSON() ([]byte, error) {
	return json.Marshal(l.String())
}

// CountObjectsType is the type of object counted by CountObjectsRequest.
type CountObjectsType string

const (
	CountObjectsUserAccount              CountObjectsType = "userAccount"
	CountObjectsAccount                  CountObjectsType = "account"
	CountObjectsAlias                    CountObjectsType = "alias"
	CountObjectsDistributionList         CountObjectsType = "dl"
	CountObjectsDomain                   CountObjectsType = "domain"
	CountObjectsCos                      CountObjectsType = "cos"
	CountObjectsServer                   CountObjectsType = "server"
	CountObjectsCalendarResource         CountObjectsType = "calresource"
	CountObjectsInternalUserAccount      CountObjectsType = "internalUserAccount"
	CountObjectsInternalArchivingAccount CountObjectsType = "internalArchivingAccount"
)

// CacheType is a cache flushed by FlushCacheRequest.
type CacheType string

const (
	CacheTypeAccount     CacheType = "account"
	CacheTypeCos         CacheType = "cos"
	CacheTypeDomain      CacheType = "domain"
	CacheTypeServer      CacheType = "server"
	CacheTypeConfig      CacheType = "config"
	CacheTypeGlobalGrant CacheType = "globalgrant"
	CacheTypeGroup       CacheType = "group"
	CacheTypeGalGroup    CacheType = "galgroup"
	CacheTypeACL         CacheType = "acl"
	CacheTypeZimlet      CacheType = "zimlet"
	CacheTypeSkin        CacheType = "skin"
	CacheTypeLocale      CacheType = "locale"
	CacheTypeUIStrings   CacheType = "uistrings"
	CacheTypeLicense     CacheType = "license"
	CacheTypeAll         CacheType = "all"
)

// CacheTypeList is sent as a comma-separated list.
type CacheTypeList []CacheType

func (l CacheTypeList) String() string {
	s := make([]string, len(l))
	for i, v := range l {
		s[i] = string(v)
	}

	return strings.Join(s, ",")
}

func (l CacheTypeList) MarshalJSON() ([]byte, error) {
	return json.Marshal(l.String())
}
