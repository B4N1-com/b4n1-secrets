"""b4n1-secrets example 6: remove a secret. No network."""
import sys, tempfile
sys.path.insert(0, "sdks/python")
from b4n1secrets import SecretsClient

client = SecretsClient()
d = tempfile.mkdtemp()
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
client.set(d, "to_remove", "value")
r = client.remove(d, "to_remove")
print("remove rc:", r.returncode)
print("OK")
