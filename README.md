# clean-mails

Un petit outil **local** pour faire le ménage dans ses boîtes mail (Gmail, Outlook) :
voir qui vous écrit le plus, nettoyer en masse, et se désabonner des newsletters.

- 🔒 **Tout reste sur votre machine.** L'appli tourne sur `localhost` et ne stocke que les métadonnées des mails (jamais leur contenu).
- 🔑 **Vos propres identifiants OAuth.** Aucun secret n'est partagé : vous créez votre client Google ou Microsoft.
- ♻️ **Rien d'irréversible.** Les mails vont à la corbeille et chaque action peut être annulée.

> 🚧 En cours de développement : voir la [spec technique](SPEC.md) et sa roadmap.

## Démarrage rapide (Docker)

Prérequis : Docker avec Compose.

```sh
make env            # crée .env avec une clé de chiffrement aléatoire
# renseigner GOOGLE_CLIENT_ID / GOOGLE_CLIENT_SECRET → docs/setup-google.md
make up             # build + démarre sur http://localhost:3000
```

Les données sont dans le volume Docker `clean-mails-data`. `make down` arrête l'appli sans perdre les données.

## Développement

Prérequis : Go ≥ 1.26, Node ≥ 22, pnpm 10.

```sh
make env
make deps           # dépendances du front
make dev            # serveur Go (hot reload, :3000) + Vite (:5173)
```

Ouvrir <http://localhost:5173>. Vite redirige `/api` et `/auth` vers le serveur Go.

| Commande | Rôle |
|---|---|
| `make test` | Tests Go et front |
| `make lint` | golangci-lint, ESLint, typecheck |
| `make gen` | Régénère le code sqlc et les types TypeScript de l'API |
| `make build` | Binaire unique dans `bin/`, avec le front embarqué |
| `make help` | Liste complète |

Les outils Go (sqlc, tygo, air) sont déclarés dans `tools/go.mod` et lancés via `go tool` : rien à installer à part golangci-lint pour `make lint`.

### Architecture

```
cmd/clean-mails/     point d'entrée
internal/config      configuration (variables d'env)
internal/auth        OAuth, chiffrement des tokens (AES-256-GCM)
internal/server      API HTTP, middleware, service du front
internal/store       SQLite : migrations goose + requêtes sqlc
web/                 front React + Vite + Tailwind (embarqué dans le binaire)
```

## Licence

[MIT](LICENSE)
