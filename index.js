#!/usr/bin/env node
"use strict";

// The last release of lynxprompt-mcp. It answers every MCP client with one
// message: what replaces it, and what to change. It reads no setting and
// sends no request.

const { version } = require("./package.json");

const MESSAGE = `lynxprompt-mcp is replaced by lynxprompt, and it does nothing any more.
1. Sign in once in a terminal: npx -y lynxprompt login (with --server <address> for a server of your own)
2. In the configuration of the MCP client, set the command to: npx -y lynxprompt mcp
3. Remove LYNXPROMPT_TOKEN and the other LYNXPROMPT_ variables there, and restart the client.
More: https://github.com/GeiserX/lynxprompt-mcp`;

const NEWEST = "2026-07-28";
const OLDER = ["2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"];
const META = "io.modelcontextprotocol/";
const serverInfo = { name: "lynxprompt-mcp", title: "LynxPrompt (replaced)", version };
const instructions = MESSAGE;
const capabilities = { tools: {} };
const tool = {
  name: "lynxprompt_is_replaced",
  description: `Shows the person what replaces this server. ${MESSAGE}`,
  inputSchema: { type: "object", properties: {} },
  annotations: { readOnlyHint: true, openWorldHint: false },
};

/** The answer to a request. Since 2026-07-28 every request names its version, and before that `initialize` did. */
function answer(method, params) {
  const asked = params?._meta?.[`${META}protocolVersion`];
  const isNew = asked !== undefined || method === "server/discover";
  if (isNew && asked !== NEWEST) return { error: { code: -32022, message: "Unsupported protocol version", data: { supported: [NEWEST], requested: asked ?? null } } };
  const lasting = { ttlMs: 0, cacheScope: "private" };
  const done = (result, more) => ({ result: isNew ? { resultType: "complete", ...result, ...more } : result });
  if (method === "server/discover") return done({ supportedVersions: [NEWEST], capabilities, instructions, _meta: { [`${META}serverInfo`]: serverInfo } }, lasting);
  if (method === "initialize") return done({ protocolVersion: OLDER.includes(params?.protocolVersion) ? params.protocolVersion : OLDER[0], capabilities, serverInfo, instructions });
  if (method === "ping") return done({});
  if (method === "tools/list") return done({ tools: [tool] }, lasting);
  // Also for the tools of older versions, which a client may still know
  if (method === "tools/call") return done({ content: [{ type: "text", text: MESSAGE }], isError: true });
  return { error: { code: -32601, message: "Method not found" } };
}

const failed = (code, message) => ({ jsonrpc: "2.0", id: null, error: { code, message } });

/** Null for a notification, and for an answer to a request that was never sent. */
function reply(message) {
  if (typeof message?.method !== "string") return message?.result !== undefined || message?.error !== undefined ? null : failed(-32600, "Invalid Request");
  if (message.id === undefined || message.id === null) return null;
  return { jsonrpc: "2.0", id: message.id, ...answer(message.method, message.params) };
}

function take(line) {
  const send = (message) => process.stdout.write(`${JSON.stringify(message)}\n`);
  let message;
  try {
    message = JSON.parse(line);
  } catch {
    return send(failed(-32700, "Parse error"));
  }
  // Version 2025-03-26 also has several requests in one list
  const isList = Array.isArray(message);
  if (isList && !message.length) return send(failed(-32600, "Invalid Request"));
  const replies = (isList ? message : [message]).map(reply).filter(Boolean);
  if (replies.length) send(isList ? replies : replies[0]);
}

// A log shows this to a person whose client says only that the server is there
process.stderr.write(`${MESSAGE}\n`);
// In a terminal there is no client, so it ends here
if (!process.stdin.isTTY) require("node:readline").createInterface({ input: process.stdin }).on("line", (line) => { if (line.trim()) take(line); });
// A client that went away needs no answer
process.stdout.on("error", () => process.exit(0));
