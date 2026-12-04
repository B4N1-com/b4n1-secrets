# b4n1-secrets — Node.js SDK

Sovereign offline vault: named secrets sealed in one committable file, with
per-key metadata, expiry and a closed/open lock model. Each key is encrypted
individually; opening the vault proves the passphrase before any value is
returned.

## Install

```bash
npm install b4n1-secrets
```

The package ships the engine for Linux x64/arm64, macOS x64/arm64 and Windows
x64. Point `B4N1SECRETS_BIN_PATH` at your own copy to use another build.

## Quick start

```js
const { SecretsClient } = require("b4n1-secrets");

const vault = new SecretsClient();

console.log(vault.version());

vault.set(".secrets", "API_KEY", "s3cr3t", { tags: ["prod"] });
console.log(vault.get(".secrets", "API_KEY"));

console.log(vault.list(".secrets"));   // names only
vault.close(".secrets");               // drop the key from memory
```

## API

| Method | Purpose |
|---|---|
| `version()` | engine version |
| `list(dir, meta?)` | key names, with metadata when `meta` is true |
| `get(dir, key)` | one value |
| `set(dir, key, value, opts?)` | create or replace a key (`force`, `tags`, `expiresEpoch`) |
| `remove(dir, key)` | delete one key |
| `close(dir)` | close the vault |
| `help()` | the engine's own usage text |

Every call shells out to the bundled engine, so a fix in the engine reaches this
wrapper without a new release.

## License

Business Source License 1.1 — see `LICENSE`. Binary use is covered by
`EULA.txt`, which ships inside the package.
