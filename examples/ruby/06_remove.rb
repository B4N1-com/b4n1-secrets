# b4n1-secrets example 6: remove a secret. No network.
require "tmpdir"
require_relative "../../sdks/ruby/lib/b4n1secrets"

client = B4n1Secrets::Client.new
d = Dir.mktmpdir
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
client.set(d, "to_remove", "value")
r = client.remove(d, "to_remove")
puts "remove rc: #{r.exit_code}"
puts "OK"
