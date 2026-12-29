"""b4n1-secrets example 3: init a vault in a temp dir. No network."""
import sys, tempfile, os
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
from b4n1secrets import SecretsClient

client = SecretsClient()
d = tempfile.mkdtemp()
r = client.init(d, "testpassphrase123")
print("init rc:", r.returncode)
assert r.returncode == 0
print("OK")
