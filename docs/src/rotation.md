# Rotation and key tracking

A vault you cannot rotate is a vault whose passphrase is for life, and a
passphrase for life ends up written on a note. Three verbs fix that, and one of
them is also the answer to *"how do I know a key was not changed or deleted by
mistake?"*.

## `rekey` — change the passphrase

```bash
b4n1-secrets rekey <dir> --new-passphrase-env NEW_PASS   # recommended
b4n1-secrets rekey <dir>                                 # asks on stdin
```

It decrypts every value with the current key, builds a **new vault** (fresh
salt, default Argon2id parameters) and re-encrypts each value into it. The
write is atomic (temp file + rename), so a failure halfway leaves the old vault
intact — never a half-rotated one. The lock daemon is closed at the end because
it holds the *old* key in RAM.

Where the old passphrase comes from: the lock daemon if it is alive, or
`B4N1_SECRETS_PASSPHRASE` when you ask for it explicitly. It is never guessed.

`unlock` verifies the passphrase with a canary (it decrypts one existing entry)
before starting the daemon. A wrong passphrase is `wrong-master-key`, exit 1 —
it used to "unlock" and then fail every `get`, which made a healthy vault look
corrupt.

## `fingerprint` / `manifest` — the value's fingerprint

```bash
b4n1-secrets fingerprint <dir> app/KEY          # one key
b4n1-secrets manifest  <dir> [--prefix app]     # commit this
```

A fingerprint is the sha256 of the value, truncated to 16 hex characters. It
identifies **what the key is** without revealing it, so it is safe to commit:
what you track publicly is the fingerprint, never the value.

## `check` — did anything change?

```bash
b4n1-secrets check --manifest keys.lock <dir>
```

It compares every fingerprint in the manifest against the vault and fails with
exit `5`, naming the key, when:

- `CHANGED` — the key still exists but its value is not the one the manifest
  pinned (someone rewrote it);
- `MISSING` — the key is in the manifest and no longer in the vault (someone
  deleted it).

That is the accident detector: a wrong `set --force`, a from-scratch vault, a
`reset` and an "I'll just regenerate the key" all become a loud failure instead
of a silent behaviour change. A malformed manifest line is an error too, by line
number — a skipped line would be a key with no watch on it.

## `export` — take the values out

```bash
b4n1-secrets export <dir> > /run/secrets.export.json   # chmod it yourself
```

JSON with every key, its value, expiry and tags. This is the only command that
prints plaintext: it exists to migrate a vault (or to seed a new one) and it is
the operator's job to redirect it somewhere private and delete it afterwards.

## What to write down, and what never goes to git

- **Write down (on paper, offline): the master passphrase.** It is the only
  thing that cannot be recovered. The vault file is encrypted per value and the
  salt travels with it, so the same passphrase opens the same vault on another
  machine — but nothing opens it if the passphrase is lost.
- **Never commit: the passphrase, an exported JSON with values, or a private
  key in plain text.** Git keeps history of what you commit, so committing a
  secret publishes it forever, not just in the current revision.
- **You may commit: `secrets.enc.yaml` (ciphertext) and `keys.lock`
  (fingerprints).** Both are useful in history: `git log -p keys.lock` shows
  *when* a key's fingerprint changed, which is how a rotation or an accident is
  dated — and `git show <rev>:secrets.enc.yaml` recovers an **older ciphertext**
  if the current one is damaged. Neither one reveals a value, and git cannot
  recover a forgotten passphrase.

## Moving a vault to another machine

Two different things, and mixing them up is the usual mistake:

| Situation | What you do |
|---|---|
| Same repo, same project | Commit `secrets.enc.yaml`, `git pull` on the other machine, open it with **the same passphrase**. Nothing else. |
| Another vault already lives there (its own salt, its own passphrase) | A file cannot be merged: each vault has its own salt and each value is sealed with its own key. Use the encrypted package: `export` on one side, `import` on the other. |

```bash
# leaving
B4N1_EXPORT_PASSPHRASE='the package phrase' b4n1-secrets export .secrets > keys.b4n1pkg
# arriving (vault already open)
B4N1_EXPORT_PASSPHRASE='the package phrase' b4n1-secrets import .secrets keys.b4n1pkg
```

What the package carries is **ciphertext only** (Argon2id + XChaCha20-Poly1305,
AAD `b4n1-secrets-export-v1`), so there is nothing to shred afterwards and no
step where 86 values sit in a plaintext file. `import` refuses anything without
the `b4n1_export` field, so an old-style plaintext dump cannot be fed back in.
Imports never overwrite what already exists unless you pass `--force`.

The passphrase is **not** in the package and never travels with it: the phrase
that opens the package and the phrase that opens the destination vault are
independent (they may be the same, by choice).

## A service must start alone after a reboot

`unlock` needs a human. A service that signs licences cannot wait for one, so
`run` (and `verify`) accept the passphrase from the environment:

```bash
B4N1_SECRETS_PASSPHRASE_FILE=/home/you/.config/b4n1/vault.pass   # 0600
B4N1_SECRETS_PASSPHRASE=...                                      # or the value
```

With either, the key is derived **in-process** — no daemon, and the passphrase
never reaches a command line. This is a deliberate trade: on disk there is one
plaintext (the phrase file) instead of N keys, and only one thing to protect and
rotate. `verify` proves the file works before you depend on it, and answers by
counting entries it can decrypt: 0 readable is `wrong-master-key`, partial is
`corrupt-vault`. Neither is a quiet success.
