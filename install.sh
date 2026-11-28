#!/bin/sh
set -eu

usage() {
  cat <<EOF
Usage: install.sh [OPTIONS]

Build and install Rex Sessionizer from this checkout.

Options:
  --install-dir DIR   Install res under DIR (default: ~/.rex-sessionizer/bin)
  --data-dir DIR      Install Lua files under DIR (default: ~/.local/share/rex-sessionizer)
  --no-rex-config     Do not install or update the Rex plugin configuration
  --no-modify-path    Do not add the install directory to a shell profile
  -h, --help          Show this help
EOF
}

install_dir=${HOME}/.rex-sessionizer/bin
data_dir=${HOME}/.local/share/rex-sessionizer
configure_rex=true
modify_path=true

while [ "$#" -gt 0 ]; do
  case "$1" in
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

command -v go >/dev/null 2>&1 || { printf '%s\n' 'install.sh: Go is required' >&2; exit 1; }

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd -P)
tmp_dir=$(mktemp -d "${TMPDIR:-/tmp}/rex-sessionizer-install.XXXXXX")
cleanup() {
  rm -rf "$tmp_dir"
}
trap cleanup EXIT HUP INT TERM

mkdir -p "$install_dir"
go build -trimpath -o "$tmp_dir/res" ./cmd
chmod 0755 "$tmp_dir/res"
cp "$tmp_dir/res" "$tmp_dir/res.new"
chmod 0755 "$tmp_dir/res.new"
mv -f "$tmp_dir/res.new" "$install_dir/res"

if [ "$configure_rex" = true ]; then
  rex_config_dir=${XDG_CONFIG_HOME:-$HOME/.config}/rex
  rex_plugin_dir=$rex_config_dir/plugins
  lua_dir=$data_dir/lua/rex-sessionizer
  mkdir -p "$rex_plugin_dir" "$lua_dir"
  cp "$script_dir/lua/rex-sessionizer/init.lua" "$tmp_dir/init.lua"
  chmod 0644 "$tmp_dir/init.lua"
  mv -f "$tmp_dir/init.lua" "$lua_dir/init.lua"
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
