package main

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// SPDX EXPRESSIONS & VALIDATION
// ═══════════════════════════════════════════════════════════════

var spdxExceptions = map[string]bool{
	"Classpath-exception-2.0": true, "GCC-exception-3.1": true, "LLVM-exception": true, "Autoconf-exception-3.0": true,
	"Font-exception-2.0": true, "OpenSSL-exception": true, "Linux-syscall-note": true, "Bison-exception-2.2": true,
	"Qt-GPL-exception-1.0": true, "WxWindows-exception-3.1": true, "GPL-3.0-linking-exception": true, "eCos-exception-2.0": true,
}

func validateID(id string) (spdxLicense, bool, string) {
	id = strings.TrimSpace(id)
	plus := strings.HasSuffix(id, "+")
	bare := strings.TrimSuffix(id, "+")
	if l, ok := spdxByID[bare]; ok {
		note := ""
		if plus {
			note = " (or later)"
		}
		return l, true, note
	}
	if l, ok := spdxByLowerID[strings.ToLower(bare)]; ok {
		return l, true, " (case-corrected to " + l.ID + ")"
	}
	return spdxLicense{}, false, ""
}

func detectSPDXTags(text string) []string {
	var out []string
	re := regexp.MustCompile(`SPDX-License-Identifier:\s*(.+)`)
	for _, ln := range strings.Split(text, "\n") {
		if m := re.FindStringSubmatch(ln); m != nil {
			expr := strings.TrimSpace(m[1])
			expr = strings.TrimRight(expr, "*/#>-\" \t")
			expr = strings.TrimSpace(expr)
			if expr != "" {
				out = append(out, expr)
			}
		}
	}
	return out
}

// exprToken is one identifier or operator in a parsed SPDX expression.
func parseExprIDs(expr string) (ids []string, ops []string) {
	norm := regexp.MustCompile(`\s+`).ReplaceAllString(expr, " ")
	norm = strings.ReplaceAll(strings.ReplaceAll(norm, "(", " ( "), ")", " ) ")
	for _, tok := range strings.Fields(norm) {
		switch strings.ToUpper(tok) {
		case "AND", "OR", "WITH":
			ops = append(ops, strings.ToUpper(tok))
		case "(", ")":
		default:
			ids = append(ids, tok)
		}
	}
	return
}

func runValidate(expr string) (*Report, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, errors.New("empty expression")
	}
	ids, ops := parseExprIDs(expr)
	r := newReport("SPDX Validation", expr)
	hasWith := false
	for _, o := range ops {
		if o == "WITH" {
			hasWith = true
		}
	}
	var rows [][]string
	allValid := true
	cats := map[licCategory]bool{}
	prevWith := false
	for _, id := range ids {
		isExc := spdxExceptions[id] || (prevWith)
		prevWith = false
		if isExc && spdxExceptions[id] {
			rows = append(rows, []string{id, color("exception", cCyan), "", "valid LicenseRef exception"})
			continue
		}
		l, ok, note := validateID(id)
		if !ok {
			allValid = false
			rows = append(rows, []string{id, color("INVALID", cRed+cBold), "", "not a known SPDX id"})
			r.AddFinding(Finding{ID: "LIC-INVALID", Severity: SevMedium, Title: "Unknown SPDX identifier: " + id, Subject: expr,
				Description: "Not in the SPDX license list; check spelling or use a LicenseRef-.", CWE: "CWE-710"})
			continue
		}
		cat := classify(l.ID)
		cats[cat] = true
		status := color("valid", cGreen)
		if l.Deprecated {
			status = color("deprecated", cOrange)
			r.AddFinding(Finding{ID: "LIC-DEPREC", Severity: SevLow, Title: "Deprecated SPDX id: " + l.ID, Subject: expr,
				Description: "SPDX marks this identifier deprecated; a current form is preferred.", Remediation: "Use the non-deprecated SPDX id."})
		}
		flags := ""
		if l.OSIApprove {
			flags += "OSI "
		}
		if l.FSFLibre {
			flags += "FSF"
		}
		rows = append(rows, []string{l.ID + note, status, color(catTitle[cat], catColor(cat)), strings.TrimSpace(flags)})
	}
	form := checkExpression(expr)
	switch {
	case form != nil:
		r.AddHL("Result", color("not a valid expression: "+form.Error(), cRed))
		r.AddFinding(Finding{ID: "LIC-SYNTAX", Severity: SevMedium, Title: "Not a valid SPDX expression", Subject: expr, Description: form.Error()})
		r.exitCode = 1
	case allValid:
		r.AddHL("Result", "valid SPDX expression")
	default:
		r.AddHL("Result", color("has invalid identifiers", cRed))
		r.exitCode = 1
	}
	r.Add("Identifiers", strconv.Itoa(len(ids)))
	if len(ops) > 0 {
		r.Add("Operators", strings.Join(ops, ", "))
	}
	if hasWith {
		r.Add("Note", "WITH introduces a license exception")
	}
	// dual-license conflict hint
	if cats[catStrongCopyle] && cats[catPermissive] {
		hasOR := false
		for _, o := range ops {
			if o == "OR" {
				hasOR = true
			}
		}
		if !hasOR {
			r.AddFinding(Finding{ID: "LIC-MIX", Severity: SevMedium, Title: "AND-combining copyleft with permissive licenses",
				Subject: expr, Description: "An AND of GPL with a permissive license still makes the combined work effectively GPL."})
		}
	}
	r.SetTable([]string{"Identifier", "Status", "Category", "Approvals"}, rows)
	return r, nil
}
