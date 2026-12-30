<p align="center">
  <img src="../b4n1secrets_presentation.png" alt="B4N1 Secrets — Sovereign offline vault" width="100%">
</p>

# b4n1-secrets

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

> **📖 Manuel complet — [b4n1-com.github.io/b4n1-secrets](https://b4n1-com.github.io/b4n1-secrets/)** · hors ligne, à l'intérieur du binaire : `b4n1-secrets docs`

> **Au sujet de l'avis de malware npm (OSV MAL-2026-22215) :** il s'agit d'un **faux positif**.
> Le paquet est un fin wrapper — pas de `postinstall`, pas de réseau à l'installation — et le
> binaire contient des règles de détection du scanner qui ont déclenché une heuristique.
> Détails, preuves et les contestations déposées :
> [b4n1.com/en/blog/b4n1-audit-secrets-false-positive-malware](https://b4n1.com/en/blog/b4n1-audit-secrets-false-positive-malware/).

Coffre-fort souverain hors ligne : secrets cryptés pouvant être validés.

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


**b4n1-secrets** est un coffre-fort secret autonome et hors ligne. Chaque valeur est chiffrée individuellement (XChaCha20-Poly1305 + Argon2id) et stockée dans un seul fichier YAML (`secrets.enc.yaml`) que vous vous engagez à git. La phrase secrète ne touche jamais le disque : elle réside uniquement dans la RAM via un démon, et `close` l'essuie.

Pas de SaaS. Pas de nuage. Pas de télémétrie. Un binaire natif, sept SDK emballages.

## Installation - 7 registres, 1 noyau

| Enregistrement | Langue | Emballer | Commande |
|----------|----------|---------|---------|
| PyPI | Python 3.8+ | b4n1-secrets | `pip install b4n1-secrets` |
| npm | Node.js | b4n1-secrets | `npm install b4n1-secrets` |
| NuGet | .NET / C# | b4n1.secrets | `dotnet add package b4n1.secrets` |
| RubyGems | Ruby | b4n1-secrets | `gem install b4n1-secrets` |
| Packagist | PHP 7.4+ | b4n1/b4n1-secrets | `composer require b4n1/b4n1-secrets` |
| Go | Go 1.21+ | b4n1-secrets/sdks/aller | `go get github.com/B4N1-com/b4n1-secrets/sdks/go` |
| Maven Central | Java 11+ | com.b4n1:b4n1-secrets | `com.b4n1:b4n1-secrets:0.1.5` (0.1.10 en attente là-bas) |

Tous les packages utilisent le même noyau natif (précompilé, aucun compilateur n'est nécessaire). Les SDK sont des wrappers minces qui génèrent le binaire téléchargé à partir du GitHub libération lors de la première utilisation et vérifié par rapport à son `SHA256SUMS`.

## Démarrage rapide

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

## CLI Usage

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

## Configuration

Le SDK résout automatiquement le binaire natif. Remplacer par une variable d'environnement :

```bash
export B4N1SECRETS_BIN_PATH=/path/to/b4n1secrets-linux-amd64
```

## Modèle de sécurité

- **mlock** : La clé principale est verrouillée dans la RAM (non échangeable sur le disque)
- **Zeroize** : les touches sont effacées à la fermeture
- **Chiffrement par valeur** : chaque secret est chiffré indépendamment
- **`run` verbe** : secrets injectés en tant que variables d'environnement de processus enfants – ne passent jamais par la sortie standard/terminal
- **Pas de réseau** : entièrement hors ligne, pas de télémétrie, pas de cloud

## Prise en charge de la plateforme

| Plate-forme | Architectures |
|----------|---------------|
| Linux | x86_64, aarch64, x86 |
| macOS | x86_64, bras64 |
| Windows | x86_64, x86 |

## Licence

Licence Business Source 1.1 — voir LICENCE et EULA.SMS.
