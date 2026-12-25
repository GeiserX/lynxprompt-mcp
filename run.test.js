"use strict";

// node --test run.test.js (no network: a stub stands in for the installer)
const test = require("node:test");
const assert = require("node:assert");
const { spawnSync } = require("child_process");
const fs = require("fs");
const os = require("os");
const path = require("path");

test("run.js starts the server with TRANSPORT=stdio and no other spelling", () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "lynxprompt-run-"));
  try {
    fs.copyFileSync(path.join(__dirname, "run.js"), path.join(dir, "run.js"));
    // The "binary" is node itself, which prints the variables it was given.
    fs.writeFileSync(
      path.join(dir, "postinstall.js"),
      "exports.install = async () => process.execPath;\n"
    );
    const print =
      "JSON.stringify(Object.entries(process.env).filter(([k]) => /^(transport|keep_me)$/i.test(k)).sort())";
    const env = { ...process.env, transport: "http", Transport: "http", KEEP_ME: "1" };
    const r = spawnSync(process.execPath, [path.join(dir, "run.js"), "-p", print], { env, encoding: "utf8" });
    assert.strictEqual(r.status, 0, r.stderr);
    assert.deepStrictEqual(JSON.parse(r.stdout), [["KEEP_ME", "1"], ["TRANSPORT", "stdio"]]);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});
