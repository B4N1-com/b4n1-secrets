# b4n1-secrets example 2: print help. No network.
require_relative "../../sdks/ruby/lib/b4n1secrets"

h = B4n1Secrets.run("--help")
puts "help length: #{h.length}"
raise "empty help" if h.empty?
puts "OK"
