"""b4n1-secrets example 2: print the engine help. No network."""
import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "sdks", "python"))
from b4n1secrets import SecretsClient

client = SecretsClient()
h = client.help()
print("help length:", len(h))
assert len(h) > 0
print("OK")
