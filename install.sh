set -eu

repo=schlopmyflop/silence
version=${SILENCE_VERSION:-}
dir=${SILENCE_INSTALL_DIR:-$HOME/.local/bin}

fail() {
  echo "silence install: $*" >&2
  exit 1
}

case "$(uname -s)" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *) fail "unsupported OS $(uname -s); on Windows use install.ps1" ;;
esac

case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) fail "unsupported architecture $(uname -m)" ;;
esac

command -v gh >/dev/null 2>&1 || fail "the GitHub CLI (gh) is required: https://cli.github.com"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

set --
if [ -n "$version" ]; then
  set -- "$version"
fi

gh release download "$@" --repo "$repo" --dir "$tmp" \
  --pattern "silence_*_${os}_${arch}" --pattern checksums.txt ||
  fail "download failed; gh's message above says why, and gh must be logged in with access to $repo"

asset=$(cd "$tmp" && ls silence_*_"${os}"_"${arch}")
expected=$(awk -v name="$asset" '$2 == name { print $1 }' "$tmp/checksums.txt")

if command -v sha256sum >/dev/null 2>&1; then
  actual=$(sha256sum "$tmp/$asset" | cut -d ' ' -f 1)
else
  actual=$(shasum -a 256 "$tmp/$asset" | cut -d ' ' -f 1)
fi

[ -n "$expected" ] || fail "$asset is not listed in checksums.txt"
[ "$expected" = "$actual" ] || fail "checksum mismatch for $asset"

mkdir -p "$dir"
cp "$tmp/$asset" "$dir/.silence.partial"
chmod 755 "$dir/.silence.partial"
mv -f "$dir/.silence.partial" "$dir/silence"

echo "installed $("$dir/silence" version) to $dir/silence"

case ":$PATH:" in
  *":$dir:"*) ;;
  *) echo "$dir is not on the PATH; add it to your shell profile to run silence by name" ;;
esac
