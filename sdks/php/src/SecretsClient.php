<?php

declare(strict_types=1);

namespace B4N1\Secrets;

/**
 * b4n1-secrets SDK — sovereign offline vault, PHP wrapper.
 *
 * The package ships the engine for each supported platform under bin/ and
 * resolves the one that matches this machine; the vault logic lives in that
 * binary. Every call returns the exit code, so a refusal is never silent.
 *
 *   require 'vendor/autoload.php';
 *   $client = new B4N1\Secrets\SecretsClient();
 *   echo $client->version();
 *
 * Override the engine with B4N1SECRETS_BIN_PATH.
 */
class SecretsClient
{
    public const SDK_VERSION = '0.1.5';

    private const BINARIES = [
        'Linux-x86_64' => 'b4n1secrets-linux-amd64',
        'Linux-aarch64' => 'b4n1secrets-linux-arm64',
        'Darwin-x86_64' => 'b4n1secrets-macos-x64',
        'Darwin-arm64' => 'b4n1secrets-macos-arm64',
        'Windows-AMD64' => 'b4n1secrets-windows-amd64.exe',
    ];

    private string $binary;

    public function __construct(?string $binaryPath = null)
    {
        $this->binary = $binaryPath ?? self::getBinaryPath();
    }

    public static function getBinaryPath(): string
    {
        $override = getenv('B4N1SECRETS_BIN_PATH');
        if ($override !== false && $override !== '') {
            return $override;
        }

        $name = self::BINARIES[PHP_OS_FAMILY . '-' . php_uname('m')] ?? null;
        if ($name !== null) {
            $bundled = __DIR__ . '/../bin/' . $name;
            if (is_file($bundled) && is_executable($bundled)) {
                return $bundled;
            }
        }

        return 'b4n1secrets';
    }

    /**
     * Run one verb. $stdin carries the passphrase for init/unlock: argv is
     * world-readable through /proc/<pid>/cmdline, stdin is not.
     *
     * @return array{exit_code:int, stdout:string, stderr:string, ok:bool}
     */
    public function runRaw(array $args, ?string $stdin = null): array
    {
        $cmd = [$this->binary, ...$args];
        $process = proc_open($cmd, [
            0 => $stdin === null ? ['file', '/dev/null', 'r'] : ['pipe', 'r'],
            1 => ['pipe', 'w'],
            2 => ['pipe', 'w'],
        ], $pipes);

        if (!is_resource($process)) {
            throw new \RuntimeException('b4n1-secrets engine could not be started: ' . $this->binary);
        }

        if ($stdin !== null) {
            fwrite($pipes[0], $stdin);
            fclose($pipes[0]);
        }

        $stdout = stream_get_contents($pipes[1]) ?: '';
        $stderr = stream_get_contents($pipes[2]) ?: '';
        fclose($pipes[1]);
        fclose($pipes[2]);
        $code = proc_close($process);

        return ['exit_code' => $code, 'stdout' => $stdout, 'stderr' => $stderr, 'ok' => $code === 0];
    }

    private function text(array $args): string
    {
        $result = $this->runRaw($args);
        if (!$result['ok']) {
            $detail = trim($result['stderr']) !== '' ? trim($result['stderr']) : trim($result['stdout']);
            throw new \RuntimeException('b4n1-secrets exit=' . $result['exit_code'] . ': ' . implode(' ', $args) . "\n" . $detail);
        }

        return trim($result['stdout']);
    }

    public function version(): string { return $this->text(['--version']); }

    public function list(string $dir, bool $meta = false): string
    {
        $args = ['list', $dir];
        if ($meta) {
            $args[] = '--meta';
        }
        return $this->text($args);
    }

    public function get(string $dir, string $key): string { return $this->text(['get', $dir, $key]); }

    public function close(string $dir): string { return $this->text(['close', $dir]); }

    public function init(string $dir, string $passphrase): array
    {
        return $this->runRaw(['init', $dir], $passphrase . "\n");
    }

    public function unlock(string $dir, string $passphrase): array
    {
        return $this->runRaw(['unlock', $dir], $passphrase . "\n");
    }

    public function set(string $dir, string $key, string $value, bool $force = false): array
    {
        $args = ['set', $dir, $key, '--value', $value];
        if ($force) {
            $args[] = '--force';
        }
        return $this->runRaw($args);
    }

    public function remove(string $dir, string $key): array
    {
        return $this->runRaw(['remove', $dir, $key]);
    }
}
