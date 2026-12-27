"use strict";

const assert = require("node:assert/strict");
const { spawn } = require("node:child_process");
const { test } = require("node:test");

const { version } = require("./package.json");
// The new server reads the login when it starts, so the login comes before the restart
const WORDS = /npx -y lynxprompt login[^]*npx -y lynxprompt mcp[^]*restart/;
const modern = { _meta: { "io.modelcontextprotocol/protocolVersion": "2026-07-28", "io.modelcontextprotocol/clientCapabilities": {} } };

/** Sends the lines, closes the input, and waits for the end. */
function run(lines, env = {}) {
  const child = spawn(process.execPath, [require.resolve("./index.js")], { env: { PATH: process.env.PATH, ...env } });
  let [out, err] = ["", ""];
  child.stdout.on("data", (d) => (out += d));
  child.stderr.on("data", (d) => (err += d));
  child.stdin.end(lines.map((l) => (typeof l === "string" ? l : JSON.stringify({ jsonrpc: "2.0", ...l })) + "\n").join(""));
  return new Promise((done) => child.on("close", (code) => done({ code, err, answers: out.split("\n").filter(Boolean).map((l) => JSON.parse(l)) })));
}

test("a client with initialize gets the message, and the program ends with its input", async () => {
  for (const [asked, given] of [["2025-06-18", "2025-06-18"], ["2024-11-05", "2024-11-05"], ["1999-01-01", "2025-11-25"]]) {
    const { code, answers } = await run([
      { id: 1, method: "initialize", params: { protocolVersion: asked, capabilities: {}, clientInfo: { name: "t", version: "1" } } },
      { method: "notifications/initialized" },
      { id: "two", method: "tools/list" },
      { id: 3, method: "tools/call", params: { name: "lynxprompt_is_replaced", arguments: {} } },
      { id: 4, method: "tools/call", params: { name: "search_blueprints", arguments: { query: "x" } } },
      { id: 5, method: "ping" },
      { id: 6, method: "resources/list" },
    ]);
    assert.equal(code, 0);
    assert.deepEqual(answers.map((a) => a.id), [1, "two", 3, 4, 5, 6]);
    const [first, list, call, old, ping, none] = answers;
    assert.equal(first.result.protocolVersion, given);
    assert.equal(first.result.serverInfo.version, version);
    assert.match(first.result.instructions, WORDS);
    assert.equal(list.result.tools.length, 1);
    assert.match(list.result.tools[0].description, WORDS);
    for (const { result } of [call, old]) assert.match(result.content[0].text, WORDS);
    assert.deepEqual(ping.result, {});
    assert.equal(none.error.code, -32601);
    assert.ok(answers.every((a) => a.result?.resultType === undefined));
  }
});

test("a client of 2026-07-28 gets the message", async () => {
  const { answers } = await run([
    { id: 1, method: "server/discover", params: modern },
    { id: 2, method: "tools/list", params: modern },
    { id: 3, method: "tools/call", params: { ...modern, name: "x" } },
    { id: 4, method: "tools/list", params: { _meta: { "io.modelcontextprotocol/protocolVersion": "2030-01-01" } } },
  ]);
  assert.deepEqual(answers[0].result.supportedVersions, ["2026-07-28"]);
  assert.match(answers[0].result.instructions, WORDS);
  assert.ok(answers.slice(0, 3).every((a) => a.result.resultType === "complete"));
  assert.ok(answers.slice(0, 2).every((a) => a.result.ttlMs === 0));
  assert.match(answers[2].result.content[0].text, WORDS);
  assert.deepEqual([answers[3].error.code, answers[3].error.data.supported], [-32022, ["2026-07-28"]]);
});

test("lines that are no request get an error, and do not stop it", async () => {
  const { code, answers } = await run(["{", "", "null", "7", "[]", "{}", "[1,{}]", '{"id":1,"result":{}}', '{"id":1,"error":{}}', '{"method":"notifications/initialized"}', { id: 2, method: "ping" }, { id: 3, method: "tools/list", params: null }]);
  assert.equal(code, 0);
  const invalid = { jsonrpc: "2.0", id: null, error: { code: -32600, message: "Invalid Request" } };
  assert.equal(answers[0].error.code, -32700);
  assert.deepEqual(answers.slice(1, 6), [invalid, invalid, invalid, invalid, [invalid, invalid]]);
  assert.deepEqual(answers.slice(6).map((a) => a.id), [2, 3]);
});

test("several requests in one list get one list of answers", async () => {
  const one = (id, method) => ({ jsonrpc: "2.0", id, method });
  const { answers } = await run([JSON.stringify([one(1, "tools/list"), { jsonrpc: "2.0", method: "notifications/initialized" }, one(2, "ping")])]);
  assert.equal(answers.length, 1);
  assert.deepEqual(answers[0].map((a) => [a.jsonrpc, a.id]), [["2.0", 1], ["2.0", 2]]);
  assert.match(answers[0][0].result.tools[0].description, WORDS);
});

test("a TRANSPORT that is meant for another program changes nothing", async () => {
  const { answers } = await run([{ id: 1, method: "tools/list" }], { TRANSPORT: "http" });
  assert.match(answers[0].result.tools[0].description, WORDS);
});

test("without a client it says the same and ends", async () => {
  const { code, err, answers } = await run([]);
  assert.equal(code, 0);
  assert.match(err, WORDS);
  assert.deepEqual(answers, []);
});
