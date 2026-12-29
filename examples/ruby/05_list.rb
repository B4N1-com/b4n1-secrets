# b4n1-secrets example 5: list secrets in a vault. No network.
require "tmpdir"
require_relative "../../sdks/ruby/lib/b4n1secrets"

client = B4n1Secrets::Client.new
d = Dir.mktmpdir
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
client.set(d, "key1", "val1")
client.set(d, "key2", "val2")
lst = client.list(d)
puts "list: #{lst[0, 200]}"
raise "keys missing" unless lst.include?("key1") || lst.include?("key2")
puts "OK"
