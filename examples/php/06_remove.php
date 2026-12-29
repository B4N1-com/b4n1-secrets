<?php
require __DIR__ . '/../../sdks/php/src/SecretsClient.php';
use B4N1\Secrets\SecretsClient;
$client = new SecretsClient();
$d = sys_get_temp_dir() . '/vault_' . uniqid();
$client->init($d, 'testpassphrase123');
$client->unlock($d, 'testpassphrase123');
$client->set($d, 'to_remove', 'value');
$res = $client->remove($d, 'to_remove');
echo "remove rc: " . $res['exit_code'] . "\n";
echo "OK\n";
