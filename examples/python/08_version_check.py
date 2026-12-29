"""b4n1-secrets example 8: version check. No network."""
import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
from b4n1secrets import SecretsClient, __version__

client = SecretsClient()
v = client.version()
print("SDK version:", __version__)
print("binary version:", v)
assert v.strip()
print("OK")
