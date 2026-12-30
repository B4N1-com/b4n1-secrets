<p align="center">
  <img src="../b4n1secrets_presentation.png" alt="B4N1 Secrets — Sovereign offline vault" width="100%">
</p>

# b4n1-secrets

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

> **📖 Manual completo — [b4n1-com.github.io/b4n1-secrets](https://b4n1-com.github.io/b4n1-secrets/)** · fuera de línea, dentro del binario: `b4n1-secrets docs`

> **Sobre el aviso de malware de npm (OSV MAL-2026-22215):** es un **falso positivo**.
> El paquete es un envoltorio fino — sin `postinstall`, sin red en tiempo de instalación — y el
> binario contiene reglas de detección del scanner que activaron una heurística. Detalles, evidencia
> y las disputas presentadas:
> [b4n1.com/en/blog/b4n1-audit-secrets-false-positive-malware](https://b4n1.com/en/blog/b4n1-audit-secrets-false-positive-malware/).

Bóveda soberana fuera de línea: secretos cifrados comprometibles.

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


**b4n1-secrets** es una bóveda secreta autónoma y fuera de línea. Cada valor se cifra individualmente (XChaCha20-Poly1305 + Argon2id) y se almacena en un único archivo YAML (`secrets.enc.yaml`) que te comprometes con git. La frase de contraseña nunca toca el disco; sólo vive en la RAM a través de un demonio, y `close` lo limpia.

Sin SaaS. Ninguna nube. Sin telemetría. Un binario nativo, siete SDK envoltorios.

## Instalación: 7 registros, 1 núcleo

| Registro | Idioma | Paquete | Dominio |
|----------|----------|---------|---------|
| PyPI | Python 3.8+ | b4n1-secrets | `pip install b4n1-secrets` |
| npm | Node.js | b4n1-secrets | `npm install b4n1-secrets` |
| NuGet | .NET / C# | b4n1.secrets | `dotnet add package b4n1.secrets` |
| RubyGems | Ruby | b4n1-secrets | `gem install b4n1-secrets` |
| Packagist | PHP 7.4+ | b4n1/b4n1-secrets | `composer require b4n1/b4n1-secrets` |
| Go | Go 1.21+ | b4n1-secrets/sdks/ir | `go get github.com/B4N1-com/b4n1-secrets/sdks/go` |
| Maven Central | Java 11+ | com.b4n1:b4n1-secrets | `com.b4n1:b4n1-secrets:0.1.5` (0.1.10 pendiente ahí) |

Todos los paquetes utilizan el mismo núcleo nativo (precompilado, no se necesita compilador). Los SDK son contenedores delgados que generan el binario descargado del GitHub lanzamiento en el primer uso y verificado contra su `SHA256SUMS`.

## Inicio rápido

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

## CLI Uso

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

## Configuración

El SDK resuelve el binario nativo automáticamente. Anular con una variable de entorno:

```bash
export B4N1SECRETS_BIN_PATH=/path/to/b4n1secrets-linux-amd64
```

## Modelo de seguridad

- **mlock**: La clave maestra está bloqueada en la RAM (no se puede intercambiar con el disco)
- **Poner a cero**: las teclas se borran al cerrar
- **Cifrado por valor**: cada secreto se cifra de forma independiente
- **`run` verbo**: Secretos inyectados como variables de entorno de procesos secundarios; nunca pasen por stdout/terminal
- **Sin red**: Totalmente fuera de línea, sin telemetría, sin nube

## Soporte de plataforma

| Plataforma | Arquitecturas |
|----------|---------------|
| Linux | x86_64, aarch64, x86 |
| macOS | x86_64, arm64 |
| Windows | x86_64, x86 |

## Licencia

Licencia Business Source 1.1: consulte LICENCIA y EULA.TXT.
