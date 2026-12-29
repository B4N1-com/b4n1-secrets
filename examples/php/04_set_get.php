<?php
require __DIR__ . '/../../sdks/php/src/SecretsClient.php';
use B4N1\Secrets\SecretsClient;
$client = new SecretsClient();
$d = sys_get_temp_dir() . '/vault_' . uniqid();
$client->init($d, 'testpassphrase123');
$client->unlock($d, 'testpassphrase123');
$res = $client->set($d, 'mykey', 'myvalue');
echo "set rc: " . $res['exit_code'] . "\n";
$val = $client->get($d, 'mykey');
echo "get: {$val}\n";
if (strpos($val, 'myvalue') === false) throw new RuntimeException('value mismatch');
echo "OK\n";
