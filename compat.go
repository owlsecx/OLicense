package main

import (
	"fmt"
)

// ═══════════════════════════════════════════════════════════════
// COMPATIBILITY
// ═══════════════════════════════════════════════════════════════

func compatible(inbound, outbound licCategory) (bool, string) {
	switch inbound {
	case catPublicDomain, catPermissive:
		return true, "permissive/public-domain inbound combines with any outbound license"
	case catWeakCopyleft:
		return true, "weak copyleft is compatible as long as the component stays under its own license (keep it a separate file/library)"
	case catStrongCopyle:
		if outbound == catStrongCopyle || outbound == catNetworkCopy {
			return true, "strong copyleft (GPL) inbound requires a (A)GPL outbound"
		}
		return false, "strong copyleft (GPL) inbound forces the whole work to be GPL — incompatible with a non-copyleft outbound"
	case catNetworkCopy:
		if outbound == catNetworkCopy {
			return true, "AGPL inbound requires an AGPL outbound"
		}
		return false, "network copyleft (AGPL/SSPL) inbound is incompatible with a non-AGPL outbound"
	case catProprietary:
		return false, "proprietary/restricted inbound generally cannot be redistributed under an open outbound"
	}
	return false, "unknown inbound license — manual legal review required"
}

func runCompat(inbound, outbound string) *Report {
	inCat := classify(inbound)
	outCat := classify(outbound)
	ok, why := compatibleIDs(inbound, outbound)
	r := newReport("License Compatibility", inbound+" → "+outbound)
	r.Add("Inbound", fmt.Sprintf("%s (%s)", inbound, catTitle[inCat]))
	r.Add("Outbound", fmt.Sprintf("%s (%s)", outbound, catTitle[outCat]))
	if inCat == catUnknown {
		r.AddHL("Compatible", color("UNKNOWN", cOrange))
		r.exitCode = 1
	} else if ok {
		r.AddHL("Compatible", "YES")
	} else {
		r.AddHL("Compatible", color("NO", cRed+cBold))
		r.AddFinding(Finding{ID: "LIC-INCOMPAT", Severity: catSeverity(inCat), Title: inbound + " is incompatible with a " + outbound + " project",
			Subject: inbound, Description: why, CWE: "CWE-1104", Remediation: "Replace the dependency, isolate it, or relicense the project."})
	}
	r.Add("Reason", why)
	return r
}

func compatMatrix() *Report {
	r := newReport("Compatibility Matrix", "")
	cats := []licCategory{catPublicDomain, catPermissive, catWeakCopyleft, catStrongCopyle, catNetworkCopy, catProprietary}
	hdr := []string{"inbound ↓ / outbound →"}
	for _, c := range cats {
		hdr = append(hdr, shortCat(c))
	}
	var rows [][]string
	for _, in := range cats {
		row := []string{shortCat(in)}
		for _, out := range cats {
			ok, _ := compatible(in, out)
			if ok {
				row = append(row, color("✔", cGreen))
			} else {
				row = append(row, color("✘", cRed))
			}
		}
		rows = append(rows, row)
	}
	r.SetTable(hdr, rows)
	r.Note("Rows = the license of a component you pull in; columns = your project's license. ✔ = you can ship it. Some pairs of a group exclude each other (Apache-2.0 and GPL-2.0-only): ask with two license ids.")
	return r
}

func shortCat(c licCategory) string {
	return map[licCategory]string{catPublicDomain: "public", catPermissive: "permiss", catWeakCopyleft: "weak-cl",
		catStrongCopyle: "GPL", catNetworkCopy: "AGPL", catProprietary: "propriet"}[c]
}

func obligationsText(c licCategory) string {
	switch c {
	case catPermissive:
		return "Keep the copyright notice and license text in distributions."
	case catWeakCopyleft:
		return "Share changes to the licensed files; the rest of your code can stay closed if kept separate."
	case catStrongCopyle:
		return "Distributing the combined work means releasing ALL of its source under the GPL."
	case catNetworkCopy:
		return "Even offering the software over a network triggers the duty to provide source (AGPL §13)."
	case catProprietary:
		return "Redistribution is restricted; read the specific terms before shipping."
	case catPublicDomain:
		return "No obligations; attribution is courteous but not required."
	}
	return "Unknown obligations — review the license text."
}
