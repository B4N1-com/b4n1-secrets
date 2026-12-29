<?php
require __DIR__ . '/../../sdks/php/src/SecretsClient.php';
use B4N1\Secrets\SecretsClient;
$client = new SecretsClient();
$d = sys_get_temp_dir() . '/vault_' . uniqid();
$client->init($d, 'testpassphrase123');
$client->unlock($d, 'testpassphrase123');
$client->set($d, 'key1', 'val1');
$client->set($d, 'key2', 'val2');
$lst = $client->list($d);
echo "list: " . substr($lst, 0, 200) . "\n";
if (strpos($lst, 'key1') === false && strpos($lst, 'key2') === false) throw new RuntimeException('keys missing');
echo "OK\n";
