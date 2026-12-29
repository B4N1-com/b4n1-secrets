"""b4n1-secrets example 2: print the engine help. No network."""
import sys
sys.path.insert(0, "sdks/python")
from b4n1secrets import SecretsClient

client = SecretsClient()
h = client.help()
print("help length:", len(h))
assert len(h) > 0
print("OK")
