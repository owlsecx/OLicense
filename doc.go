// ============================================================
//
//	              OLicense — License & SPDX Scanner
//	  Identify | Scan Tree | Validate | Expression | Compat
//	     Manifests | Copyright | Obligations | Notices
//
//	Author  : khaled.s.haddad
//	Website : owlsec.org
//	Version : 1.0.0  — Professional Edition
//	License : GPL-3.0
//	Go      : 1.21+  (standard library only)
//	Data    : 740 SPDX license identifiers
//
//	Changelog v1.0.0
//	─────────────────────────────────────────────────────────
//	[NEW]  OWL Professional UI: cyan/magenta palette, ANSI
//	       Shadow banner, ◈ headers, ┌─ sections, help screen
//	[NEW]  Identify license text by phrase fingerprint (confidence)
//	[NEW]  Validate an SPDX id / expression (AND/OR/WITH/+),
//	       deprecation and OSI/FSF status
//	[NEW]  Scan a source tree: SPDX-License-Identifier tags,
//	       LICENSE files, and manifest license fields
//	       (package.json, Cargo.toml, pyproject, composer, pom.xml,
//	       *.gemspec, setup.cfg) with a project-license roll-up
//	[NEW]  Compatibility matrix between license categories, and an
//	       inbound→outbound check with copyleft findings
//	[NEW]  Per-category obligations and a generated NOTICES file
//	[NEW]  Copyright-line extraction
//	[NEW]  Reports: TXT/JSON/Markdown/CSV/SARIF, clipboard,
//	       history, settings; full CLI mode (exit 3 on conflicts)
//	[FIX]  SPDX tag parsing kept trailing comment markers (*/ -->)
//
// ============================================================
package main
