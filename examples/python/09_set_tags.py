"""b4n1-secrets example 9: set a secret with tags. No network."""
import sys, os, tempfile
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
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
