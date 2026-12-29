"""b4n1-secrets example 4: set and get a secret. No network."""
import sys, tempfile
sys.path.insert(0, "sdks/python")
from b4n1secrets import SecretsClient

client = SecretsClient()
d = tempfile.mkdtemp()
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
r = client.set(d, "mykey", "myvalue")
print("set rc:", r.returncode)
val = client.get(d, "mykey")
print("get:", val)
assert "myvalue" in val
print("OK")
