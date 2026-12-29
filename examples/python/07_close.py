"""b4n1-secrets example 7: close a vault. No network."""
import sys, tempfile
sys.path.insert(0, "sdks/python")
from b4n1secrets import SecretsClient

client = SecretsClient()
d = tempfile.mkdtemp()
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
r = client.close(d)
print("close rc:", r.returncode)
print("OK")
