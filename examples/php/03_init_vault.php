<?php
require __DIR__ . '/../../sdks/php/src/SecretsClient.php';
use B4N1\Secrets\SecretsClient;
$client = new SecretsClient();
$d = sys_get_temp_dir() . '/vault_' . uniqid();
$res = $client->init($d, 'testpassphrase123');
echo "init rc: " . $res['exit_code'] . "\n";
if ($res['exit_code'] !== 0) throw new RuntimeException('init failed');
echo "OK\n";
