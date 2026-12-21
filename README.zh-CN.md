# 云鸢插件模板

[English](README.md)

Peeknote 是一个本机只读插件，可以列出并查看编入执行文件的两条示例笔记。
它可以离线运行，无需凭据。

## 运行与打包

需要 Go 1.26.12 或更新版本。打包还需要 POSIX shell、Make、jq 和 zip。
构建示例应用的界面还需要 Node.js 22 和 pnpm 9。

- `make ui` 把示例应用的界面构建成 `com.lumenlan.kite/ui/main.html`。
- `make dev` 先构建界面，再在 `http://127.0.0.1:18792/mcp` 启动 MCP 开发端点，可以调用两个示例工具；
  打开 `http://127.0.0.1:18792/app/` 预览应用。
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

## 做一个应用

应用就是带界面的插件包。把 `protocol` 设为 `1.1`，在 `plugin.json` 的
`extensions["com.lumenlan.kite"]` 里加一个 `app` 段：

```json
"app": {
  "views": [{"name": "main", "file": "com.lumenlan.kite/ui/main.html",
             "title": {"zh": "示例笔记", "en": "Sample notes"}}],
  "entry": "main",
  "uses": ["self:*"],
  "nav": {"default": "shown"}
}
```

- **单文件、不联网。** 每个视图是 `com.lumenlan.kite/ui/` 下一个自包含的 HTML 文件，
  不超过 2 MiB：脚本、样式内联，图片用 `data:` 地址。视图在隔离的框架里运行，连不上
  任何网络地址，所以外部 `src=`、`href=` 会被拒绝。可以从 `ui/` 里的示例源码起步：
  `make ui` 用 Vite 与 `vite-plugin-singlefile` 构建。
- **只调自己的工具。** `uses` 列出视图可以调用的工具：`self:*` 或自己的非 internal 工具名。
  第三方应用不能写核心工具或别的插件的工具。视图用到的每个工具都要有 `risk` 与中英两种
  `label`。视图按清单里的名字调用工具，例如 `list_notes`；不是只读的调用会先请用户确认。
- **预览。** 运行 `make dev`，打开 `http://127.0.0.1:18792/app/`。这个页面按云鸢的方式承载
  你的视图，把工具调用转给你的插件，在浏览器里确认，并带一个深浅主题切换按钮。
- **检查。** `make check` 跑契约测试，包括应用段：每个视图文件存在、是 UTF-8 的 HTML、
  不超过 2 MiB 且不加载外部资源，`uses` 展开后的工具都有风险档与标签；另外核对构建出的
  视图存在，且根元素带 `data-kite-ui`。

## 与云鸢风格兼容

用云鸢应用界面样式库（`@lumenlanai/kite-app-ui`）搭的应用，看起来就是云鸢的一部分，
跟着云鸢的深浅主题与语言变化，离开云鸢单独预览也能看。示例依赖样式库在
`release/v0.51.0` 的源码，锁文件钉住具体提交。

要求（目录上架审核按此查）。标「**查**」的由契约检查自动报：

1. 颜色、字号、圆角、阴影只经令牌（`--k-*` 或标准变量）取，深浅两种主题都要可读。
   **查：**视图里写死的颜色常量超过 20 处时警告；令牌定义和 `var()` 的回退值不计。
2. 不画任何像云鸢自己界面的东西——顶栏、确认卡、「等你决定」、登录框；不在应用里要密码或密钥。
3. 提示用浮层（`KToast`），不插进页面挤占内容；新建 / 编辑用弹框；列表多时只在表体内滚动、
   分页或懒加载；界面不直接显示内部编号与工具名。
4. 不加载外部字体、图片、脚本。**查：**外部 `src=` / `href=` 报错。
5. 字号 ≥ 12px，可点区域 ≥ 28×28px，键盘可达（Tab 顺序、Esc 关弹框）。

建议：

- 优先用样式库组件；要自定义时在组件外面包一层、用令牌改，不覆盖组件内部类名（升级样式库时不会坏）。
- 品牌色只用在应用自己的图标与少量强调处，主色沿用 `--k-accent`。
- 左侧导航超过 3 项用 `KRail`；只有一屏内容的应用不要左栏。
- 文案守云鸢文案规范：只说用户能感知的结果，不写实现细节。

## 把自建服务做成插件包

1. 选定唯一的插件名和工具前缀。将自建工具 `服务__工具` 迁入包时，保留 MCP 服务内的工具名，
   并将它写入清单。例如 `notes__get_note` 保留服务内的 `get_note`，选用 `peeknote`
   前缀后，包会暴露 `peeknote_get_note`。
2. 在 `mcp.json` 中声明 MCP 服务。公网 HTTPS 端点用 `streamable-http`，随包执行文件用
   `stdio`。为每把工具在 `plugin.json` 中声明所属服务、风险档位和显示名称。
3. 把给智能体的使用说明放到 `skills/<名>/SKILL.md`，将说明里的工具引用改为包暴露的名称。
