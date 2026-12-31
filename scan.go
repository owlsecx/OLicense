package main

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// TREE SCAN
// ═══════════════════════════════════════════════════════════════

type manifestLicense struct {
	File, Package, License string
}

type scanResult struct {
	Root      string
	Files     int
	TagHits   map[string]int // SPDX id → count
	LicFiles  []string       // LICENSE files and their detected id
	Manifests []manifestLicense
}

var licenseFileRe = regexp.MustCompile(`(?i)^(licen[cs]e|copying|unlicense|notice)(\.[a-z]+)?$`)

func excludedDir(name string) bool {
	for _, e := range CFG.Exclude {
		if name == e {
			return true
		}
	}
	return false
}

func scanTree(ctx context.Context, root string) (*scanResult, error) {
	res := &scanResult{Root: root, TagHits: map[string]int{}}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != root && (excludedDir(d.Name()) || strings.HasPrefix(d.Name(), ".")) {
				return fs.SkipDir
			}
			return nil
		}
		res.Files++
		if res.Files > CFG.MaxFiles {
			return filepath.SkipAll
		}
		base := d.Name()
		lb := strings.ToLower(base)
		// LICENSE files
		if licenseFileRe.MatchString(base) {
			if data, err := readCap(path, 1<<20); err == nil {
				id := "unknown"
				if dr := detectLicenseText(string(data)); len(dr) > 0 {
					id = fmt.Sprintf("%s (%.0f%%)", dr[0].ID, dr[0].Confidence)
				}
				res.LicFiles = append(res.LicFiles, filepathRel(root, path)+" → "+id)
			}
			return nil
		}
		// manifests
		if isManifest(lb) {
			if data, err := readCap(path, 1<<20); err == nil {
				res.Manifests = append(res.Manifests, extractManifest(filepathRel(root, path), lb, data)...)
			}
		}
		// source SPDX tags (skip big/binary files)
		if info, err := d.Info(); err == nil && info.Size() < 512<<10 && isSource(lb) {
			if data, err := readCap(path, 512<<10); err == nil {
				for _, tag := range detectSPDXTags(string(data)) {
					res.TagHits[tag]++
				}
			}
		}
		return nil
	})
	return res, err
}

func readCap(path string, n int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, n))
}

func filepathRel(root, path string) string {
	if r, err := filepath.Rel(root, path); err == nil {
		return r
	}
	return path
}

func isManifest(b string) bool {
	switch b {
	case "package.json", "cargo.toml", "pyproject.toml", "composer.json", "pom.xml", "setup.cfg", "setup.py", "go.mod":
		return true
	}
	return strings.HasSuffix(b, ".gemspec")
}

var sourceExt = map[string]bool{".go": true, ".c": true, ".h": true, ".cpp": true, ".cc": true, ".py": true, ".js": true,
	".ts": true, ".rs": true, ".java": true, ".rb": true, ".php": true, ".sh": true, ".pl": true, ".kt": true,
	".swift": true, ".cs": true, ".scala": true, ".m": true, ".mm": true, ".txt": true, ".md": true}

func isSource(b string) bool { return sourceExt[filepath.Ext(b)] }

// ── manifest license fields ─────────────────────────────────────

