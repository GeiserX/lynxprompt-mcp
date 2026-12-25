# Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `LYNXPROMPT_TOKEN` | _(empty)_ | API token (`lp_...`) from Settings, API tokens. Every tool except `search_blueprints` needs it. Secret. |
| `LYNXPROMPT_URL` | `https://lynxprompt.com` | LynxPrompt instance URL. Must be `https://` unless the host is this machine, a private or tailnet address, a name without dots, or a name under `.localhost`, `.local`, `.lan`, `.internal`, `.home.arpa` or `.ts.net`. The hosted instance's former address, `https://lynxprompt.geiser.cloud`, is read as `https://lynxprompt.com`. The server sends the token only to this address and never follows a redirect; the error names the address to set instead. |
| `LYNXPROMPT_ALLOW_HTTP` | `false` | Allow an `http://` `LYNXPROMPT_URL` on any other host. The token then travels unencrypted. |
| `LYNXPROMPT_READ_ONLY` | `false` | `true` registers only the read tools: no create, update or delete. |
| `LYNXPROMPT_ALLOW_PUBLISH` | `false` | `true` lets the write tools publish. Otherwise they refuse `visibility: PUBLIC` and any update of a blueprint that is already public, unless that update makes it `PRIVATE` or `TEAM`. |
| `TRANSPORT` | _(empty = HTTP)_ | `stdio` for stdio. The npm package always uses stdio; the Docker image defaults to stdio. |
| `LISTEN_ADDR` | `127.0.0.1:8080` (Docker: `0.0.0.0:8080`) | HTTP listen address. |
| `MCP_AUTH_TOKEN` | _(empty)_ | Bearer token for the HTTP endpoint. Required, and at least 32 characters, when `LISTEN_ADDR` is not loopback. Generate one with `openssl rand -hex 32`. |
| `MCP_ALLOWED_ORIGINS` | _(empty)_ | Comma-separated origins, e.g. `https://app.example.com`, that pass the server's cross-origin check. Requests from any other origin get 403. This is not CORS: the server answers no preflight and sends no `Access-Control-*` headers, so a web page on another origin still cannot call it from a browser. Clients that are not browsers send no Origin and are unaffected. |

In HTTP mode they can also come from a `.env` file in the current folder (see `.env.example`). Variables already in the environment win, and other names in the file are ignored. If `LYNXPROMPT_TOKEN` is in the environment, set `LYNXPROMPT_URL` there too: the server does not start when only the file names another instance.

## HTTP endpoint

The HTTP server is stateless Streamable HTTP on `/mcp`. It rejects cross-site browser requests (403), bodies over 4 MiB (413) and, when `MCP_AUTH_TOKEN` is set, any request without `Authorization: Bearer <token>` (401). Point a client that accepts remote servers at it:

```json
{
  "mcpServers": {
    "lynxprompt": {
      "type": "http",
      "url": "http://127.0.0.1:8080/mcp",
      "headers": { "Authorization": "Bearer <your MCP_AUTH_TOKEN>" }
    }
  }
}
```

Claude Code: `claude mcp add --transport http lynxprompt http://127.0.0.1:8080/mcp --header "Authorization: Bearer <your MCP_AUTH_TOKEN>"`.

The stdio client snippets for Claude Code, Claude Desktop, Cursor, VS Code and Codex are in the [README](https://github.com/GeiserX/lynxprompt-mcp#install).
