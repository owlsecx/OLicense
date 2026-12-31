package main

import (
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// INDEX & CLASSIFICATION
// ═══════════════════════════════════════════════════════════════

var (
	spdxByID      = map[string]spdxLicense{}
	spdxByLowerID = map[string]spdxLicense{}
)

func init() {
	for _, l := range spdxLicenses {
		spdxByID[l.ID] = l
		spdxByLowerID[strings.ToLower(l.ID)] = l
	}
}

var catTitle = map[licCategory]string{
	catPublicDomain: "public domain", catPermissive: "permissive", catWeakCopyleft: "weak copyleft",
	catStrongCopyle: "strong copyleft", catNetworkCopy: "network copyleft (AGPL/SSPL)",
	catProprietary: "proprietary / restricted", catUnknown: "unknown",
}

func catColor(c licCategory) string {
	switch c {
	case catPublicDomain, catPermissive:
		return cGreen
	case catWeakCopyleft:
		return cYellow
	case catStrongCopyle:
		return cOrange
	case catNetworkCopy, catProprietary:
		return cRed
	}
	return cDim
}

func classify(id string) licCategory {
	if c, ok := categoryByID[id]; ok {
		return c
	}
	up := strings.ToUpper(id)
	switch {
	case strings.HasPrefix(up, "AGPL"), strings.HasPrefix(up, "SSPL"), strings.HasPrefix(up, "OSL"), strings.HasPrefix(up, "EUPL"):
		return catNetworkCopy
	case strings.HasPrefix(up, "LGPL"), strings.HasPrefix(up, "MPL"), strings.HasPrefix(up, "EPL"),
		strings.HasPrefix(up, "CDDL"), strings.HasPrefix(up, "MS-RL"):
		return catWeakCopyleft
	case strings.HasPrefix(up, "GPL"):
		return catStrongCopyle
	case strings.HasPrefix(up, "BSD"), strings.HasPrefix(up, "MIT"), strings.HasPrefix(up, "APACHE"),
		strings.HasPrefix(up, "ISC"), strings.HasPrefix(up, "ZLIB"), strings.HasPrefix(up, "X11"),
		strings.HasPrefix(up, "PYTHON"), strings.HasPrefix(up, "BSL"), strings.HasPrefix(up, "POSTGRESQL"):
		return catPermissive
	case strings.HasPrefix(up, "CC0"), id == "Unlicense", strings.HasPrefix(up, "0BSD"), strings.HasPrefix(up, "WTFPL"):
		return catPublicDomain
	case strings.HasPrefix(up, "CC-BY-NC"), strings.HasPrefix(up, "CC-BY-ND"), strings.HasPrefix(up, "BUSL"),
		strings.HasPrefix(up, "ELASTIC"), strings.HasPrefix(up, "COMMONS-CLAUSE"):
		return catProprietary
	}
	return catUnknown
}

func catSeverity(c licCategory) string {
	switch c {
	case catNetworkCopy, catProprietary:
		return SevHigh
	case catStrongCopyle:
		return SevMedium
	case catWeakCopyleft:
		return SevLow
	case catUnknown:
		return SevMedium
	}
	return SevInfo
}
