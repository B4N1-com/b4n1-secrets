const { execFileSync } = require("child_process");
const path = require("path");
const fs = require("fs");

const PLATFORMS = {
  "linux-x64": "b4n1secrets-linux-amd64",
  "linux-arm64": "b4n1secrets-linux-arm64",
  "darwin-x64": "b4n1secrets-macos-x64",
  "darwin-arm64": "b4n1secrets-macos-arm64",
  "win32-x64": "b4n1secrets-windows-amd64.exe",
};

function getBinaryPath() {
  if (process.env.B4N1_SECRETS_BIN) return process.env.B4N1_SECRETS_BIN;
  if (process.env.B4N1SECRETS_BIN_PATH) return process.env.B4N1SECRETS_BIN_PATH;
  const key = `${process.platform}-${process.arch}`;
  const name = PLATFORMS[key];
  if (!name) throw new Error(`Unsupported platform: ${key}`);
  // Sin motor empotrado: se resuelve del release del crate y se cachea (el
  // paquete es el SDK, no el binario). La resolucion es sincrona, asi que la
  // descarga corre en un hijo que ejecuta el resolver y devuelve la ruta.
  const __resolver = path.join(__dirname, "lib", "resolver.js");
  {
    const { execFileSync } = require("node:child_process");
    const script =
      `require(${JSON.stringify(__resolver)}).resolve()` +
      `.then((p) => process.stdout.write(p))` +
      `.catch((e) => { process.stderr.write(String(e.message || e)); process.exit(1); });`;
    try {
      return execFileSync(process.execPath, ["-e", script], { encoding: "utf8" }).trim();
    } catch (e) {
      throw new Error(String((e.stderr || e.message || e)).trim());
    }
  }

  // Sin bin/ empotrado no se adivina: o B4N1_<CRATE>_BIN/B4N1SECRETS_BINARY con
  // una ruta de verdad, o el asset descargado. Un nombre suelto resuelto por
  // PATH es un motor que nadie verifico.
  throw new Error(
    "b4n1-secrets engine not available. Set B4N1_SECRETS_BIN to an executable path."
  );
}

function run(...args) {
  const binary = getBinaryPath();
  return execFileSync(binary, args, { encoding: "utf-8" });
}

class SecretsClient {
  constructor(binaryPath) {
    this.binary = binaryPath || getBinaryPath();
  }
  version() { return run("--version").trim(); }
  list(dir, meta = false) {
    const args = ["list", dir];
    if (meta) args.push("--meta");
    return run(...args).trim();
  }
  get(dir, key) { return run("get", dir, key).trim(); }
  set(dir, key, value, opts = {}) {
    const args = ["set", dir, key, "--value", value];
    if (opts.expiresEpoch) args.push("--expires-epoch", String(opts.expiresEpoch));
    if (opts.tags) args.push("--tags", opts.tags.join(","));
    if (opts.force) args.push("--force");
    return run(...args).trim();
  }
  remove(dir, key) { return run("remove", dir, key).trim(); }
  close(dir) { return run("close", dir).trim(); }
  help() { return run("--help").trim(); }
}

module.exports = { SecretsClient, getBinaryPath, run };