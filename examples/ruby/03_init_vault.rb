# b4n1-secrets example 3: init a vault in a temp dir. No network.
require "tmpdir"
require_relative "../../sdks/ruby/lib/b4n1secrets"

client = B4n1Secrets::Client.new
d = Dir.mktmpdir
r = client.init(d, "testpassphrase123")
puts "init rc: #{r.exit_code}"
raise "init failed" unless r.ok?
puts "OK"
