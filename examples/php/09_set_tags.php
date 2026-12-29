<?php
require __DIR__ . '/../../sdks/php/src/SecretsClient.php';
use B4N1\Secrets\SecretsClient;
$client = new SecretsClient();
$d = sys_get_temp_dir() . '/vault_' . uniqid();
$client->init($d, 'testpassphrase123');
$client->unlock($d, 'testpassphrase123');
$res = $client->set($d, 'tagged', 'value', false);
// set with tags via runRaw
$client->runRaw(['set', $d, 'tagged', '--value', 'value', '--tags', 'prod,api', '--force']);
$val = $client->get($d, 'tagged');
echo "get: {$val}\n";
if (strpos($val, 'value') === false) throw new RuntimeException('value mismatch');
echo "OK\n";
