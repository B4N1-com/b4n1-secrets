"""b4n1-secrets: init a vault, set one secret, read it back. Offline."""

import tempfile

from b4n1secrets import SecretsClient

root = tempfile.mkdtemp(prefix="b4n1secrets-example-")
client = SecretsClient()

assert client.init(root, "example-passphrase").returncode == 0
assert client.unlock(root, "example-passphrase").returncode == 0
assert client.set(root, "GREETING", "hello").returncode == 0
assert client.get(root, "GREETING") == "hello"
assert client.close(root).returncode == 0

print("b4n1-secrets vault round-trip OK")
