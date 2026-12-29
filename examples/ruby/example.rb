# frozen_string_literal: true

# b4n1-secrets: init a vault, set one secret, read it back. Offline.
#
# The passphrase here is a throwaway for a temp directory: a real vault's
# passphrase belongs to its owner and is never scripted.

require "tmpdir"
require_relative "../../sdks/ruby/lib/b4n1secrets"

Dir.mktmpdir("b4n1secrets-ruby-") do |root|
  client = B4n1Secrets::Client.new

  %w[init unlock].each do |verb|
    result = client.public_send(verb, root, "example-passphrase")
    raise "#{verb} failed (exit #{result.exit_code}): #{result.stderr}" unless result.ok?
  end

  set = client.set(root, "GREETING", "hello")
  raise "set failed (exit #{set.exit_code}): #{set.stderr}" unless set.ok?
  raise "get returned #{client.get(root, 'GREETING').inspect}" unless client.get(root, "GREETING") == "hello"

  client.close(root)

  puts "b4n1-secrets #{B4n1Secrets::SDK_VERSION} vault round-trip OK"
end
