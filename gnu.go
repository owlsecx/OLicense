package main

import (
	"regexp"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// GNU LICENSES: TITLE, VERSION AND "OR LATER"
// ═══════════════════════════════════════════════════════════════

// The GNU licenses quote each other, so single phrases cannot tell them apart.
// The title at the start of the text can.
var gnuTitles = []struct{ title, family string }{
	{"gnu affero general public license", "AGPL"},
	{"gnu lesser general public license", "LGPL"},
	{"gnu library general public license", "LGPL"},
	{"gnu free documentation license", "GFDL"},
	{"gnu general public license", "GPL"},
}

var (
	gnuVersionRe = regexp.MustCompile(`version (\d(?:\.\d)?)`)
	spaceRe      = regexp.MustCompile(`\s+`)
)

// detectGNU returns the SPDX id of a GNU license text or of a file header that
// names one, "" if the text does not start like that.
func detectGNU(text string) (id string, full bool) {
	t := strings.TrimSpace(spaceRe.ReplaceAllString(strings.ToLower(text), " "))
	head := t
	if len(head) > 1500 {
		head = head[:1500]
	}
	family, at := "", -1
	for _, g := range gnuTitles {
		if i := strings.Index(head, g.title); i >= 0 && (at < 0 || i < at) {
			family, at = g.family, i
		}
	}
	if family == "" {
		return "", false
	}
	// the text itself starts with its title; a header talks about "the terms of"
	full = at < 300 && len(t) > 5000
	m := gnuVersionRe.FindStringSubmatch(head[at:])
	if m == nil {
		m = gnuVersionRe.FindStringSubmatch(head)
	}
	if m == nil {
		return "", false
	}
	v := m[1]
	if !strings.Contains(v, ".") {
		v += ".0"
	}
	suffix := "-only"
	if !full && strings.Contains(head, "any later version") {
		suffix = "-or-later"
	}
	id = family + "-" + v + suffix
	if _, ok := spdxByID[id]; !ok {
		return "", false
	}
	return id, full
}

func isGNU(id string) bool {
	return strings.HasPrefix(id, "GPL-") || strings.HasPrefix(id, "LGPL-") || strings.HasPrefix(id, "AGPL-") || strings.HasPrefix(id, "GFDL-")
}
