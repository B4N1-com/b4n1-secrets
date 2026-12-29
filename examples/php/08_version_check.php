<?php
require __DIR__ . '/../../sdks/php/src/SecretsClient.php';
use B4N1\Secrets\SecretsClient;
$client = new SecretsClient();
$v = trim($client->version());
echo "binary version: {$v}\n";
if ($v === '') throw new RuntimeException('no version');
echo "OK\n";
