package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// TEXT IDENTIFICATION
// ═══════════════════════════════════════════════════════════════

type detectResult struct {
	ID         string
	Confidence float64
	Matched    int
	Total      int
}

func detectLicenseText(text string) []detectResult {
	lt := strings.ToLower(text)
	var out []detectResult
	gnu, _ := detectGNU(text)
	if gnu != "" {
		out = append(out, detectResult{gnu, 100, 1, 1})
	}
	for _, fp := range fingerprints {
		if gnu != "" && isGNU(fp.ID) {
			continue
		}
		matched := 0
		for _, p := range fp.Phrases {
			if strings.Contains(lt, strings.ToLower(p)) {
				matched++
			}
		}
		if matched == 0 {
			continue
		}
		out = append(out, detectResult{fp.ID, float64(matched) / float64(len(fp.Phrases)) * 100, matched, len(fp.Phrases)})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Confidence != out[j].Confidence {
			return out[i].Confidence > out[j].Confidence
		}
		return out[i].Matched > out[j].Matched
	})
	return out
}

var copyrightRe = regexp.MustCompile(`(?i)(copyright|\(c\)|©)\s*((?:\d{4}(?:\s*[-,]\s*\d{4})*)?[^\n]{0,80})`)

func extractCopyright(text string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range copyrightRe.FindAllString(text, 50) {
		c := strings.TrimSpace(regexp.MustCompile(`\s+`).ReplaceAllString(m, " "))
		if len(c) > 8 && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

func runIdentify(text, src string) *Report {
	r := newReport("Identify License", src)
	results := detectLicenseText(text)
	if len(results) == 0 {
		r.AddHL("Best match", "unknown — no fingerprint matched")
		if tags := detectSPDXTags(text); len(tags) > 0 {
			r.Add("SPDX tag found", strings.Join(tags, ", "))
		}
		r.Note("No known license text detected. It may be custom, modified or a fragment.")
		return r
	}
	best := results[0]
	cat := classify(best.ID)
	r.AddHL("Best match", fmt.Sprintf("%s  (%.0f%% confidence)", best.ID, best.Confidence))
	r.Add("Category", color(catTitle[cat], catColor(cat)))
	if l, ok := spdxByID[best.ID]; ok {
		r.Add("Name", l.Name)
	}
	var rows [][]string
	for i, d := range results {
		if i >= 8 {
			break
		}
		rows = append(rows, []string{d.ID, fmt.Sprintf("%.0f%%", d.Confidence), fmt.Sprintf("%d/%d phrases", d.Matched, d.Total)})
	}
	r.SetTable([]string{"License", "Confidence", "Match"}, rows)
	if cp := extractCopyright(text); len(cp) > 0 {
		r.Add("Copyright", trunc(cp[0], 80))
	}
	if sev := catSeverity(cat); sev != SevInfo {
		r.AddFinding(Finding{ID: "LIC-CAT", Severity: sev, Title: best.ID + " is " + catTitle[cat], Subject: src,
			Description: obligationsText(cat)})
	}
	return r
}
