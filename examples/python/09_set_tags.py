"""b4n1-secrets example 9: set a secret with tags. No network."""
import sys, tempfile
sys.path.insert(0, "sdks/python")
from b4n1secrets import SecretsClient

client = SecretsClient()
d = tempfile.mkdtemp()
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
r = client.set(d, "tagged", "value", tags=["prod", "api"])
print("set rc:", r.returncode)
val = client.get(d, "tagged")
print("get:", val)
assert "value" in val
print("OK")
