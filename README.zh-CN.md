# 云鸢插件模板

[English](README.md)

Peeknote 是一个本机只读插件，可以列出并查看编入执行文件的两条示例笔记。
它可以离线运行，无需凭据。

## 运行与打包

需要 Go 1.26.12 或更新版本。打包还需要 POSIX shell、Make、jq 和 zip。

- `make dev` 在 `http://127.0.0.1:18792/mcp` 启动 MCP 开发端点，可以调用两个示例工具。
- `make build` 将本机 stdio 执行文件构建到 `bin/server`。
- `make package` 将 `linux-amd64`、`linux-arm64`、`darwin-arm64`、
  `windows-amd64` 和 `any` 的 ZIP 写入 `dist/`。`any` 包提供清单、许可证、
  Skill 和图标，供查看包信息使用。Windows 包也带 `bin/server.exe`，供按 `.exe` 后缀解析的启动器使用。

用 `peeknote_list_notes` 列出笔记 ID 和标题，再将选中的 ID 传给
`peeknote_get_note` 查看正文。插件详情中的状态卡片读取列表工具返回的状态字段。

## 包目录

Agent Plugins 1.0 将 `plugin.json` 与 `mcp.json` 放在包根，每份 Skill 放在
`skills/<名>/SKILL.md`。云鸢扩展写在 `plugin.json` 的
`extensions["com.lumenlan.kite"]` 中。与 Codex 的兼容范围为 `plugin.json`
和 `skills/`。Codex 使用 `.mcp.json` 配置 MCP 服务。
[Agent Plugins 1.0 开放规范](https://agent-plugins.org/specification)

云鸢插件的 `name` 须匹配 `^[a-z][a-z0-9-]{1,39}$`，长度为 2–40，以小写英文字母开头，
后续仅可用小写英文字母、数字和连字符。开放规范允许句点，最长 64 个字符。
`toolPrefix` 须匹配 `^[a-z][a-z0-9]{1,15}$`。工具的暴露名是 `<toolPrefix>_<工具名>`，
最长 48 个字符。

`mcp.json` 必须带 `$schema`，顶层只允许 `$schema` 和 `mcpServers`。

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

将执行文件放在包根下的 `bin/`。`command` 是字面路径，相对于包根解析，解析结果须在包根
内。`args`、`env` 与 `cwd` 可展开 `${PLUGIN_ROOT}` 和 `${PLUGIN_DATA}`。
省略 `cwd` 时，工作目录为包根。

## 插件图标

云鸢只识别包根下的 `assets/icon.png` 和 `assets/icon.svg`。如果包带图标，
PNG 必须提供，SVG 可选。每个文件不得超过 256 KiB。PNG 的宽高均须在
16–1024 像素之间，建议使用 512 × 512 的正方形画布，四周留白。
SVG 不得包含脚本、事件属性或外部引用。

图标显示在浅色底上。没有图标时，云鸢显示插件名称的第一个字。
运行 `make package` 后，用 `make check` 校验包内图标。

## 进程协议与出站主机

本机型在协议 1.0 中只经 `_meta["com.lumenlan.kite/credentials"]` 接收凭据。
每次调用的 `_meta` 还携带 `com.lumenlan.kite/callId` 和
`com.lumenlan.kite/locale`。协议 1.0 不提供凭据的环境变量注入。远程服务经配置的请求头接收凭据。

在 `extensions["com.lumenlan.kite"].hosts` 声明出站主机。通配 `*` 可以出现在
任一级，通配后至少要有两级固定标签。`ecs.*.aliyuncs.com` 和 `*.example.com`
合法，`*.com` 和 `*` 会被拒绝。

stdio 并发达到上限时，SDK 在执行处理函数前自动返回 JSON-RPC `-32001`。
云鸢将调用记为未送达（`plugin_unavailable`，`retryAfterSec: 1`），稍后可以重试。

## 把自建服务做成插件包

1. 选定唯一的插件名和工具前缀。将自建工具 `服务__工具` 迁入包时，保留 MCP 服务内的工具名，
   并将它写入清单。例如 `notes__get_note` 保留服务内的 `get_note`，选用 `peeknote`
   前缀后，包会暴露 `peeknote_get_note`。
2. 在 `mcp.json` 中声明 MCP 服务。公网 HTTPS 端点用 `streamable-http`，随包执行文件用
   `stdio`。为每把工具在 `plugin.json` 中声明所属服务、风险档位和显示名称。
3. 把给智能体的使用说明放到 `skills/<名>/SKILL.md`，将说明里的工具引用改为包暴露的名称。
