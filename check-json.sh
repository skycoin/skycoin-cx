#!/bin/sh
# Checks the no JSON in core rule of skycoin-cx#509. Core is every package of
# the module, its tests and every build tag included, except vendor and the
# t0-cx-tools-* developer tools, which no CX program links. The
# t9-cx-command-cxos module is the process server, which no CX program
# links either, and its HTTP API speaks JSON. The FileLog packages of
# t0-cx-library-driver (t*-cx-library-filelog*) are the agents' file operation
# journal, which no CX program links, and they store their sequences as JSON.
found=$(find . -path ./vendor -prune -o -path ./.git -prune -o -path ./.claude -prune -o -path './t0-cx-tools-*' -prune -o -path ./t9-cx-command-cxos -prune -o -path './t0-cx-library-driver/t*-cx-library-filelog*' -prune -o -name '*.go' -print |
	xargs grep -l '"encoding/json"' | sed 's#^\./##' | sort)
for f in $found; do echo "encoding/json imported in core, use the CX text form of t0-cx-core-textsections instead: $f"; done
[ -z "$found" ]
