"use strict";
const path = require("node:path");
const { SecretsClient } = require(path.join(__dirname, "../../sdks/node"));
const client = new SecretsClient();
const h = client.help();
console.log("help length:", h.length);
if (!h.trim()) throw new Error("empty help");
console.log("OK");
