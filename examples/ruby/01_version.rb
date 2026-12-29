# b4n1-secrets example 1: ask the engine its version. No network.
require_relative "../../sdks/ruby/lib/b4n1secrets"

client = B4n1Secrets::Client.new
version = client.version.strip
puts "version: #{version}"
raise "no version" if version.empty?
puts "OK"
