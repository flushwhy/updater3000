#!/usr/bin/env bash
set -euo pipefail

# All downloaded tools and caches live outside the workspace and are removed
# when the command exits. The Linux agent needs no container runtime.
for tool in curl tar xz sha256sum sed grep tr mktemp head; do
    command -v "$tool" >/dev/null 2>&1 || { echo "Missing bootstrap utility: $tool" >&2; exit 127; }
done

case "$(uname -m)" in
    x86_64) go_arch=amd64; gitleaks_arch=x64; zig_arch=x86_64 ;;
    aarch64|arm64) go_arch=arm64; gitleaks_arch=arm64; zig_arch=aarch64 ;;
    *) echo "Unsupported Linux architecture: $(uname -m)" >&2; exit 1 ;;
esac

go_version=1.25.0
gitleaks_version=8.24.3
zig_version=0.14.1
tools_dir="$(mktemp -d "${TMPDIR:-/tmp}/updater3000-ci.XXXXXX")"
trap 'rm -rf "$tools_dir"' EXIT
bin_dir="$tools_dir/bin"
mkdir -p "$bin_dir"

download() { curl --fail --location --silent --show-error --retry 3 "$1" --output "$2"; }

echo "== Download and verify Go =="
go_archive="go${go_version}.linux-${go_arch}.tar.gz"
go_metadata="$(curl --fail --location --silent --show-error 'https://go.dev/dl/?mode=json&include=all')"
go_sha="$(printf '%s' "$go_metadata" | tr '{' '\n' | grep -F "\"filename\":\"$go_archive\"" | sed -n 's/.*"sha256":"\([0-9a-f]\{64\}\)".*/\1/p' | head -n 1)"
[[ "$go_sha" =~ ^[0-9a-f]{64}$ ]] || { echo "Official Go checksum unavailable for $go_archive" >&2; exit 1; }
download "https://go.dev/dl/$go_archive" "$tools_dir/$go_archive"
printf '%s  %s\n' "$go_sha" "$tools_dir/$go_archive" | sha256sum --check --status
tar -xzf "$tools_dir/$go_archive" -C "$tools_dir"

echo "== Download and verify Gitleaks =="
gitleaks_archive="gitleaks_${gitleaks_version}_linux_${gitleaks_arch}.tar.gz"
gitleaks_base="https://github.com/gitleaks/gitleaks/releases/download/v${gitleaks_version}"
download "$gitleaks_base/$gitleaks_archive" "$tools_dir/$gitleaks_archive"
download "$gitleaks_base/gitleaks_${gitleaks_version}_checksums.txt" "$tools_dir/gitleaks_checksums.txt"
grep " $gitleaks_archive\$" "$tools_dir/gitleaks_checksums.txt" | (cd "$tools_dir" && sha256sum --check --status)
tar -xzf "$tools_dir/$gitleaks_archive" -C "$bin_dir" gitleaks

echo "== Download and verify Zig C compiler =="
zig_archive="zig-${zig_arch}-linux-${zig_version}.tar.xz"
zig_url="https://ziglang.org/download/${zig_version}/$zig_archive"
zig_metadata="$(curl --fail --location --silent --show-error 'https://ziglang.org/download/index.json')"
zig_sha="$(printf '%s' "$zig_metadata" | tr '{' '\n' | grep -F "\"tarball\":\"$zig_url\"" | sed -n 's/.*"shasum":"\([0-9a-f]\{64\}\)".*/\1/p' | head -n 1)"
[[ "$zig_sha" =~ ^[0-9a-f]{64}$ ]] || { echo "Official Zig checksum unavailable for $zig_archive" >&2; exit 1; }
download "$zig_url" "$tools_dir/$zig_archive"
printf '%s  %s\n' "$zig_sha" "$tools_dir/$zig_archive" | sha256sum --check --status
tar -xJf "$tools_dir/$zig_archive" -C "$tools_dir"
zig_dir="$tools_dir/zig-${zig_arch}-linux-${zig_version}"

cat > "$bin_dir/ci-cc" <<EOF
#!/usr/bin/env bash
exec "$zig_dir/zig" cc "\$@"
EOF
chmod +x "$bin_dir/ci-cc"

export PATH="$tools_dir/go/bin:$bin_dir:$PATH"
export GOTOOLCHAIN=local
export GOPATH="$tools_dir/gopath"
export GOMODCACHE="$tools_dir/gomodcache"
export GOCACHE="$tools_dir/gocache"
export GOBIN="$bin_dir"
export CC="$bin_dir/ci-cc"
export CGO_ENABLED=1

echo "== Install pinned govulncheck =="
go install golang.org/x/vuln/cmd/govulncheck@v1.2.0
go version
gitleaks version
govulncheck -version

if (($# == 0)); then echo "Usage: $0 command [args...]" >&2; exit 2; fi
"$@"
