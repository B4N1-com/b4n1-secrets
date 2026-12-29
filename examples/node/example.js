/**
 * b4n1-secrets: the SDK's surface, and its fail-loud contract without a vault.
 *
 * Creating a vault needs the owner's passphrase (typed, never scripted — §11.38),
 * so this example runs the half that is safe to run anywhere: the CLI surface
 * and the typed error a missing vault produces instead of an empty answer.
 */

"use strict";

const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");

const { SecretsClient } = require(path.join(__dirname, "../../sdks/node"));

const client = new SecretsClient();

const version = client.version();
if (!version) throw new Error("the binary did not report a version");

const help = client.help();
if (!help.includes("init")) throw new Error("the help does not list `init`");

const empty = fs.mkdtempSync(path.join(os.tmpdir(), "b4n1-secrets-node-"));
let code = "";
try {
  client.list(empty);
  throw new Error("listing a missing vault should have failed");
} catch (error) {
  code = String(error.message);
}
if (!code.includes("urn:b4n1:error:secrets:vault-missing")) {
  throw new Error(`expected a typed vault-missing error, got: ${code}`);
}

console.log("b4n1-secrets", version.split(/\s+/).pop(), "missing vault refused with a typed error");
