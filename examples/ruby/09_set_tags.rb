# b4n1-secrets example 9: set a secret with tags. No network.
require "tmpdir"
require_relative "../../sdks/ruby/lib/b4n1secrets"

client = B4n1Secrets::Client.new
d = Dir.mktmpdir
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
r = client.set(d, "tagged", "value", force: false)
# tags via run
B4n1Secrets.run("set", d, "tagged", "--value", "value", "--tags", "prod,api", "--force")
val = client.get(d, "tagged")
puts "get: #{val}"
raise "value mismatch" unless val.include?("value")
puts "OK"
