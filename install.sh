#!/usr/bin/env bash
set -euo pipefail

TVM_DIR="${TVM_DIR:-$HOME/.tvm}"
BINDIR="$TVM_DIR/bin"
BLOCK_START="# >>> tvm shell integration >>>"
BLOCK_END="# <<< tvm shell integration <<<"

echo "=== Budowanie tvm ==="
cd "$(dirname "$0")"
mkdir -p "$BINDIR"
go build -buildvcs=false -o "$BINDIR/tvm" ./cmd/tvm/
echo "  binarka: $BINDIR/tvm"

echo ""
echo "=== Init default config ==="
if [ ! -f "$TVM_DIR/config.toml" ]; then
  "$BINDIR/tvm" default node@lts java@lts
  if [ -f "$TVM_DIR/config.toml" ]; then
    echo "  utworzono $TVM_DIR/config.toml"
  else
    echo "  nie utworzono $TVM_DIR/config.toml" >&2
    exit 1
  fi
else
  echo "  $TVM_DIR/config.toml już istnieje, pomijam"
fi

echo ""
echo "=== Dodawanie hooka do ~/.bashrc ==="
BLOCK="$BLOCK_START
export TVM_DIR=\"\$HOME/.tvm\"
export PATH=\"\$TVM_DIR/bin:\$PATH\"
eval \"\$(tvm hook bash)\"
$BLOCK_END"

if grep -qF "$BLOCK_START" ~/.bashrc 2>/dev/null; then
  awk -v start="$BLOCK_START" -v end="$BLOCK_END" -v new="$BLOCK" '
    index($0, start) {print new; in_block=1; next}
    index($0, end) {in_block=0; next}
    !in_block
  ' ~/.bashrc > ~/.bashrc.tmp && mv ~/.bashrc.tmp ~/.bashrc
  echo "  hook zaktualizowany w ~/.bashrc"
else
  {
    echo ""
    echo "$BLOCK"
  } >> ~/.bashrc
  echo "  dodano hook do ~/.bashrc"
fi

echo ""
echo "=== Gotowe ==="
echo "Uruchom: source ~/.bashrc"
echo "Sprawdź:  tvm current"