func jsonField(text, key string) string {
	re := regexp.MustCompile(`"` + key + `"\s*:\s*"([^"]*)"`)
	if m := re.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

func tomlField(text, key string) string {
	re := regexp.MustCompile(`(?m)^\s*` + key + `\s*=\s*"([^"]*)"`)
	if m := re.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

func extractManifest(rel, base string, data []byte) []manifestLicense {
	txt := string(data)
	var out []manifestLicense
	add := func(lic, pkg string) {
		if lic != "" {
			out = append(out, manifestLicense{File: rel, Package: pkg, License: lic})
		}
	}
	switch {
	case base == "package.json" || base == "composer.json":
		add(jsonField(txt, "license"), jsonField(txt, "name"))
	case base == "cargo.toml" || base == "pyproject.toml":
		lic := tomlField(txt, "license")
		if m := regexp.MustCompile(`(?m)^\s*license\s*=\s*\{\s*text\s*=\s*"([^"\n]+)"`).FindStringSubmatch(txt); lic == "" && m != nil {
			lic = m[1]
		}
		add(lic, tomlField(txt, "name"))
	case base == "pom.xml":
		for _, m := range regexp.MustCompile(`(?s)<license>.*?<name>([^<]+)</name>`).FindAllStringSubmatch(txt, -1) {
			add(strings.TrimSpace(m[1]), "")
		}
	case strings.HasSuffix(base, ".gemspec"):
		re := regexp.MustCompile(`\.licenses?\s*=\s*(\[?["']([^"']+)["'])`)
		if m := re.FindStringSubmatch(txt); m != nil {
			add(m[2], "")
		}
	case base == "setup.cfg" || base == "setup.py":
		if m := regexp.MustCompile(`license\s*[=:]\s*["']([^"']+)["']`).FindStringSubmatch(txt); m != nil {
			add(m[1], "")
		}
	}
	return out
}

func scanReport(res *scanResult) *Report {
	r := newReport("License Scan", res.Root)
	r.Add("Files scanned", groupDigits(int64(res.Files)))
	r.Add("LICENSE files", strconv.Itoa(len(res.LicFiles)))
	r.Add("Manifests with a license", strconv.Itoa(len(res.Manifests)))
	// roll up every license id seen
	catCount := map[licCategory]int{}
	licSeen := map[string]int{}
	note := func(expr string) {
		for _, id := range func() []string { ids, _ := parseExprIDs(expr); return ids }() {
			licSeen[id]++
			catCount[classify(id)]++
		}
	}
	for tag, n := range res.TagHits {
		for i := 0; i < n; i++ {
			note(tag)
		}
	}
	for _, m := range res.Manifests {
		note(m.License)
	}
	for _, lf := range res.LicFiles {
		if i := strings.Index(lf, "→ "); i >= 0 {
			id := strings.Fields(lf[i+4:])
			if len(id) > 0 {
				note(id[0])
			}
		}
	}
	// outbound compatibility check
	outCat := classify(CFG.Outbound)
	r.AddHL("Project license", CFG.Outbound+" ("+catTitle[outCat]+")")
	conflicts := map[string]bool{}
	for id := range licSeen {
		if id == "" || id == "unknown" {
			continue
		}
		inCat := classify(id)
		if ok, why := compatibleIDs(id, CFG.Outbound); !ok {
			conflicts[id] = true
			r.AddFinding(Finding{ID: "LIC-CONFLICT", Severity: catSeverity(inCat), Title: id + " conflicts with the project's " + CFG.Outbound + " license",
				Subject: id, Description: why, CWE: "CWE-1104", ATTCK: nil,
				Remediation: "Remove/replace the component, isolate it, or change the project license."})
		}
	}
	// strongest categories present
	for _, c := range []licCategory{catNetworkCopy, catStrongCopyle, catProprietary} {
		if catCount[c] > 0 && !hasConflictCat(conflicts, c) {
			r.AddFinding(Finding{ID: "LIC-OBLIG", Severity: SevLow, Title: fmt.Sprintf("%d %s license(s) present — obligations apply", catCount[c], catTitle[c]),
				Subject: string(c), Description: obligationsText(c)})
		}
	}
	// tables
	var lrows [][]string
	type lc struct {
		id string
		n  int
	}
	var list []lc
	for id, n := range licSeen {
		list = append(list, lc{id, n})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].n > list[j].n })
	for _, x := range list {
		cat := classify(x.id)
		flag := ""
		if conflicts[x.id] {
			flag = color(" ✘ conflict", cRed+cBold)
		}
		lrows = append(lrows, []string{x.id + flag, strconv.Itoa(x.n), color(catTitle[cat], catColor(cat))})
	}
	r.SetTable([]string{"License", "Occurrences", "Category"}, lrows)
	var body strings.Builder
	if len(res.LicFiles) > 0 {
		body.WriteString("LICENSE files:\n")
		for _, lf := range res.LicFiles {
			body.WriteString("  " + lf + "\n")
		}
	}
	if len(res.Manifests) > 0 {
		body.WriteString("\nManifest licenses:\n")
		for _, m := range res.Manifests {
			body.WriteString("  " + m.File + ": " + m.License + "\n")
		}
	}
	r.Body = body.String()
	if len(licSeen) == 0 {
		r.Note("No SPDX tags, LICENSE files or manifest license fields found.")
	}
	if len(conflicts) == 0 && len(r.Findings) == 0 {
		r.AddFinding(Finding{Severity: SevInfo, Title: "No license conflicts with " + CFG.Outbound, Subject: res.Root})
	}
	if res.Files > CFG.MaxFiles {
		r.Note(fmt.Sprintf("Scan stopped at the %s-file limit (Settings).", groupDigits(int64(CFG.MaxFiles))))
	}
	return r
}

func hasConflictCat(conflicts map[string]bool, c licCategory) bool {
	for id := range conflicts {
		if classify(id) == c {
			return true
		}
	}
	return false
}
