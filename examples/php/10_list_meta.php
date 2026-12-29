<?php
require __DIR__ . '/../../sdks/php/src/SecretsClient.php';
use B4N1\Secrets\SecretsClient;
$client = new SecretsClient();
$d = sys_get_temp_dir() . '/vault_' . uniqid();
$client->init($d, 'testpassphrase123');
$client->unlock($d, 'testpassphrase123');
$client->set($d, 'meta_key', 'metaval');
$lst = $client->list($d, true);
echo "list meta: " . substr($lst, 0, 200) . "\n";
echo "OK\n";
