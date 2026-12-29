"""b4n1-secrets example 10: list secrets with metadata. No network."""
import sys, tempfile
sys.path.insert(0, "sdks/python")
from b4n1secrets import SecretsClient

client = SecretsClient()
d = tempfile.mkdtemp()
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
client.set(d, "meta_key", "metaval")
lst = client.list(d, meta=True)
print("list meta:", lst[:200])
print("OK")
