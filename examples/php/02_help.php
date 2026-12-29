<?php
require __DIR__ . '/../../sdks/php/src/SecretsClient.php';
use B4N1\Secrets\SecretsClient;
$client = new SecretsClient();
$res = $client->runRaw(['--help']);
$h = trim($res['stdout'] . $res['stderr']);
echo "help length: " . strlen($h) . "\n";
if (strlen($h) === 0) throw new RuntimeException('empty help');
echo "OK\n";
