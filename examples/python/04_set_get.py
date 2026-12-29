"""b4n1-secrets example 4: set and get a secret. No network."""
import sys, os, tempfile
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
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
