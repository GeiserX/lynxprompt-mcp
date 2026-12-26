# lynxprompt-mcp is replaced

The MCP server is now part of the npm package [`lynxprompt`](https://www.npmjs.com/package/lynxprompt). Start it with `npx -y lynxprompt mcp`. This repository gets no more changes.

The last release, 0.5.0, has none of the old tools. It only tells your MCP client what to change. Older releases do not work with a LynxPrompt server of version 5.

## What to change

You need Node.js 24.5 or newer. Node.js 22 works from 22.21.

1. Sign in once in a terminal: `npx -y lynxprompt login`. If you had set `LYNXPROMPT_URL`, add `--server` and that address, for example `--server https://lynxprompt.example`.
2. Change the configuration of your client as below. Remove `LYNXPROMPT_TOKEN` and every other `LYNXPROMPT_` variable, because the new server uses the login from step 1.
3. Restart the client. The new server reads the login only when it starts.
4. The old token still works. If nothing else uses it, delete it in the settings of your LynxPrompt server.

Configured like this, the new server only searches and reads. To let an agent save items too, add `--write` after `mcp`.

**Claude Code**

```sh
# before
claude mcp add lynxprompt --scope user --env LYNXPROMPT_TOKEN=lp_... -- npx -y lynxprompt-mcp

# now
claude mcp remove lynxprompt --scope user
claude mcp add lynxprompt --scope user -- npx -y lynxprompt mcp
```

**Claude Desktop** (`claude_desktop_config.json`) and **Cursor** (`~/.cursor/mcp.json`)

```json
{ "mcpServers": { "lynxprompt": { "command": "npx", "args": ["-y", "lynxprompt-mcp"], "env": { "LYNXPROMPT_TOKEN": "lp_..." } } } }
```

becomes

```json
{ "mcpServers": { "lynxprompt": { "command": "npx", "args": ["-y", "lynxprompt", "mcp"] } } }
```

**VS Code** (`.vscode/mcp.json`): also remove the entry `lynxprompt-token` from `inputs`.

```json
{ "servers": { "lynxprompt": { "type": "stdio", "command": "npx", "args": ["-y", "lynxprompt", "mcp"] } } }
```

**Codex** (`~/.codex/config.toml`): also remove the line that starts with `env`.

```toml
[mcp_servers.lynxprompt]
command = "npx"
args = ["-y", "lynxprompt", "mcp"]
```

**Docker and HTTP**: the new server has no Docker image and no HTTP address. Remove the container, and let the client start `npx -y lynxprompt mcp` on its own machine, as in the examples above.

If you need the HTTP address, stay on version 4 of your own LynxPrompt server and pin the image `drumsergio/lynxprompt-mcp:v0.4.0`. The tag `latest` moves to 0.5.0, which only shows this message.

## Useful tools & discounts

- **[CashPilot](https://github.com/GeiserX/CashPilot)** — another project by the same author: a self-hosted dashboard that puts idle homelab hardware to work.
- More tools and discounts across GeiserX projects: **[geiserx.github.io/referrals](https://geiserx.github.io/referrals/)**.

<sub>Some links above may be affiliate links — if you use them, the author may earn a small commission at no extra cost to you. Direct support: [GitHub Sponsors](https://github.com/sponsors/geiserx) · [Buy Me a Coffee](https://www.buymeacoffee.com/geiser).</sub>

## License

[GPL-3.0-or-later](https://github.com/GeiserX/lynxprompt-mcp/blob/main/LICENSE)
