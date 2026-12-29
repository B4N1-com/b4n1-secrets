"""b4n1-secrets example 1: ask the engine its version. No network."""
import sys
sys.path.insert(0, "sdks/python")
from b4n1secrets import SecretsClient

client = SecretsClient()
print("version:", client.version())
assert client.version().strip()
print("OK")
