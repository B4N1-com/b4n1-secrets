require "open3"
require_relative "resolver"

module B4n1Secrets
  SDK_VERSION = "0.1.10"

  # RUBY_PLATFORM carries a version suffix on some hosts (`x86_64-linux-gnu`),
  # so it is matched as a prefix: an exact key missed every Linux gem and the
  # SDK fell back to a binary that is not on PATH.

  # Ruta del motor: B4N1_SECRETS_BIN (o el alias B4N1SECRETS_BIN_PATH) o el
  # asset del release, verificado y cacheado. Sin bin/ empotrado ni PATH.
  def self.binary_path
    B4n1SecretsResolver.binary_path
  end

  def self.run(*args)
    stdout, _stderr, _status = Open3.capture3(binary_path, *args)
    stdout
  end

  # Exit code + both streams: the caller decides what a failure means (§5).
  Result = Struct.new(:exit_code, :stdout, :stderr) do
    def ok? = exit_code.zero?
  end

  def self.capture(*args, stdin: nil)
    stdout, stderr, status = Open3.capture3(binary_path, *args, stdin_data: stdin.to_s)
    Result.new(status.exitstatus || -1, stdout, stderr)
  end

  class Client
    def initialize(binary_path = nil)
      @binary = binary_path || B4n1Secrets.binary_path
    end
    def version; B4n1Secrets.run("--version").strip; end
    def list(dir, meta = false)
      args = ["list", dir]
      args << "--meta" if meta
      B4n1Secrets.run(*args).strip
    end
    def get(dir, key); B4n1Secrets.run("get", dir, key).strip; end
    def close(dir); B4n1Secrets.run("close", dir).strip; end

    # The passphrase travels on stdin, never in argv (/proc/<pid>/cmdline is
    # world-readable). Both answers carry the exit code so a refusal is loud.
    def init(dir, passphrase) = B4n1Secrets.capture("init", dir, stdin: "#{passphrase}\n")
    def unlock(dir, passphrase) = B4n1Secrets.capture("unlock", dir, stdin: "#{passphrase}\n")

    def set(dir, key, value, force: false)
      args = ["set", dir, key, "--value", value]
      args << "--force" if force
      B4n1Secrets.capture(*args)
    end

    def remove(dir, key) = B4n1Secrets.capture("remove", dir, key)
  end
end