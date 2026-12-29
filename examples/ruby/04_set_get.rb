# b4n1-secrets example 4: set and get a secret. No network.
require "tmpdir"
require_relative "../../sdks/ruby/lib/b4n1secrets"

client = B4n1Secrets::Client.new
d = Dir.mktmpdir
client.init(d, "testpassphrase123")
client.unlock(d, "testpassphrase123")
r = client.set(d, "mykey", "myvalue")
puts "set rc: #{r.exit_code}"
val = client.get(d, "mykey")
puts "get: #{val}"
raise "value mismatch" unless val.include?("myvalue")
puts "OK"
