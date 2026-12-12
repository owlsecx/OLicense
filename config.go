package main

import (
	"path/filepath"
	"strings"
)

const (
	appName    = "OLicense"
	appVersion = "1.0.0"
	appAuthor  = "khaled.s.haddad"
	appWebsite = "owlsec.org"
	appTagline = "License & SPDX Scanner"
	appModules = "Identify │ Scan │ Validate │ Expression │ Compatibility │ Notices"
	bannerWord = "OLICENSE"
)

type Config struct {
	Outbound   string   `json:"project_license"`
	Exclude    []string `json:"exclude_dirs"`
	MaxFiles   int      `json:"max_files"`
	SaveDir    string   `json:"save_dir"`
	Clipboard  bool     `json:"clipboard"`
	MaxHistory int      `json:"max_history"`
	UTC        bool     `json:"utc_timestamps"`
}

func defaultConfig() Config {
	return Config{Outbound: "MIT", Exclude: []string{".git", "node_modules", "vendor", "target", "dist", "build", ".venv"},
		MaxFiles: 200000, SaveDir: filepath.Join(homeDir, "Documents"), Clipboard: true, MaxHistory: 500}
}

func (c *Config) sanitize() {
	if len(c.Exclude) == 0 {
		c.Exclude = defaultConfig().Exclude
	}
	c.MaxFiles = max(1000, min(c.MaxFiles, 5000000))
	if c.Outbound == "" {
		c.Outbound = "MIT"
	}
}

func toolSettings() []setting {
	return []setting{
		{"Project (outbound) license", func() string { return CFG.Outbound }, func() {
			CFG.Outbound = strings.TrimSpace(askDefault("Project license (SPDX id)", CFG.Outbound))
		}},
		{"Exclude dirs", func() string { return strings.Join(CFG.Exclude, ", ") }, func() {
			s := askDefault("Exclude dirs", strings.Join(CFG.Exclude, ","))
			CFG.Exclude = nil
			for _, p := range strings.Split(s, ",") {
				if p = strings.TrimSpace(p); p != "" {
					CFG.Exclude = append(CFG.Exclude, p)
				}
			}
		}},
		{"Max files per scan", func() string { return groupDigits(int64(CFG.MaxFiles)) }, func() {
			CFG.MaxFiles = askInt("Max files per scan", CFG.MaxFiles, 1000, 5000000)
		}},
	}
}
