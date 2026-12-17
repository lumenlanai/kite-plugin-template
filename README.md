# Kite plugin template

[简体中文](README.zh-CN.md)

Peeknote is a local, read-only Kite plugin. It lists and opens two sample notes
embedded in the executable. It works offline with no credentials.

## Run and package

Use Go 1.26.12 or newer. Packaging also uses a POSIX shell, Make, jq and zip.

- Run `make dev` to try the two tools over MCP at `http://127.0.0.1:18792/mcp`.
- Run `make build` to build the local stdio executable at `bin/server`.
- Run `make package` to write ZIPs for `linux-amd64`, `linux-arm64`,
  `darwin-arm64` and `windows-amd64` to `dist/`. The `any` ZIP contains
  the manifests, license, Skill and icons for package inspection. Windows includes a
  `bin/server.exe` companion for launchers that resolve the `.exe` suffix.

Use `peeknote_list_notes` to get the note IDs and titles, then
`peeknote_get_note` with a selected ID to retrieve its text. The plugin
detail's status card uses the list tool's status fields.

## Package layout

Agent Plugins 1.0 places `plugin.json` and `mcp.json` in the package root
and each Skill in `skills/<name>/SKILL.md`. Kite-specific fields live in
`extensions["com.lumenlan.kite"]` in `plugin.json`. Compatibility with
Codex covers `plugin.json` and `skills/`. Codex uses `.mcp.json` for
MCP servers. [Agent Plugins 1.0 specification](https://agent-plugins.org/specification)

Kite plugin names must match `^[a-z][a-z0-9-]{1,39}$`. Use 2–40 lowercase
ASCII characters, with a letter first and letters, digits or hyphens after it.
The open specification accepts names up to 64 characters and allows periods.
Kite tool prefixes match `^[a-z][a-z0-9]{1,15}$`. A tool's exposed name is
`<toolPrefix>_<tool>` and can be up to 48 characters.

`mcp.json` must include `$schema`. The only allowed top-level fields are
`$schema` and `mcpServers`.

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
  "mcpServers": {
    "peeknote": {
      "type": "stdio",
      "command": "./bin/server"
    }
  }
}
```

Use `bin/` for bundled executables. `command` is package-relative and
remains inside the resolved package root. Use `${PLUGIN_ROOT}` and `${PLUGIN_DATA}` in
`args`, `env` or `cwd` for path expansion. The command itself is a
literal path. The default working directory is the package root.

## Plugin icons

Kite recognizes `assets/icon.png` and `assets/icon.svg` in the package root.
If you include an icon, the PNG is required and the SVG is optional. Each
file can be at most 256 KiB. The PNG must be 16–1024 pixels wide and high.
Use a 512 × 512 canvas with padding around the artwork for best results.
SVG files cannot contain scripts, event attributes or external references.

Kite displays the icon on a light background. If the package has no icon,
Kite displays the first character of the plugin name. Run `make check` after
`make package` to validate the packaged icons.

## Protocol and host rules

For local plugins, protocol 1.0 delivers credentials only through
`_meta["com.lumenlan.kite/credentials"]`. It also supplies
`com.lumenlan.kite/callId` and `com.lumenlan.kite/locale` on each call.
Protocol 1.0 has no credential environment injection. Remote services use
the configured credential header.

Declare network hosts in `extensions["com.lumenlan.kite"].hosts`.
`*` can appear in any DNS label and must be followed by at least two fixed
labels. `ecs.*.aliyuncs.com` and `*.example.com` are valid.
`*.com` and `*` are rejected.

When the stdio concurrency limit is reached, the SDK responds with JSON-RPC
`-32001`. Kite records the call as undispatched (`plugin_unavailable` with
`retryAfterSec: 1`) and can retry it. The SDK handles this response before
calling the plugin's handler.

## Package an existing MCP service

1. Choose a unique plugin name and tool prefix. For a custom service tool such
   as `notes__get_note`, keep the server's tool name `get_note` and declare
   it in the manifest. With `peeknote` as its prefix, the package exposes
   `peeknote_get_note`.
2. Add the target MCP service to `mcp.json`. Use `streamable-http` for a
   public HTTPS endpoint or `stdio` for a bundled executable. Declare each
   tool's server, risk and display label in `plugin.json`.
3. Move agent-facing instructions into `skills/<name>/SKILL.md` and update
   the tool references to the packaged names.
