# Rex Sessionizer

Rex Sessionizer provides the `res` CLI and a Rex Lua plugin for discovering project directories and opening them as Rex sessions.

https://github.com/user-attachments/assets/febbe290-566f-4cfa-8458-560d3351fb3e

## Install

Install the latest release with the CLIO-style curl installer:

```sh
curl --proto '=https' --tlsv1.2 -LsSf https://github.com/lian-rr/rex-sessionizer/releases/latest/download/rex-sessionizer-installer.sh | sh -s --
```

Pin a release:

```sh
curl --proto '=https' --tlsv1.2 -LsSf https://github.com/lian-rr/rex-sessionizer/releases/latest/download/rex-sessionizer-installer.sh | sh -s -- --version v0.1.0
```

For development or local source installation, run the checked-out installer:

```sh
./install.sh
```

The source installer builds locally. The remote installer downloads a platform-specific release archive and verifies its SHA-256 checksum before installation.

Defaults:

| Component  | Default path                                                  |
| ---------- | ------------------------------------------------------------- |
| CLI        | `~/.rex-sessionizer/bin/res`                                  |
| Lua module | `~/.local/share/rex-sessionizer/lua/rex-sessionizer/init.lua` |
| Rex plugin | `~/.config/rex/plugins/rex-sessionizer.lua`                   |

Use `--no-modify-path` to leave shell profiles unchanged, `--no-rex-config` to install only the CLI, or override destinations with `--install-dir` and `--data-dir`.

After installation, restart the shell or source the profile that was updated by the installer. Reload Rex with:

```sh
rex config check
rex config reload
```

Release installs download a platform-specific archive and verify its SHA-256 checksum. Source installs build locally from the checkout.

## Configure and scan

```sh
res config --paths ~/workdir --paths ~/src
res config --excluded node_modules --excluded target --excluded vendor
res scan
```

Use `res list` to print cached project paths for debugging.

## Rex usage

Enable Remote Control in Rex, reload the configuration, and press the configured keybinding or run:

```sh
rex do sessionizer
rex do sessionizer_go path=/absolute/path/to/project
```

The picker runs `res scan` before reading the cache by default. Configure asynchronous refresh in the Rex plugin:

```lua
require("rex-sessionizer").setup({
  scan_before_list = false,
})
```

Bind the picker to a key in your Rex keymap configuration:

```lua
rex.bind("cmd+s", "sessionizer")
```

The cache is stored at `~/Library/Application Support/rex-sessionizer/projects.json`. Set `REX_SESSIONIZER_CACHE_FILE` to override it. Set `REX_SESSIONIZER_CONFIG_FILE` to override the TOML configuration path.

## Development checks

```sh
go test ./...
luac -p lua/rex-sessionizer/init.lua tests/rex_sessionizer_test.lua
lua tests/rex_sessionizer_test.lua
sh -n install.sh
```
