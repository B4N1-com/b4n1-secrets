package com.b4n1.secrets;

import java.io.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardCopyOption;

/**
 * b4n1-secrets SDK — sovereign offline vault, Java wrapper.
 *
 * The package ships the engine for each supported platform under bin/ and
 * resolves the one that matches this machine; the vault logic lives in that
 * binary. Every call carries the exit code, so a refusal is never silent.
 *
 * Override the engine with B4N1SECRETS_BIN_PATH.
 */
public class SecretsClient {

    public static final String SDK_VERSION = "0.1.10";

    private final String binary;

    public SecretsClient() { this.binary = getBinaryPath(); }
    public SecretsClient(String binaryPath) { this.binary = binaryPath; }

    /**
     * Ruta del motor: getBinaryPath sale de B4N1_&lt;CRATE&gt;_BIN (o su alias de
     * ruta) o del asset del release, verificado y cacheado. Sin bin/
     * empotrado ni adivinar por PATH.
     */
    public static String getBinaryPath() {
        return Resolver.resolve();
    }

        /** Outcome of one command: exit code, both streams. */
    public static final class Result {
        public final int exitCode;
        public final String stdout;
        public final String stderr;

        Result(int exitCode, String stdout, String stderr) {
            this.exitCode = exitCode;
            this.stdout = stdout;
            this.stderr = stderr;
        }

        public boolean ok() { return exitCode == 0; }
    }

    /**
     * Run one verb. {@code stdin} carries the passphrase for init/unlock: argv
     * is world-readable through /proc/&lt;pid&gt;/cmdline, stdin is not.
     */
    public Result runRaw(String stdin, String... args) throws IOException, InterruptedException {
        ProcessBuilder pb = new ProcessBuilder();
        pb.command(binary);
        for (String a : args) pb.command().add(a);
        Process p = pb.start();

        if (stdin != null) {
            try (Writer w = new OutputStreamWriter(p.getOutputStream(), StandardCharsets.UTF_8)) {
                w.write(stdin);
            }
        } else {
            p.getOutputStream().close();
        }

        String out = readAll(p.getInputStream());
        String err = readAll(p.getErrorStream());
        int code = p.waitFor();
        return new Result(code, out, err);
    }

    private static String readAll(InputStream in) throws IOException {
        StringBuilder sb = new StringBuilder();
        try (BufferedReader r = new BufferedReader(new InputStreamReader(in, StandardCharsets.UTF_8))) {
            String line;
            while ((line = r.readLine()) != null) sb.append(line).append('\n');
        }
        return sb.toString().trim();
    }

    private String text(String... args) throws IOException, InterruptedException {
        Result result = runRaw(null, args);
        if (!result.ok()) {
            String detail = result.stderr.isEmpty() ? result.stdout : result.stderr;
            throw new IllegalStateException(
                    "b4n1-secrets exit=" + result.exitCode + ": " + String.join(" ", args) + "\n" + detail);
        }
        return result.stdout;
    }

    public String version() throws Exception { return text("--version"); }

    public String list(String dir, boolean meta) throws Exception {
        return meta ? text("list", dir, "--meta") : text("list", dir);
    }

    public String get(String dir, String key) throws Exception { return text("get", dir, key); }

    public String close(String dir) throws Exception { return text("close", dir); }

    public Result init(String dir, String passphrase) throws Exception {
        return runRaw(passphrase + "\n", "init", dir);
    }

    public Result unlock(String dir, String passphrase) throws Exception {
        return runRaw(passphrase + "\n", "unlock", dir);
    }

    public Result set(String dir, String key, String value, boolean force) throws Exception {
        return force ? runRaw(null, "set", dir, key, "--value", value, "--force")
                     : runRaw(null, "set", dir, key, "--value", value);
    }

    public Result remove(String dir, String key) throws Exception {
        return runRaw(null, "remove", dir, key);
    }
}
