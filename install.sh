#!/bin/bash
set -e

REPO="https://github.com/codewithtamim/boil.git"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

echo "Installing boil..."
echo ""

# If go.mod exists here, we're in the repo — build in place
if [[ -f go.mod ]] && grep -q "codewithtamim/boil" go.mod 2>/dev/null; then
	SRC="$(pwd)"
else
	# Clone to temp dir
	TMP=$(mktemp -d)
	trap "rm -rf $TMP" EXIT
	git clone --depth 1 "$REPO" "$TMP/boil"
	SRC="$TMP/boil"
fi

cd "$SRC"
go build -o boil .

echo "Installing to $INSTALL_DIR (may prompt for password)"
sudo mv boil "$INSTALL_DIR/"

echo ""
echo "Done. Run 'boil' to start."
