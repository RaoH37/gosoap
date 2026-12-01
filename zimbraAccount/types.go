package zimbraAccount

import (
	"encoding/json"
	"strings"
)

type InfoSection string

const (
	InfoSectionMbox     InfoSection = "mbox"
	InfoSectionPrefs    InfoSection = "prefs"
	InfoSectionAttrs    InfoSection = "attrs"
	InfoSectionZimlets  InfoSection = "zimlets"
	InfoSectionProps    InfoSection = "props"
	InfoSectionIdents   InfoSection = "idents"
	InfoSectionSigs     InfoSection = "sigs"
	InfoSectionDsrcs    InfoSection = "dsrcs"
	InfoSectionChildren InfoSection = "children"
)

type InfoSectionList []InfoSection

func (l InfoSectionList) String() string {
	if len(l) == 0 {
		return ""
	}
	s := make([]string, len(l))
	for i, v := range l {
		s[i] = string(v)
	}
	return strings.Join(s, ",")
}

func (l InfoSectionList) MarshalJSON() ([]byte, error) {
	return json.Marshal(l.String())
}

// AceGranteeType is the type of grantee of an account ACE.
type AceGranteeType string

const (
	AceGranteeUser           AceGranteeType = "usr"
	AceGranteeGroup          AceGranteeType = "grp"
	AceGranteeExternalGroup  AceGranteeType = "egp"
	AceGranteeAuthUsers      AceGranteeType = "all"
	AceGranteeDomain         AceGranteeType = "dom"
	AceGranteeExternalDomain AceGranteeType = "edom"
	AceGranteeGuest          AceGranteeType = "gst"
	AceGranteeKey            AceGranteeType = "key"
	AceGranteePublic         AceGranteeType = "pub"
	AceGranteeEmail          AceGranteeType = "email"
)

// MIME types of a signature content (ZimbraSignatureContent.ContentType).
const (
	SignatureContentText = "text/plain"
	SignatureContentHTML = "text/html"
)

// DistributionListOperation is the "op" of a DistributionListActionRequest.
type DistributionListOperation string

const (
	DistributionListAddOwners     DistributionListOperation = "addOwners"
	DistributionListRemoveOwners  DistributionListOperation = "removeOwners"
	DistributionListSetOwners     DistributionListOperation = "setOwners"
	DistributionListAddMembers    DistributionListOperation = "addMembers"
	DistributionListRemoveMembers DistributionListOperation = "removeMembers"
	DistributionListModify        DistributionListOperation = "modify"
	DistributionListRename        DistributionListOperation = "rename"
	DistributionListDelete        DistributionListOperation = "delete"
)
