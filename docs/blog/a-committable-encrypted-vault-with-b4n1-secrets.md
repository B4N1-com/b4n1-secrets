---
title: "An Encrypted Vault You Can Commit to Git — b4n1-secrets"
slug: a-committable-encrypted-vault-with-b4n1-secrets
summary: "b4n1-secrets keeps named secrets in one encrypted YAML file that is safe to commit. A real run installed the Python SDK (pip install b4n1-secrets), created a vault, stored and read a key, printed its sha256 fingerprint, passed a keys.lock check, then changed the value and watched the drift check exit 5 with the old and new fingerprints. The vault file contains no plaintext."
language: en
author: b4n1
status: published
date_posted: 2026-12-22
tags: [b4n1-secrets, vault, encryption, git, python]
---

# An Encrypted Vault You Can Commit to Git

Every team needs a place for API keys. A `.env` file is not committed; a hosted vault needs an account and the network. `b4n1-secrets` is a local alternative: one encrypted file per project, committable to git, opened with a passphrase only when needed.

```bash
pip install b4n1-secrets
```

The package is a thin client over a precompiled engine for your platform. It resolves the engine and checks its SHA-256. There is nothing to compile. `B4N1SECRETS_BIN_PATH` points it at a local copy if you keep one.

## A vault, one key, read back

Resolve the engine once and run the basic flow:

```bash
BIN=$(python -c "from b4n1secrets import get_b4n1secrets_binary; print(get_b4n1secrets_binary())")
P='a long demo passphrase 123'

printf '%s\n' "$P" | "$BIN" init vault
printf '%s\n' "$P" | "$BIN" unlock vault >/dev/null
"$BIN" set vault app/API_KEY --value 'demo-value-not-a-real-key' --tags prod
"$BIN" get vault app/API_KEY
"$BIN" list vault
```

Real output from this machine:

```text
vault creado: vault/secrets.enc.yaml
(passphrase guardada en nada: nunca se persiste)
set app/API_KEY
demo-value-not-a-real-key
app/API_KEY	expira: nunca	prod
```

`init` reads the passphrase from stdin, never from an argument, so it does not land in your shell history. `unlock` derives the key, keeps it in memory, and returns. `set` seals one value. `get` prints one value. `list` prints names, expiry and tags — never values.

The vault is a single file, `vault/secrets.enc.yaml`. Each entry is encrypted on its own with XChaCha20-Poly1305, and the key is derived from the passphrase with Argon2id. The passphrase itself is not stored; `close` wipes the key from memory.

## The sha256 fingerprint, and the drift check with exit 5

A fingerprint is the sha256 of the value, truncated to 16 hex characters. It is safe to commit: you track that a key exists and when it changes, without publishing the value. `manifest` writes one `app/KEY  <fingerprint>` line per entry:

```bash
"$BIN" fingerprint vault app/API_KEY
"$BIN" manifest vault > keys.lock
"$BIN" check vault --manifest keys.lock
```

Real output from this machine:

```text
1803387a9b7d7fbc
ok       app/API_KEY
```

Now rotate the value and run the same check against the committed manifest:

```bash
"$BIN" set vault app/API_KEY --value 'rotated-value-000' --tags prod --force
"$BIN" check vault --manifest keys.lock
```

Real output from this machine (exit code `5`):

```text
CHANGED  app/API_KEY  fijada=1803387a9b7d7fbc ahora=7488859d2b5800cc
urn:b4n1:error:secrets:drift — deriva de claves: 1 clave(s) con deriva respecto a keys.lock
```

The check names the key that changed, the pinned fingerprint and the current one. It also fails when a pinned key is missing from the vault. Commit `secrets.enc.yaml` and `keys.lock`; the passphrase travels through whatever channel you already trust for credentials.

## The exact steps to copy

Install the SDK, build a vault, read the value, pin the fingerprint, then prove that a changed value fails the drift gate with exit code `5`:

```bash
set -e

python3 -m venv .venv && . .venv/bin/activate
pip install --quiet b4n1-secrets

BIN=$(python -c "from b4n1secrets import get_b4n1secrets_binary; print(get_b4n1secrets_binary())")
P='a long demo passphrase 123'
rm -rf vault keys.lock

printf '%s\n' "$P" | "$BIN" init vault
printf '%s\n' "$P" | "$BIN" unlock vault >/dev/null
"$BIN" set vault app/API_KEY --value 'demo-value-not-a-real-key' --tags prod
"$BIN" get vault app/API_KEY
"$BIN" list vault
"$BIN" fingerprint vault app/API_KEY
"$BIN" manifest vault > keys.lock
"$BIN" check vault --manifest keys.lock

"$BIN" set vault app/API_KEY --value 'rotated-value-000' --tags prod --force
set +e
"$BIN" check vault --manifest keys.lock
code=$?
set -e
echo "drift exit: $code"

if grep -q 'demo-value-not-a-real-key' vault/secrets.enc.yaml; then
  echo "LEAK: plaintext in vault file"; exit 1
else
  echo "plaintext in vault file: none"
fi
"$BIN" close vault
```

What this run printed on this machine (exit code `0`):

```text
vault creado: vault/secrets.enc.yaml
(passphrase guardada en nada: nunca se persiste)
set app/API_KEY
demo-value-not-a-real-key
app/API_KEY	expira: nunca	prod

1803387a9b7d7fbc
ok       app/API_KEY

set app/API_KEY
CHANGED  app/API_KEY  fijada=1803387a9b7d7fbc ahora=7488859d2b5800cc
urn:b4n1:error:secrets:drift — deriva de claves: 1 clave(s) con deriva respecto a keys.lock
drift exit: 5
plaintext in vault file: none
closed
```

After `close`, `get` exits `1` until the next `unlock`: the key is gone from memory.

## Why it is better

- **Committable by design.** Ciphertext for every value lives in YAML; you can version it next to the code, review changes and know when a key rotated.
- **Per-value encryption.** One secret is sealed independently, so sharing or rotating one entry does not touch the others.
- **Fingerprints you can publish.** A 16-hex sha256 per value lets you commit `keys.lock` and let `check --manifest` fail on drift instead of trusting a human to notice a silent change.
- **Inject without printing.** `run` puts secrets into a child process's environment, so a value never crosses stdout, a log file or your terminal scroll-back.
- **No hosted service, no cloud, no telemetry, no network.** Everything runs locally.
- **Seven SDKs, one engine.** Python, Node.js, Ruby, PHP, Java, .NET and Go.

## How to check it yourself

```bash
python3 -m venv .venv && . .venv/bin/activate
pip install b4n1-secrets
python -c "from b4n1secrets import get_b4n1secrets_binary; print(get_b4n1secrets_binary())"
```

What to expect: the printed path is the resolved engine. The copy block above finishes with `drift exit: 5` and `plaintext in vault file: none`. Repeat `get` with a wrong passphrase and it must fail instead of returning anything.

The manual ships inside the engine and works offline:

```bash
"$BIN" docs --list
"$BIN" docs --section quickstart
```

Exit codes: `0` ok, `1` usage or signature error, `2` key expired or not found, `3` passphrase too weak, `4` corrupt vault, and `5` from `check` when a key drifted from the manifest.

The full manual lives at [b4n1-com.github.io/b4n1-secrets](https://b4n1-com.github.io/b4n1-secrets/).

## License

Business Source License 1.1 (BUSL-1.1), with an EULA for the engine binary. Terms at [b4n1.com/licensing](https://b4n1.com/licensing).
