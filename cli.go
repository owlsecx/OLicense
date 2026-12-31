package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// CLI MODE
// ═══════════════════════════════════════════════════════════════

func cliUsage() {
	u := cliUsageWriter{}
	u.Title()
	u.P("Usage: OLicense [ACTION] [OPTIONS]        (no arguments = interactive menu)")
	u.H("Actions")
	u.F("--scan DIR", "Scan a source tree (with --project)")
	u.F("--identify FILE", "Identify a license from its text")
	u.F("--validate EXPR", "Validate an SPDX id / expression")
	u.F("--compat IN OUT", "Check inbound vs outbound compatibility")
	u.F("--matrix", "Print the compatibility matrix")
	u.F("--list [QUERY]", "Browse the SPDX license list")
	u.H("Options")
	u.F("--project SPDX", "Your project's (outbound) license")
	u.F("--notices FILE", "With --scan: write a NOTICES file")
	u.H("Output")
	u.F("--json", "Print the report as JSON")
	u.F("--save FILE", "Save as .txt .json .md .csv .sarif .html")
	u.F("--no-color", "Disable ANSI colours")
	u.F("--version", "Show version")
	u.P("")
	u.P("Exit status for --scan/--compat: 0 = clean, 3 = license conflict.")
}

func cliMain(args []string) int {
	fs := flag.NewFlagSet(appName, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var (
		scan, identify, validate, project, notices, list, saveFile string
		compat, matrix, jsonOut, noCol, ver, help                  bool
		listSet                                                    bool
	)
	fs.StringVar(&scan, "scan", "", "")
	fs.StringVar(&identify, "identify", "", "")
	fs.StringVar(&validate, "validate", "", "")
	fs.BoolVar(&compat, "compat", false, "")
	fs.BoolVar(&matrix, "matrix", false, "")
	fs.StringVar(&list, "list", "\x00", "")
	fs.StringVar(&project, "project", "", "")
	fs.StringVar(&notices, "notices", "", "")
	fs.BoolVar(&jsonOut, "json", false, "")
	fs.StringVar(&saveFile, "save", "", "")
	fs.BoolVar(&noCol, "no-color", false, "")
	fs.BoolVar(&ver, "version", false, "")
	fs.BoolVar(&help, "help", false, "")
	fs.BoolVar(&help, "h", false, "")
	pos, err := parseArgs(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			cliUsage()
			return 0
		}
		return cliFail(err.Error())
	}
	if noCol || jsonOut {
		noColor = true
	}
	if help {
		cliUsage()
		return 0
	}
	if ver {
		fmt.Println(appName, appVersion)
		return 0
	}
	listSet = list != "\x00"
	if project != "" {
		CFG.Outbound = project
	}
	strong := func(r *Report) int {
		code := cliFinish(r, nil, jsonOut, saveFile)
		if code == 0 {
			for _, f := range r.Findings {
				if sevRank(f.Severity) >= 4 || f.ID == "LIC-CONFLICT" || f.ID == "LIC-INCOMPAT" {
					return 3
				}
			}
		}
		return code
	}
	switch {
	case matrix:
		return cliFinish(compatMatrix(), nil, jsonOut, saveFile)
	case listSet:
		q := strings.ToLower(list)
		var rows [][]string
		for _, l := range spdxLicenses {
			if q != "" && !strings.Contains(strings.ToLower(l.ID+" "+l.Name), q) {
				continue
			}
			if q == "" && !isCommon(l.ID) {
				continue
			}
			rows = append(rows, []string{l.ID, l.Name, string(classify(l.ID))})
		}
		r := newReport("SPDX License List", list)
		r.AddHL("Matches", strconv.Itoa(len(rows)))
		r.SetTable([]string{"ID", "Name", "Category"}, rows)
		return cliFinish(r, nil, jsonOut, saveFile)
	case validate != "":
		r, err := runValidate(validate)
		return cliFinish(r, err, jsonOut, saveFile)
	case compat:
		if len(pos) < 2 {
			return cliFail("--compat needs an inbound and outbound license")
		}
		return strong(runCompat(pos[0], pos[1]))
	case identify != "":
		b, err := readCap(cleanPath(identify), 1<<20)
		if err != nil {
			return cliFinish(nil, err, jsonOut, "")
		}
		return cliFinish(runIdentify(string(b), identify), nil, jsonOut, saveFile)
	case scan != "":
		installSignals()
		ctx := beginOp()
		defer endOp()
		res, err := scanTree(ctx, cleanPath(scan))
		if err != nil {
			return cliFinish(nil, err, jsonOut, "")
		}
		if notices != "" {
			if err := os.WriteFile(cleanPath(notices), []byte(generateNotices(res)), 0o644); err == nil && !jsonOut {
				okMsg("NOTICES → " + notices)
			}
		}
		return strong(scanReport(res))
	default:
		if len(pos) > 0 {
			res, err := scanTree(context.Background(), cleanPath(pos[0]))
			if err != nil {
				return cliFail("no action selected (try --scan, --identify, --validate, --compat)")
			}
			return strong(scanReport(res))
		}
		return cliFail("no action selected (try --scan, --identify, --validate, --compat)")
	}
}
