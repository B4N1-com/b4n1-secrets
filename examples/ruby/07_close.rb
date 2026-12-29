# b4n1-secrets example 7: close a vault. No network.
require "tmpdir"
require_relative "../../sdks/ruby/lib/b4n1secrets"

client = B4n1Secrets::Client.new
d = Dir.mktmpdir
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
r = client.close(d)
puts "close: #{r}"
puts "OK"
