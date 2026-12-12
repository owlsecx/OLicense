package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// INTERACTIVE MODULES
// ═══════════════════════════════════════════════════════════════

var lastScan *scanResult

func moduleIdentify(ctx context.Context) {
	printHeader("Identify a License from its Text")
	section("Input")
	var text, src string
	if menuChoice([][2]string{{"1", "A license file"}, {"2", "Paste the text"}}, "Source") == "1" {
		p := askFile("License file")
		b, err := readCap(p, 1<<20)
		if !handleErr(err) {
			return
		}
		text, src = string(b), p
	} else {
		text, src = askMultiline("Paste the license text"), "pasted text"
	}
	finishReport(runIdentify(text, src))
}

func moduleScan(ctx context.Context) {
	printHeader("Scan a Source Tree")
	hintMsg("Finds SPDX tags, LICENSE files and manifest license fields; checks them against your project license.")
	section("Input")
	root := askDir("Project directory", ".")
	out := askDefault("Project (outbound) license", CFG.Outbound)
	CFG.Outbound = strings.TrimSpace(out)
	res, err := withSpinner("Scanning…", func() (*scanResult, error) { return scanTree(ctx, root) })
	if !handleErr(err) {
		return
	}
	lastScan = res
	finishReport(scanReport(res))
}

func moduleValidate(ctx context.Context) {
	printHeader("Validate an SPDX ID / Expression")
	hintMsg("e.g. MIT · Apache-2.0 · GPL-3.0-or-later · (MIT OR Apache-2.0) · GPL-2.0 WITH Classpath-exception-2.0")
	section("Input")
	r, err := runValidate(askRequired("SPDX expression"))
	if handleErr(err) {
		finishReport(r)
	}
}

func moduleCompat(ctx context.Context) {
	printHeader("License Compatibility Check")
	section("Input")
	inbound := askRequired("Inbound (dependency) license")
	outbound := askDefault("Outbound (project) license", CFG.Outbound)
	finishReport(runCompat(inbound, outbound))
}

func moduleMatrix(ctx context.Context) {
	printHeader("Compatibility Matrix")
	finishReport(compatMatrix())
}

func moduleObligations(ctx context.Context) {
	printHeader("License Obligations")
	section("By category")
	for _, c := range []licCategory{catPublicDomain, catPermissive, catWeakCopyleft, catStrongCopyle, catNetworkCopy, catProprietary} {
		fmt.Printf("  %s %s\n", color("◈ "+catTitle[c], catColor(c)+cBold), "")
		fmt.Println(color("     "+obligationsText(c), cDim))
	}
	section("Look up one license")
	id := ask("SPDX id (Enter to skip)")
	if id != "" {
		if l, ok, _ := validateID(id); ok {
			c := classify(l.ID)
			kv("License", l.ID+" — "+l.Name)
			kv("Category", catTitle[c])
			kv("Obligations", obligationsText(c))
		} else {
			errMsg("Unknown SPDX id.")
		}
	}
}

func moduleNotices(ctx context.Context) {
	printHeader("Generate NOTICES File")
	if lastScan == nil {
		warnMsg("Run a scan first (option 2).")
		return
	}
	text := generateNotices(lastScan)
	for _, l := range strings.Split(trunc(text, 1500), "\n") {
		fmt.Println(color("  │  ", cDim) + color(l, cWhite))
	}
	fmt.Println()
	saveToLocation([]byte(text), "THIRD_PARTY_NOTICES.txt")
	logResult("Generate Notices", lastScan.Root, strconv.Itoa(len(lastScan.Manifests))+" entries")
}

func moduleBrowse(ctx context.Context) {
	printHeader("Browse the SPDX License List")
	section("Filter")
	q := strings.ToLower(ask("Keyword (Enter = common licenses)"))
	var rows [][]string
	n := 0
	for _, l := range spdxLicenses {
		if q != "" && !strings.Contains(strings.ToLower(l.ID+" "+l.Name), q) {
			continue
		}
		if q == "" && !isCommon(l.ID) {
			continue
		}
		flags := ""
		if l.OSIApprove {
			flags += "OSI "
		}
		if l.FSFLibre {
			flags += "FSF "
		}
		if l.Deprecated {
			flags += "deprecated"
		}
		rows = append(rows, []string{l.ID, trunc(l.Name, 46), color(string(classify(l.ID)), catColor(classify(l.ID))), strings.TrimSpace(flags)})
		n++
		if n >= CFG.MaxHistory || n >= 400 {
			break
		}
	}
	r := newReport("SPDX License List", q)
	r.AddHL("Matches", strconv.Itoa(len(rows)))
	r.Add("Total in database", strconv.Itoa(len(spdxLicenses)))
	r.SetTable([]string{"SPDX ID", "Name", "Category", "Flags"}, rows)
	finishReport(r)
}

func isCommon(id string) bool {
	switch id {
	case "MIT", "Apache-2.0", "BSD-2-Clause", "BSD-3-Clause", "GPL-2.0-only", "GPL-3.0-only", "GPL-3.0-or-later",
		"LGPL-2.1-only", "LGPL-3.0-only", "AGPL-3.0-only", "MPL-2.0", "ISC", "Unlicense", "CC0-1.0", "CC-BY-4.0",
		"EPL-2.0", "BSL-1.0", "Zlib", "0BSD", "WTFPL", "Python-2.0", "Artistic-2.0":
		return true
	}
	return false
}

var menuItems []menuItem

func init() {
	menuItems = []menuItem{
		{"1", cGreen, "Identify License", "Recognise license text by fingerprint", moduleIdentify},
		{"2", cGreen, "Scan Source Tree", "SPDX tags, LICENSE files, manifests", moduleScan},
		{"3", cGreen, "Validate SPDX", "Check an id / expression", moduleValidate},
		{"4", cCyan, "Compatibility Check", "Inbound vs project license", moduleCompat},
		{"5", cCyan, "Compatibility Matrix", "Category-by-category grid", moduleMatrix},
		{"6", cCyan, "Obligations", "What each license requires", moduleObligations},
		{"7", cMagenta, "Generate NOTICES", "Third-party notices from a scan", moduleNotices},
		{"8", cMagenta, "Browse SPDX List", "Search 740 SPDX identifiers", moduleBrowse},
		{"S", cYellow, "Settings", "Project license, excludes, limits", moduleSettings},
		{"H", cYellow, "History", "View & search past operations", showHistory},
		{"?", cBlue, "Help", "Usage guide", showHelp},
		{"X", cRed, "Exit", "", nil},
	}
}

func toolHelp(h helpBox) {
	h.Hdr("WHAT IT DOES")
	h.Rows("Offline SPDX scanner: 740 identifiers, phrase fingerprints, and a",
		"license-compatibility model. Scans a repo for SPDX tags, LICENSE files",
		"and manifest license fields, then flags conflicts with YOUR project license.",
		"Not legal advice — a triage aid for engineers.")
	h.End()
	h.Hdr("CLI USAGE  (scripting)")
	h.Rows("OLicense --help",
		"OLicense --scan . --project MIT --json      (exit 3 on a conflict)",
		"OLicense --identify LICENSE                 (recognise a license file)",
		"OLicense --validate '(MIT OR Apache-2.0)'",
		"OLicense --compat GPL-3.0-only MIT          (inbound → outbound)",
		"OLicense --matrix                           OLicense --list bsd",
		"OLicense --scan . --notices NOTICES.txt")
	h.End()
}
