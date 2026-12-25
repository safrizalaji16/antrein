#!/bin/sh
# Runs every repository validator. ADR-0005 is checked in its interim form:
# production providers remain deferred, so its completion gate must keep failing.
set -eu
cd "$(dirname "$0")/.."
for script in scripts/validate-*.py scripts/test-validate-*.py; do
	case $script in
	*-adr-0005.py) python3 "$script" --interim ;;
	*-setup-010.py) ;; # It runs the frontend gates; see "make frontend".
	*) python3 "$script" ;;
	esac
done
if python3 scripts/validate-adr-0005.py >/dev/null 2>&1; then
	echo "ADR-0005 production gate passed although no provider is approved" >&2
	exit 1
fi
