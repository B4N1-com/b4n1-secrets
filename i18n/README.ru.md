<p align="center">
  <img src="../b4n1secrets_presentation.png" alt="B4N1 Secrets — Sovereign offline vault" width="100%">
</p>

# b4n1-secrets

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

> **📖 Полное руководство — [b4n1-com.github.io/b4n1-secrets](https://b4n1-com.github.io/b4n1-secrets/)** · офлайн, внутри двоичного файла: `b4n1-secrets docs`

> **Об уведомлении о вредоносном ПО в npm (OSV MAL-2026-22215):** это **ложное срабатывание**.
> Пакет — тонкая обёртка: без `postinstall`, без сети во время установки, а бинарный файл
> содержит правила обнаружения сканера, сработавшие по эвристике. Подробности, доказательства
> и поданные споры:
> [b4n1.com/en/blog/b4n1-audit-secrets-false-positive-malware](https://b4n1.com/en/blog/b4n1-audit-secrets-false-positive-malware/).

Суверенное автономное хранилище — зашифрованные секреты, подлежащие передаче.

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


**b4n1-secrets** — это автономное секретное хранилище, работающее в автономном режиме. Каждое значение шифруется индивидуально (XChaCha20-Poly1305 + Argon2id) и сохраняется в одном файле YAML (`secrets.enc.yaml`), который вы передаете в git. Парольная фраза никогда не затрагивает диск — она хранится только в оперативной памяти через демон, и `close` вытирает его.

Никакого SaaS. Никакого облака. Никакой телеметрии. Один собственный двоичный файл, семь SDK обертки.

## Установка — 7 реестров, 1 ядро

| Реестр | Язык | Упаковка | Команда |
|----------|----------|---------|---------|
| PyPI | Python 3.8+ | b4n1-secrets | `pip install b4n1-secrets` |
| npm | Node.js | b4n1-secrets | `npm install b4n1-secrets` |
| NuGet | .NET / C# | b4n1.secrets | `dotnet add package b4n1.secrets` |
| RubyGems | Ruby | b4n1-secrets | `gem install b4n1-secrets` |
| Packagist | PHP 7.4+ | b4n1/b4n1-secrets | `composer require b4n1/b4n1-secrets` |
| Go | Go 1.21+ | b4n1-secrets/СДКС/иди | `go get github.com/B4N1-com/b4n1-secrets/sdks/go` |
| Maven Центральный | Java 11+ | ком.b4n1:b4n1-secrets | `com.b4n1:b4n1-secrets:0.1.5` (там ожидается версия 0.1.10) |

Все пакеты используют одно и то же собственное ядро ​​(предварительно скомпилированное, компилятор не требуется). SDK представляют собой тонкие оболочки, которые порождают двоичный файл, загруженный с  GitHub выпущен при первом использовании и проверен на соответствие `SHA256SUMS`.

## Быстрый старт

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

## CLI Использование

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

## Конфигурация

 SDK автоматически разрешает собственный двоичный файл. Переопределить с помощью переменной среды:

```bash
export B4N1SECRETS_BIN_PATH=/path/to/b4n1secrets-linux-amd64
```

## Модель безопасности

- **mlock**: главный ключ заблокирован в оперативной памяти (не подлежит замене на диск).
- **Обнуление**: клавиши стираются при закрытии.
- **Шифрование по значению**: каждый секрет шифруется независимо.
- **`run` глагол**: секреты внедряются как переменные окружения дочерних процессов — никогда не проходят через стандартный вывод/терминал
- **Нет сети**: полностью автономный режим, без телеметрии, без облака.

## Поддержка платформы

| Платформа | Архитектуры |
|----------|---------------|
| Linux | x86_64, аарх64, x86 |
| macOS | x86_64, arm64 |
| Windows | х86_64, х86 |

## Лицензия

Лицензия Business Source 1.1 — см. ЛИЦЕНЗИЮ и EULA.текст.
