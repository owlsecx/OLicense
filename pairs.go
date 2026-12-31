package main

import (
	"fmt"
	"regexp"
	"strings"
)

// ═══════════════════════════════════════════════════════════════
// PAIRS THAT THE CATEGORY ALONE DECIDES WRONGLY
// ═══════════════════════════════════════════════════════════════

type gnuID struct {
	family string
	major  int
	later  bool
}

var gnuIDRe = regexp.MustCompile(`^(A?GPL|LGPL)-(\d)\.\d(-only|-or-later|\+)?$`)

func parseGNU(id string) (gnuID, bool) {
	m := gnuIDRe.FindStringSubmatch(id)
	if m == nil {
		return gnuID{}, false
	}
	return gnuID{m[1], int(m[2][0] - '0'), m[3] == "-or-later" || m[3] == "+"}, true
}

// Free licenses with terms that the GPL does not allow (list of the Free
// Software Foundation, gnu.org/licenses/license-list.html).
var notWithGPL = map[string]string{
	"BSD-4-Clause": "its advertising clause", "Apache-1.0": "its advertising clause", "Apache-1.1": "its naming clause",
	"CDDL-1.0": "its per-file copyleft", "CDDL-1.1": "its per-file copyleft", "EPL-1.0": "its choice of law and copyleft",
	"EPL-2.0": "its copyleft, unless the author names the GPL as Secondary License", "MPL-1.1": "its copyleft",
	"MS-PL": "its copyleft", "MS-RL": "its copyleft", "OpenSSL": "its advertising clause", "PHP-3.01": "its naming clause",
	"Artistic-1.0": "its vague terms", "OSL-3.0": "its copyleft",
}

// compatibleIDs answers for two license ids; the category decides unless the
// two licenses are known to exclude each other.
func compatibleIDs(inbound, outbound string) (bool, string) {
	in, inGNU := parseGNU(inbound)
	out, outGNU := parseGNU(outbound)
	outGPL := outGNU && out.family != "LGPL"
	if outGPL {
		if why, no := notWithGPL[inbound]; no {
			return false, inbound + " cannot be combined with the GPL because of " + why
		}
		if strings.HasPrefix(inbound, "Apache-2.0") && out.major < 3 {
			if out.later {
				return true, "only if you distribute the whole under version 3: the patent terms of Apache-2.0 do not fit version 2"
			}
			return false, "the patent and termination terms of Apache-2.0 do not fit version 2 of the GPL; version 3 accepts them"
		}
	}
	if inGNU && outGPL {
		switch {
		case in.family == "GPL" && in.major < out.major && !in.later:
			return false, fmt.Sprintf("%s has no \"or later\", so its code cannot move to version %d", inbound, out.major)
		case in.major > out.major && out.later:
			return true, fmt.Sprintf("only if you distribute the whole under version %d", in.major)
		case in.major > out.major && !(in.family == "LGPL" && in.major == 2):
			return false, fmt.Sprintf("%s demands version %d for the whole work, the project stays at version %d", inbound, in.major, out.major)
		}
	}
	return compatible(classify(inbound), classify(outbound))
}
