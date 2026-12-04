require "open3"

module B4n1Secrets
  SDK_VERSION = "0.1.5"

  # RUBY_PLATFORM carries a version suffix on some hosts (`x86_64-linux-gnu`),
  # so it is matched as a prefix: an exact key missed every Linux gem and the
  # SDK fell back to a binary that is not on PATH.
  PLATFORM_BINARIES = [
    [/x86_64-linux/, "b4n1secrets-linux-amd64"],
    [/aarch64-linux|arm64-linux/, "b4n1secrets-linux-arm64"],
    [/x86_64-darwin/, "b4n1secrets-macos-x64"],
    [/arm64-darwin/, "b4n1secrets-macos-arm64"],
    [/mingw32|mswin/, "b4n1secrets-windows-amd64.exe"],
  ].freeze

  def self.binary_path
    override = ENV["B4N1SECRETS_BIN_PATH"]
    return override if override && !override.empty?
    return "b4n1secrets" unless defined?(RUBY_PLATFORM)

    match = PLATFORM_BINARIES.find { |pattern, _name| RUBY_PLATFORM.match?(pattern) }
    name = match && match[1]
    return name ? File.join(__dir__, "..", "bin", name) : "b4n1secrets"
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