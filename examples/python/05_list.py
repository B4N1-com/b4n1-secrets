"""b4n1-secrets example 5: list secrets in a vault. No network."""
import sys, os, tempfile
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
from b4n1secrets import SecretsClient

client = SecretsClient()
d = tempfile.mkdtemp()
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
client.set(d, "key1", "val1")
client.set(d, "key2", "val2")
lst = client.list(d)
print("list:", lst[:200])
assert "key1" in lst or "key2" in lst
print("OK")
