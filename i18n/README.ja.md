<p align="center">
  <img src="../b4n1secrets_presentation.png" alt="B4N1 Secrets — Sovereign offline vault" width="100%">
</p>

# b4n1-secrets

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

> **📖 完全なマニュアル — [b4n1-com.github.io/b4n1-secrets](https://b4n1-com.github.io/b4n1-secrets/)** · オフライン、バイナリ内: `b4n1-secrets docs`

> **npm マルウェアアドバイザリ (OSV MAL-2026-22215) について:** これは **誤検知**です。
> パッケージは薄いラッパーで、`postinstall` もインストール時のネットワーク通信もありません。
> バイナリにはスキャナーの検出ルールが含まれ、ヒューリスティックを誤作動させました。
> 詳細、証拠、提出した異議:
> [b4n1.com/en/blog/b4n1-audit-secrets-false-positive-malware](https://b4n1.com/en/blog/b4n1-audit-secrets-false-positive-malware/).

Sovereign Offline Vault — コミット可能な暗号化されたシークレット。

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-secrets.svg)](https://pypi.org/project/b4n1-secrets/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-secrets.svg)](https://pypi.org/project/b4n1-secrets/)
[![Pepy downloads](https://img.shields.io/pepy/dt/b4n1-secrets.svg)](https://pepy.tech/project/b4n1-secrets)
[![npm](https://img.shields.io/npm/v/b4n1-secrets.svg)](https://www.npmjs.com/package/b4n1-secrets)
[![npm downloads](https://img.shields.io/npm/dm/b4n1-secrets.svg)](https://www.npmjs.com/package/b4n1-secrets)
[![NuGet](https://img.shields.io/nuget/v/b4n1.secrets.svg)](https://www.nuget.org/packages/b4n1.secrets)
[![NuGet downloads](https://img.shields.io/nuget/dt/b4n1.secrets.svg)](https://www.nuget.org/packages/b4n1.secrets)
[![RubyGems](https://img.shields.io/gem/v/b4n1-secrets.svg)](https://rubygems.org/gems/b4n1-secrets)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-secrets.svg)](https://packagist.org/packages/b4n1/b4n1-secrets)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-secrets/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-secrets/sdks/go)


**b4n1-secrets** は、自己完結型のオフラインファーストの Secret Vault です。すべての値は個別に暗号化され (XChaCha20-Poly1305 + Argon2id)、単一の YAML ファイルに保存されます (`secrets.enc.yaml`) git にコミットします。パスフレーズはディスクに触れることはありません。デーモンを介して RAM 内にのみ存在します。 `close` それを拭きます。

SaaS はありません。雲はありません。テレメトリはありません。ネイティブ バイナリ 1 つ、ネイティブ バイナリ 7 つ SDK ラッパー。

## インストール — 7 レジストリ、1 コア

| レジストリ | 言語 | パッケージ | 指示 |
|----------|----------|---------|---------|
| PyPI | Python 3.8+ | b4n1-secrets | `pip install b4n1-secrets` |
| npm | Node.js | b4n1-secrets | `npm install b4n1-secrets` |
| NuGet | .NET / C# | b4n1.secrets | `dotnet add package b4n1.secrets` |
| RubyGems | Ruby | b4n1-secrets | `gem install b4n1-secrets` |
| Packagist | PHP 7.4+ | b4n1/b4n1-secrets | `composer require b4n1/b4n1-secrets` |
| Go | Go 1.21+ | b4n1-secrets/sdks/go | `go get github.com/B4N1-com/b4n1-secrets/sdks/go` |
| Maven 中央 | Java 11+ | コム。b4n1:b4n1-secrets | `com.b4n1:b4n1-secrets:0.1.5` (0.1.10は保留中です) |

すべてのパッケージは同じネイティブ コア (コンパイル済み、コンパイラーは不要) を使用します。 SDK は、からダウンロードされたバイナリを生成する薄いラッパーです。 GitHub 最初の使用時にリリースされ、その `SHA256SUMS`。

## クイックスタート

### Python
```python
from b4n1secrets import SecretsClient
client = SecretsClient()
print(client.version())
print(client.list(".secrets"))
```

### Node.js
```javascript
const { SecretsClient } = require('b4n1-secrets');
const client = new SecretsClient();
console.log(client.version());
```

### .NET / C#
```csharp
using B4N1.Secrets;
var client = new SecretsClient();
Console.WriteLine(client.Version());
```

### Ruby
```ruby
require 'b4n1secrets'
client = B4n1Secrets::Client.new
puts client.version
```

### PHP
```php
$client = new \B4N1\Secrets\SecretsClient();
echo $client->version();
```

### Go
```go
import b4n1secrets "github.com/B4N1-com/b4n1-secrets/sdks/go"
client := b4n1secrets.NewClient()
v, _ := client.Version()
fmt.Println(v)
```

## CLI 使用法

```bash
# Initialize a vault
echo "my-passphrase-12chars" | b4n1-secrets init .secrets

# Unlock (passphrase stays in RAM)
echo "my-passphrase-12chars" | b4n1-secrets unlock .secrets

# Set a secret
b4n1-secrets set .secrets app/API_KEY --value sk_live_... --tags prod

# Get a secret
b4n1-secrets get .secrets app/API_KEY

# List secrets (never shows values)
b4n1-secrets list .secrets

# Inject secret into a child process (never touches stdout)
b4n1-secrets run .secrets --secret API_KEY=app/API_KEY -- python my_agent.py

# Close (wipe from RAM)
b4n1-secrets close .secrets
```

## 構成

の SDK ネイティブバイナリを自動的に解決します。環境変数でオーバーライドします。

```bash
export B4N1SECRETS_BIN_PATH=/path/to/b4n1secrets-linux-amd64
```

## セキュリティモデル

- **mlock**: マスター キーは RAM にロックされています (ディスクに交換できません)
- **ゼロ化**: 閉じるときにキーが消去されます
- **値ごとの暗号化**: 各シークレットは個別に暗号化されます
- **`run` 動詞**: シークレットは子プロセスの環境変数として注入されます - stdout/ターミナルを決して通過しません
- **ネットワークなし**: 完全にオフライン、テレメトリ、クラウドなし

## プラットフォームのサポート

| プラットフォーム | アーキテクチャ |
|----------|---------------|
| Linux | x86_64、aarch64、x86 |
| macOS | x86_64、arm64 |
| Windows | x86_64、x86 |

## ライセンス

ビジネス ソース ライセンス 1.1 — 「ライセンス」および「ライセンス」を参照 EULA。TXT。
