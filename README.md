<h1 align="center">🦉 OLicense</h1>

<p align="center"><b>License & SPDX Scanner</b><br/>
identify · validate · scan tree · expressions · compatibility · manifests · copyright · obligations · NOTICES</p>

<p align="center">
  <img src="https://img.shields.io/badge/Platform-Linux-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Category-ORecon-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/License-GPL--3.0--only-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Go-1.21%2B-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Deps-stdlib%20only-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/OwlSec-Toolkit-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Version-2.0.0-0a0a0a?style=flat-square&labelColor=b30000"/>
</p>

<p align="center">
  <a href="https://github.com/owlsecx/OLicense/releases/tag/v2.0.0"><b>⬇️ Download v2.0.0</b></a> ·
  <a href="https://owlsec.org"><b>owlsec.org</b></a>
</p>

---

> ⚠️ **AUTHORISED USE ONLY** — Scan only source trees you own or are permitted to assess. OLicense runs fully offline. Unauthorised use is illegal.

---

## 📌 Overview

> 🔓 **OLicense is fully open source.** The complete source code is published in this
> repository under the GNU GPL-3.0. Nothing is hidden: read it, build it, audit it.

OLicense is an offline license and SPDX toolkit. It identifies a license from
its text by phrase fingerprint (with a confidence score), validates SPDX ids and
expressions (`AND` / `OR` / `WITH` / `+`, deprecation and OSI/FSF status), scans
a source tree for `SPDX-License-Identifier` tags, `LICENSE` files and manifest
license fields (package.json, Cargo.toml, pyproject, composer, pom.xml,
`*.gemspec`, setup.cfg) and rolls them up into a project license, checks
inbound→outbound compatibility with a category matrix, lists per-category
obligations and generates a NOTICES file, extracts copyright lines, and exports
TXT / JSON / Markdown / CSV / SARIF. It ships with 740 SPDX license identifiers.

---

## 💭 Why I built this

License compliance tooling tends to be heavy, networked, or language-specific. I
wanted a single static binary that reads a tree offline, tells me every license
it found and where, whether they're compatible with what I'm shipping, and what
each one obliges me to do — plus a NOTICES file and a SARIF report for CI — with
no SaaS and no dependencies.

---

## ✨ Features

- **Identify** a license from arbitrary text by phrase fingerprint (confidence)
- **Validate** an SPDX id or expression — `AND` / `OR` / `WITH` / `+`,
  deprecation, OSI / FSF status
- **Scan** a source tree: `SPDX-License-Identifier` tags, `LICENSE` files and
  manifest license fields, with a project-license roll-up
- **Compatibility** — category matrix, plus inbound→outbound check with copyleft
  conflict findings (exit 3 on conflict)
- **Obligations** per category, and a generated **NOTICES** file
- **Copyright-line** extraction
- **Reports** — TXT / JSON / Markdown / CSV / SARIF, clipboard, history
- **740 SPDX** license identifiers, category map and text fingerprints bundled
- Interactive menu-driven TUI and a full non-interactive CLI
- **HTML report** with `--save report.html`
- **Pairs, not only groups** — GPL-2.0-only with GPL-3.0 or Apache-2.0 is refused with the reason
- **Expressions are parsed** — `MIT OR` is no valid expression any more

---

## ⚙️ Requirements

- **Linux**
- Prebuilt binary: no dependencies
- From source: Go 1.21 or newer (standard library only)

---

## 📥 Install / Download

**Prebuilt Linux x86-64 binary** — download `OLicense` from the
[v2.0.0 release](https://github.com/owlsecx/OLicense/releases/tag/v2.0.0):

```bash
chmod +x OLicense
./OLicense --help
```

**From source:**

```bash
git clone https://github.com/owlsecx/OLicense.git
cd OLicense
go build -o OLicense .
./OLicense --help
```

---

## 🚀 Usage

```bash
OLicense                                  # interactive menu
OLicense --identify LICENSE               # identify a license from its text
OLicense --validate "(MIT OR Apache-2.0)" # validate an SPDX expression
OLicense --scan ./src --project MIT       # scan a tree, check against MIT
OLicense --scan ./src --json              # machine-readable report
OLicense --scan ./src --notices NOTICES   # write a third-party NOTICES file
OLicense --compat Apache-2.0 GPL-2.0-only # inbound vs outbound compatibility
OLicense --matrix | --list GPL | --version

OLicense --scan . --project GPL-3.0-only --save licenses.html
```

`--help` lists every option.

---

## 🗂️ Project layout

A single Go module (`package main`), standard library only:

```
LICENSE
README.md
go.mod
.gitignore
OLicense.desktop
banner.go
cli.go
compat.go
config.go
config_history.go
doc.go
formatting_stats.go
help.go
identify.go
index_classification.go
input.go
interactive_modules.go
main_menu.go
notices.go
reports.go
scan.go
settings.go
spdx_data.go
spdx_expressions.go
ui_core.go
ui_primitives.go
gnu.go, pairs.go, grammar.go   GNU titles, pairs of licenses, expressions
html.go, htmlreport.go         HTML report
```

---

## 🔍 Transparency

OLicense is fully open source: the complete code is in this repository, so you can read
exactly what it does. **No telemetry, no analytics, no licence check-in.** It uses only the Go standard library.
Verify it yourself — read the source.

Release signing, GPL compliance and vulnerability reporting:
[**TRUST.md**](https://github.com/owlsecx/owl-os/blob/main/TRUST.md)

---

## 🤝 Feedback and security

Report suspected vulnerabilities privately to **team@owlsec.org**. See the [security policy](https://github.com/owlsecx/owl-os/blob/main/SECURITY.md).

For non-security bugs and suggestions, [open an issue](https://github.com/owlsecx/OLicense/issues). Pull requests are welcome.

---

## 📦 Part of OwlSec Toolkit

This tool is part of the [OwlSec collection](https://github.com/owlsecx/owl-os#tools) of 313 open-source tools. [Owl OS 1.0 Security Core](https://owlsec.org) includes 275+ original tools and 100+ industry-standard tools.

🔗 [owlsec.org](https://owlsec.org)

---

## ©️ License

© 2026 Khaled.s.Haddad / Owlsec LLC

Released under the [GNU General Public License v3.0 only](LICENSE) (SPDX: `GPL-3.0-only`).
