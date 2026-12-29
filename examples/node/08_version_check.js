"use strict";
const path = require("node:path");
const { SecretsClient } = require(path.join(__dirname, "../../sdks/node"));
const client = new SecretsClient();
const v = client.version().trim();
console.log("binary version:", v);
if (!v) throw new Error("no version");
console.log("OK");
