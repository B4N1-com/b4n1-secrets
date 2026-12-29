# b4n1-secrets example 8: version check. No network.
require_relative "../../sdks/ruby/lib/b4n1secrets"

client = B4n1Secrets::Client.new
v = client.version
puts "binary version: #{v}"
raise "no version" if v.strip.empty?
puts "OK"
