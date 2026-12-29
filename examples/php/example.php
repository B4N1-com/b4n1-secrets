<?php

declare(strict_types=1);

// b4n1-secrets: init a vault, set one secret, read it back. Offline.
//
// The passphrase here is a throwaway for a temp directory: a real vault's
// passphrase belongs to its owner and is never scripted.

require __DIR__ . '/../../sdks/php/src/SecretsClient.php';

$root = sys_get_temp_dir() . '/b4n1secrets-php-' . bin2hex(random_bytes(6));
$client = new B4N1\Secrets\SecretsClient();

foreach (['init', 'unlock'] as $verb) {
    $result = $client->{$verb}($root, 'example-passphrase');
    if (!$result['ok']) {
        throw new RuntimeException("$verb failed: " . trim($result['stderr']));
    }
}

$set = $client->set($root, 'GREETING', 'hello');
if (!$set['ok']) {
    throw new RuntimeException('set failed: ' . trim($set['stderr']));
}
if ($client->get($root, 'GREETING') !== 'hello') {
    throw new RuntimeException('get returned the wrong value');
}

$client->close($root);

echo 'b4n1-secrets ', B4N1\Secrets\SecretsClient::SDK_VERSION, " vault round-trip OK\n";
