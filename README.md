# Kite plugin template

[简体中文](README.zh-CN.md)

Peeknote is a local, read-only Kite plugin. It lists and opens two sample notes
embedded in the executable. It works offline with no credentials.

## Run and package

Use Go 1.26.12 or newer. Packaging also uses a POSIX shell, Make, jq and zip.
Building the sample app view also needs Node.js 22 and pnpm 9.

- Run `make ui` to build the sample app view into `com.lumenlan.kite/ui/main.html`.
- Run `make dev` to build the view and try the two tools over MCP at
  `http://127.0.0.1:18792/mcp`. Open `http://127.0.0.1:18792/app/` to preview the app.
- Run `make build` to build the local stdio executable at `bin/server`.
- Run `make package` to build the view and write ZIPs for `linux-amd64`, `linux-arm64`,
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

## Connect an account (protocol 1.2)

A plugin that needs the user's account on some site declares `connect` in its
manifest. A complete example lives in [`examples/connect/`](examples/connect/):
the user enters a key, Kite sends the requests, and a guide explains how to get
the key. After `make build`, `go test ./...` runs its contract check too. Its
`api.example.com` is a placeholder.

```json
"protocol": "1.2",
"hosts": ["api.example.com"],
"connect": {
  "site": {"id": "example", "name": {"zh": "示例服务", "en": "Example service"}},
  "methods": [{
    "id": "key", "type": "secret", "label": {"zh": "填密钥", "en": "Use a key"},
    "credentialType": "api_key",
    "fields": [{"key": "key", "label": {"zh": "密钥", "en": "Key"}, "secret": true, "vaultField": "secret"}],
    "delivery": {"mode": "proxy", "hosts": ["api.example.com"],
                 "header": {"name": "Authorization", "prefix": "Bearer ", "field": "key"}},
    "account": {"url": "https://api.example.com/v1/me", "field": "name"}
  }]
}
```

(The example manifest also shows a `guide`.)

### Writing the manifest

- List 1–3 `methods`, the recommended one first. `type` is `secret` (enter a key)
  or `oauth` (sign in). Protocol 1.2 has no `credentials` or `policyHint`.
- Prefer `delivery.mode` `proxy`. `delivery.hosts` lists only the hosts that need
  the key, as full host names that also appear in the manifest's `hosts`. Include
  the host of the plugin's own remote service if it uses the same key.
- `account` is a GET address used to check the key before saving it; `field`
  points at the account name in the reply.
- `guide`: 1–3 ways, the quickest first; 1–12 steps each, one sentence per step,
  optionally with an https link and code to copy. Write both Chinese and English;
  32 KiB at most.

### Ask for every permission at once

The guide lists the permissions for **all** tools, using the official names. Do
not lead users to use the main account's key or to grant administrator rights
over the whole account. An `oauth` method's `scopes` are likewise asked for in
one go.

### Sending requests

- Build the client and the request from the `ctx` of the current call:
  `server.Transport(ctx)`, with `CheckRedirect` returning
  `http.ErrUseLastResponse`. Do not set `Authorization` or the declared header.
- Only the hosts in `delivery.hosts`, over https on port 443. Redirects come back
  as they are; fetch a signed download address yourself, without the key.
- A request body of up to 1 MiB and a decoded response of up to 4 MiB; 8
  requests at a time and 200 per call. Queue work that could exceed this.
- Return your own error code for 401 and 403; a 403 means a missing permission
  (`ops_permission_denied`).
- With `make dev`, the key is read from `KITE_DEVHOST_TOKEN`. The plugin then
  runs in the same process as the development host, so use a test account.

### What this covers

The host does not give the key to the plugin. It does **not** stop plugin code
from mixing up the tickets of calls in flight, from using the key's permissions
for something else during a call, or from reading it out of a response that
echoes it in a form the host does not recognise. Local processes of the same
user are not isolated from each other.

## Build an app

An app is a plugin package with a view. Set `protocol` to `1.1` and add an `app`
section to `extensions["com.lumenlan.kite"]` in `plugin.json`:

```json
"app": {
  "views": [{"name": "main", "file": "com.lumenlan.kite/ui/main.html",
             "title": {"zh": "示例笔记", "en": "Sample notes"}}],
  "entry": "main",
  "uses": ["self:*"],
  "nav": {"default": "shown"}
}
```

- **One file, no network.** Each view is a single self-contained HTML file of at most
  2 MiB under `com.lumenlan.kite/ui/`. Scripts and styles are inlined and images use
  `data:` addresses. The view runs in an isolated frame that cannot reach any network
  address, so external `src=` and `href=` are rejected. Start from the sample source
  in `ui/`: `make ui` builds it with Vite and `vite-plugin-singlefile`.
- **Only your own tools.** `uses` lists the tools the view may call: `self:*` or the
  names of your own non-internal tools. A third-party app cannot list core tools or
  other plugins' tools. Every tool the view uses needs a `risk` and zh/en labels.
  The view calls a tool by its manifest name, for example `list_notes`. Anything that
  is not read-only asks the user to confirm first.
- **Preview.** Run `make dev` and open `http://127.0.0.1:18792/app/`. The page hosts your
  view the way Kite does, forwards its tool calls to your plugin, asks for confirmation
  in the browser, and has a button to switch between light and dark.
- **Check.** `make check` runs the contract suite, including the app checks: every view
  file exists, is valid UTF-8 HTML, is at most 2 MiB and loads nothing external, and
  `uses` expands to tools that have a risk and labels. It also verifies that the
  built view exists and its root element carries `data-kite-ui`.

## Match the Kite style

Apps built with the Kite app UI library (`@lumenlanai/kite-app-ui`) look like part of
Kite, follow its light/dark theme and language, and still render when previewed on
their own. The sample depends on the library's source at `release/v0.51.0`, and the lockfile
pins the exact commit.

Requirements (the directory review applies them). Items marked **checked** are
reported automatically by the contract suite:

1. Take colors, font sizes, corner radii and shadows only from tokens (`--k-*` or the
   standard host variables), and stay readable in both themes. **Checked:** more than
   20 hard-coded color constants in a view produce a warning. Token definitions and
   `var()` fallbacks do not count.
2. Do not draw anything that looks like Kite's own interface: the top bar,
   confirmation cards, the "waiting for you" list or the sign-in box. Never ask for a
   password or key inside an app.
3. Show feedback in floating toasts (`KToast`) instead of inserting it into the page;
   open create and edit forms in dialogs; scroll long lists only inside the table body,
   with paging or lazy loading; do not show internal IDs or tool names.
4. Do not load external fonts, images or scripts. **Checked:** an external `src=` or
   `href=` is an error.
5. Use at least 12px text and click targets of at least 28×28px, and keep the view
   reachable by keyboard (tab order, Esc closes a dialog).

Recommendations:

- Prefer the library's components. To customize, wrap a component and change it with
  tokens instead of overriding its inner class names, so upgrades do not break it.
- Keep brand colors to the app's own icon and a few accents; use `--k-accent` as the
  main color.
- Use `KRail` for more than three navigation entries; a one-screen app needs no
  side rail.
- Follow Kite's copy rules: say only what users can see or get, not how it works.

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
