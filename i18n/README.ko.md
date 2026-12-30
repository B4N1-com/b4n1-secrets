<p align="center">
  <img src="../b4n1secrets_presentation.png" alt="B4N1 Secrets — Sovereign offline vault" width="100%">
</p>

# b4n1-secrets

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

> **📖 전체 매뉴얼 — [b4n1-com.github.io/b4n1-secrets](https://b4n1-com.github.io/b4n1-secrets/)** · 오프라인, 바이너리 내부: `b4n1-secrets docs`

> **npm 멀웨어 권고 (OSV MAL-2026-22215)에 대하여:** 이것은 **오탐**입니다.
> 패키지는 얇은 래퍼로, `postinstall`도 설치 시 네트워크도 없으며, 바이너리에는 스캐너 탐지
> 규칙이 포함되어 휴리스틱을 오작동시켰습니다. 세부 사항, 증거, 제출된 이의:
> [b4n1.com/en/blog/b4n1-audit-secrets-false-positive-malware](https://b4n1.com/en/blog/b4n1-audit-secrets-false-positive-malware/).

Sovereign Offline Vault — 커밋 가능한 암호화된 비밀입니다.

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


**b4n1-secrets** 독립형 오프라인 우선 비밀 금고입니다. 모든 값은 개별적으로 암호화되고(XChaCha20-Poly1305 + Argon2id) 단일 YAML 파일(`secrets.enc.yaml`) git에 커밋합니다. 암호는 디스크에 닿지 않습니다. 데몬을 통해 RAM에만 존재하며, `close` 그것을 닦는다.

SaaS가 없습니다. 클라우드가 없습니다. 원격 측정이 없습니다. 네이티브 바이너리 1개, 7개 SDK 래퍼.

## 설치 — 레지스트리 7개, 코어 1개

| 기재 | 언어 | 패키지 | 명령 |
|----------|----------|---------|---------|
| PyPI | Python 3.8+ | b4n1-secrets | `pip install b4n1-secrets` |
| npm | Node.js | b4n1-secrets | `npm install b4n1-secrets` |
| NuGet | .NET / C# | b4n1.secrets | `dotnet add package b4n1.secrets` |
| RubyGems | Ruby | b4n1-secrets | `gem install b4n1-secrets` |
| Packagist | PHP 7.4+ | b4n1/b4n1-secrets | `composer require b4n1/b4n1-secrets` |
| Go | Go 1.21+ | b4n1-secrets/SDK/이동 | `go get github.com/B4N1-com/b4n1-secrets/sdks/go` |
| Maven 본부 | Java 11세 이상 | com.com.b4n1:b4n1-secrets | `com.b4n1:b4n1-secrets:0.1.5` (0.1.10이 보류 중입니다) |

모든 패키지는 동일한 기본 코어를 사용합니다(사전 컴파일되어 컴파일러가 필요하지 않음). SDK는 SDK에서 다운로드한 바이너리를 생성하는 씬 래퍼입니다. GitHub 처음 사용할 때 릴리스되고 그에 대해 검증되었습니다. `SHA256SUMS`.

## 빠른 시작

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

## CLI 용법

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

## 구성

그만큼 SDK 네이티브 바이너리를 자동으로 확인합니다. 환경 변수로 재정의합니다.

```bash
export B4N1SECRETS_BIN_PATH=/path/to/b4n1secrets-linux-amd64
```

## 보안 모델

- **mlock**: 마스터 키가 RAM에 잠겨 있습니다(디스크로 교체할 수 없음).
- **제로화**: 닫으면 키가 지워집니다.
- **값별 암호화**: 각 비밀은 독립적으로 암호화됩니다.
- **`run` 동사**: 하위 프로세스의 환경 변수로 주입된 비밀 — stdout/terminal을 통과하지 않음
- **네트워크 없음**: 완전 오프라인, 원격 측정 없음, 클라우드 없음

## 플랫폼 지원

| 플랫폼 | 아키텍처 |
|----------|---------------|
| Linux | x86_64, aarch64, x86 |
| macOS | x86_64, arm64 |
| Windows | x86_64, x86 |

## 특허

비즈니스 소스 라이선스 1.1 - 라이선스 및 EULA.txt.
