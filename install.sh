#!/bin/sh
set -eu

app_name=rex-sessionizer
version=${REX_SESSIONIZER_VERSION:-latest}
download_base=${REX_SESSIONIZER_DOWNLOAD_URL:-https://github.com/lian-rr/rex-sessionizer/releases/download}
install_dir=${HOME}/.rex-sessionizer/bin
data_dir=${HOME}/.local/share/rex-sessionizer
configure_rex=true
modify_path=true

usage() {
  cat <<EOF
Usage: install.sh [OPTIONS]

Install Rex Sessionizer from a release archive or source checkout.

Options:
  --version VERSION    Install VERSION, default: latest
  --install-dir DIR    Install res under DIR
  --data-dir DIR       Install Lua files under DIR
  --no-rex-config      Do not install or update the Rex plugin configuration
  --no-modify-path     Do not add the install directory to a shell profile
  -h, --help           Show this help
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version)
      [ "$#" -ge 2 ] || { printf '%s\n' 'install.sh: --version requires a value' >&2; exit 2; }
      version=$2
      shift 2
      ;;
    --install-dir)
      [ "$#" -ge 2 ] || { printf '%s\n' 'install.sh: --install-dir requires a value' >&2; exit 2; }
      install_dir=$2
      shift 2
      ;;
    --data-dir)
      [ "$#" -ge 2 ] || { printf '%s\n' 'install.sh: --data-dir requires a value' >&2; exit 2; }
      data_dir=$2
      shift 2
      ;;
    --no-rex-config)
      configure_rex=false
      shift
      ;;
    --no-modify-path)
      modify_path=false
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      printf 'install.sh: unknown option: %s\n' "$1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

command_exists() {
  command -v "$1" >/dev/null 2>&1
}

fetch() {
  url=$1
  destination=$2
  case "$url" in
    file://*) cp "${url#file://}" "$destination" ;;
    *)
      if command_exists curl; then
        curl --fail --silent --show-error --location "$url" --output "$destination"
      elif command_exists wget; then
        wget --quiet --output-document="$destination" "$url"
      else
        printf '%s\n' 'install.sh: curl or wget is required' >&2
        exit 1
      fi
      ;;
  esac
}

sha256() {
  file=$1
  if command_exists shasum; then
    shasum -a 256 "$file" | awk '{print $1}'
  elif command_exists sha256sum; then
    sha256sum "$file" | awk '{print $1}'
  else
    printf '%s\n' 'install.sh: shasum or sha256sum is required' >&2
    exit 1
  fi
}

script_dir=
if [ -f "$0" ] && [ -f "$(dirname -- "$0")/go.mod" ] && [ -d "$(dirname -- "$0")/cmd" ]; then
  script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd -P)
fi

tmp_dir=$(mktemp -d "${TMPDIR:-/tmp}/rex-sessionizer-install.XXXXXX")
cleanup() {
  rm -rf "$tmp_dir"
}
trap cleanup EXIT HUP INT TERM

if [ -n "$script_dir" ]; then
  command_exists go || { printf '%s\n' 'install.sh: Go is required for source installation' >&2; exit 1; }
  go build -trimpath -o "$tmp_dir/res" ./cmd
  cp "$script_dir/lua/rex-sessionizer/init.lua" "$tmp_dir/init.lua"
else
  target_os=$(uname -s)
  target_arch=$(uname -m)
  case "$target_os:$target_arch" in
    Darwin:arm64|Darwin:aarch64) target=darwin-arm64 ;;
    Darwin:x86_64|Darwin:amd64) target=darwin-amd64 ;;
    Linux:arm64|Linux:aarch64) target=linux-arm64 ;;
    Linux:x86_64|Linux:amd64) target=linux-amd64 ;;
    *) printf 'install.sh: unsupported platform %s/%s\n' "$target_os" "$target_arch" >&2; exit 1 ;;
  esac
  archive="$app_name-$target.tar.gz"
  if [ "$version" = latest ]; then
    release_url="https://github.com/lian-rr/rex-sessionizer/releases/latest/download/$archive"
    checksum_url="https://github.com/lian-rr/rex-sessionizer/releases/latest/download/$archive.sha256"
  else
    release_url="$download_base/$version/$archive"
    checksum_url="$download_base/$version/$archive.sha256"
  fi
  fetch "$release_url" "$tmp_dir/$archive"
  fetch "$checksum_url" "$tmp_dir/$archive.sha256"
  expected=$(awk '{print $1}' "$tmp_dir/$archive.sha256")
  actual=$(sha256 "$tmp_dir/$archive")
  [ "$expected" = "$actual" ] || { printf '%s\n' 'install.sh: release checksum verification failed' >&2; exit 1; }
  tar -xzf "$tmp_dir/$archive" -C "$tmp_dir"
  cp "$tmp_dir/lua/rex-sessionizer/init.lua" "$tmp_dir/init.lua"
fi

mkdir -p "$install_dir"
chmod 0755 "$tmp_dir/res"
cp "$tmp_dir/res" "$tmp_dir/res.new"
chmod 0755 "$tmp_dir/res.new"
mv -f "$tmp_dir/res.new" "$install_dir/res"

if [ "$configure_rex" = true ]; then
  rex_config_dir=${XDG_CONFIG_HOME:-$HOME/.config}/rex
  rex_plugin_dir=$rex_config_dir/plugins
  lua_dir=$data_dir/lua/rex-sessionizer
  mkdir -p "$rex_plugin_dir" "$lua_dir"
  chmod 0644 "$tmp_dir/init.lua"
  cp "$tmp_dir/init.lua" "$lua_dir/init.lua.new"
  mv -f "$lua_dir/init.lua.new" "$lua_dir/init.lua"
  plugin_tmp="$tmp_dir/rex-sessionizer.lua"
  lua_path=$(printf '%s' "$data_dir/lua/?.lua;$data_dir/lua/?/init.lua;" | sed 's/\\/\\\\/g; s/"/\\"/g')
  lua_binary=$(printf '%s' "$install_dir/res" | sed 's/\\/\\\\/g; s/"/\\"/g')
  {
    printf 'package.path = "%s" .. package.path\n' "$lua_path"
    printf 'require("rex-sessionizer").setup({ res_command = "%s" })\n' "$lua_binary"
  } > "$plugin_tmp"
  chmod 0644 "$plugin_tmp"
  mv -f "$plugin_tmp" "$rex_plugin_dir/rex-sessionizer.lua"
  rex_init=$rex_config_dir/init.lua
  mkdir -p "$rex_config_dir"
  if [ ! -e "$rex_init" ]; then
    printf 'require("plugins/rex-sessionizer")\n' > "$rex_init"
  elif ! grep -Fq 'require("plugins/rex-sessionizer")' "$rex_init"; then
    printf '\nrequire("plugins/rex-sessionizer")\n' >> "$rex_init"
  fi
fi

if [ "$modify_path" = true ]; then
  profile=${SHELL_PROFILE:-$HOME/.profile}
  path_line="export PATH=\"$install_dir:\$PATH\""
  if [ ! -f "$profile" ] || ! grep -Fq "$install_dir" "$profile"; then
    printf '\n%s\n' "$path_line" >> "$profile"
  fi
fi

printf 'installed res at %s/res\n' "$install_dir"
if [ "$configure_rex" = true ]; then
  printf 'installed Rex Lua module at %s/lua/rex-sessionizer/init.lua\n' "$data_dir"
  printf 'installed Rex plugin at %s/plugins/rex-sessionizer.lua\n' "$rex_config_dir"
fi
