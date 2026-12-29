<?php
require __DIR__ . '/../../sdks/php/src/SecretsClient.php';
use B4N1\Secrets\SecretsClient;
$client = new SecretsClient();
$d = sys_get_temp_dir() . '/vault_' . uniqid();
$client->init($d, 'testpassphrase123');
$client->unlock($d, 'testpassphrase123');
$r = $client->close($d);
echo "close: {$r}\n";
echo "OK\n";
