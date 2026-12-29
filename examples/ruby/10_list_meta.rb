# b4n1-secrets example 10: list secrets with metadata. No network.
require "tmpdir"
require_relative "../../sdks/ruby/lib/b4n1secrets"

client = B4n1Secrets::Client.new
d = Dir.mktmpdir
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
client.set(d, "meta_key", "metaval")
lst = client.list(d, meta: true)
puts "list meta: #{lst[0, 200]}"
puts "OK"
