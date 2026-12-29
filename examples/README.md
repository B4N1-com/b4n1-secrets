# Examples — b4n1-secrets

Encrypted credential vault (XChaCha20-Poly1305 + Argon2id). The passphrase is
never stored and never passed in `argv`.

## 1. Create a vault and store a credential

```bash
b4n1-secrets init .secrets
b4n1-secrets set .secrets app/API_KEY
```

## 2. List what a vault holds (names only, never values)

```bash
b4n1-secrets list .secrets
```

## 3. Use a credential without writing it anywhere

```bash
b4n1-secrets run .secrets --secret API_KEY=app/API_KEY -- ./deploy.sh
```

`run` puts the value in the child's environment for the length of that process
and nothing else: no file, no shell history, no log line.

## 4. Verify a binary hook

```bash
b4n1-secrets hook .secrets -- ./service --check
```
