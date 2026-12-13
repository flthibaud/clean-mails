# clean-mails : spécification technique

> Statut : v0.3, 13/12/2026 (M0 livré)
> Projet perso, open source (GitHub public), non commercial.

---

## 1. Objectif

Un petit outil web, **lancé en local**, qui se connecte en OAuth à mes boîtes mail (Gmail, Outlook) pour :

1. **voir qui m'écrit le plus** (regroupement par expéditeur, volume, taille, taux de non-lus) ;
2. **nettoyer en masse** (archiver, mettre à la corbeille ou marquer comme lus tous les mails d'un expéditeur, d'une période, etc.) ;
3. **lister toutes mes newsletters** et **me désabonner** en un clic quand c'est possible.

### Non-objectifs (hors périmètre)

- Lire ou écrire des mails : ce n'est pas un client mail.
- Un service hébergé multi-utilisateurs : chacun lance sa propre instance.
- Le dossier spam (peut-être plus tard, voir §12).
- Une classification par IA (piste éventuelle pour plus tard).
- Une appli mobile.

---

## 2. Principes directeurs

| Principe | Conséquence |
|---|---|
| **Local-first** | L'appli tourne en local (Docker ou binaire). Aucun serveur tiers, aucune donnée ne quitte la machine (hors appels aux API Google et Microsoft). |
| **Chacun apporte ses identifiants OAuth** | Le repo ne contient aucun client ID ou secret. Chaque utilisateur crée son propre projet Google Cloud et sa propre app Entra ID (voir §4). Ça évite de devoir faire vérifier une app Google qui demande des scopes « restricted ». |
| **Métadonnées seulement** | On ne stocke jamais le corps des mails, seulement les en-têtes utiles (From, Subject, Date, List-Unsubscribe…). |
| **Aucune action destructive irréversible** | Par défaut on met à la corbeille, sans suppression définitive. Chaque action est journalisée et peut être annulée. |
| **Prévisualiser avant d'agir** | Toute action de masse affiche d'abord « N mails concernés » et demande une confirmation. |
| **Un seul binaire** | Le backend Go embarque le front React buildé (`embed.FS`). On déploie un seul artefact. |

---

## 3. Architecture

```
┌──────────────────── conteneur Docker (ou binaire local) ──────────────────┐
│                                                                            │
│  Navigateur ──HTTP──▶  SPA React (embarquée dans le binaire via embed.FS)  │
│                              │                                             │
│                              ▼ REST /api/*  +  SSE /api/events             │
│                        Backend Go (net/http)                               │
│                        ├─ auth       OAuth2 + PKCE, tokens chiffrés        │
│                        ├─ provider/  interface commune                     │
│                        │    ├─ gmail   ──▶ Gmail API                       │
│                        │    └─ outlook ──▶ Microsoft Graph (REST)          │
│                        ├─ syncer     full + incrémental (goroutines)       │
│                        ├─ analysis   regroupement, score newsletter        │
│                        └─ actions    corbeille, archive, désabo, undo      │
│                              │                                             │
│                              ▼                                             │
│                        SQLite  /data/clean-mails.db  (volume)              │
└────────────────────────────────────────────────────────────────────────────┘
          port publié uniquement sur 127.0.0.1:3000
```

### 3.1 Stack

| Couche | Choix | Pourquoi |
|---|---|---|
| Backend | **Go** (dernière version stable) | Un binaire statique, de la concurrence native pour la sync, une image Docker minuscule. |
| HTTP | `net/http` de la stdlib (le routage par méthode et `{param}` existe depuis Go 1.22) | Aucune dépendance ajoutée. Un petit middleware maison suffit (logs, CSRF, recover). |
| Logs | `log/slog` | Stdlib, logs structurés. |
| OAuth | `golang.org/x/oauth2` (+ `/google` et `/microsoft`) | **Une seule lib pour les deux providers**. Gère PKCE (`GenerateVerifier`, `S256ChallengeOption`) et le refresh. |
| Gmail | `google.golang.org/api/gmail/v1` | Client officiel. |
| Outlook | **Client REST maison** sur Graph (`net/http` + `encoding/json`) | Le SDK officiel `msgraph-sdk-go` est énorme et lent à compiler. On n'utilise qu'une dizaine d'endpoints. |
| Rate limiting | `golang.org/x/time/rate` | Pour respecter les quotas des API. |
| Base | **SQLite** via `modernc.org/sqlite` (pur Go, **sans CGO**) | Build statique simple et image `distroless`. |
| Requêtes SQL | **sqlc** (génère du Go typé à partir du SQL) | Du SQL lisible, sans ORM. |
| Migrations | **goose** (migrations embarquées dans le binaire, appliquées au démarrage) | |
| Chiffrement | `crypto/aes` + `crypto/cipher` (GCM), stdlib | |
| Types partagés | **tygo** génère les types TS à partir des structs Go de l'API | Le front reste aligné sur le back sans maintenir un OpenAPI à la main. |
| Front | **React + Vite + TypeScript**, TanStack Query + TanStack Table | Les tableaux triables et filtrables sont au cœur de l'UI. |
| UI | Tailwind + shadcn/ui | Rapide à mettre en place et propre. |
| Tests | `go test` (table-driven) + `httptest` ; Vitest côté front | |
| Tooling | `Makefile`, et `sqlc`, `tygo`, `air` déclarés dans `tools/go.mod` (lancés via `go tool`, rien à installer) ; `golangci-lint` | Les versions des outils sont figées dans le repo. |

### 3.2 Structure du repo

```
clean-mails/
├─ cmd/
│  └─ clean-mails/
│     └─ main.go              # config, wiring, démarrage HTTP
├─ internal/
│  ├─ config/                 # lecture des variables d'env
│  ├─ server/                 # handlers HTTP, routes, middleware, SSE
│  ├─ auth/                   # flux OAuth, TokenSource persistant, crypto
│  ├─ provider/
│  │  ├─ provider.go          # interface MailProvider + types communs
│  │  ├─ gmail/
│  │  └─ outlook/
│  ├─ syncer/                 # orchestration des syncs, progression
│  ├─ analysis/
│  │  ├─ listunsub.go         # parsing de List-Unsubscribe (pur, très testé)
│  │  └─ newsletter.go        # scoring
│  ├─ actions/                # exécution des actions de masse + undo
│  ├─ unsubscribe/            # one-click, mailto, garde-fous
│  └─ store/
│     ├─ migrations/          # *.sql (goose)
│     ├─ queries/             # *.sql (sqlc)
│     └─ db/                  # code généré par sqlc
├─ web/                       # app React (Vite)
│  ├─ src/
│  ├─ dist/                   # build (gitignoré)
│  └─ embed.go                # package web : //go:embed dist
├─ docs/
│  ├─ setup-google.md         # pas-à-pas pour créer son client OAuth Google
│  └─ setup-microsoft.md
├─ Dockerfile
├─ docker-compose.yml
├─ Makefile
├─ sqlc.yaml
├─ .env.example
└─ SPEC.md
```

### 3.3 Docker (dès le M0)

**Dockerfile multi-stage :**
1. `node:lts-alpine` : `pnpm install && pnpm build` dans `web/`, ce qui produit `web/dist`.
2. `golang:<stable>-alpine` : copie de `web/dist`, puis `CGO_ENABLED=0 go build -ldflags="-s -w" -o /clean-mails ./cmd/clean-mails`.
3. `gcr.io/distroless/static-debian12:nonroot` : uniquement le binaire. Les certificats CA sont inclus, ce qui est nécessaire pour appeler les API en HTTPS.

**docker-compose.yml :**
```yaml
services:
  clean-mails:
    build: .
    image: clean-mails:latest
    ports:
      - "127.0.0.1:3000:3000"   # jamais exposé sur le réseau local
    env_file: .env
    volumes:
      - ./data:/data
    restart: unless-stopped
```

- Dans le conteneur, le serveur écoute sur `0.0.0.0:3000`, sinon le mapping de port ne fonctionne pas. C'est le binding `127.0.0.1:` côté hôte qui garantit l'accès en local seulement.
- Les redirect URI OAuth (`http://localhost:3000/...`) fonctionnent sans rien changer, car c'est le navigateur de l'hôte qui suit la redirection.
- **En dev**, on n'utilise pas Docker : `make dev` lance `air` (Go, port 3000) et `vite` (port 5173, avec un proxy `/api` et `/auth` vers 3000).
- La CI GitHub Actions build l'image à chaque PR. On pourra publier l'image sur GHCR plus tard.

---

## 4. Authentification OAuth

### 4.1 Flux commun

- OAuth 2.0 **Authorization Code + PKCE**, avec un paramètre `state` anti-CSRF. Le verifier et le state sont gardés en mémoire, avec un TTL de 10 minutes.
- Redirect URI : `http://localhost:3000/auth/{provider}/callback`.
- On demande `access_type=offline` (Google) / `offline_access` (Microsoft) pour obtenir un **refresh token**.
- **TokenSource persistant :** on entoure le `oauth2.TokenSource` d'un wrapper qui **réécrit le token en base à chaque refresh**. C'est indispensable pour Microsoft, qui fait tourner (rotation) ses refresh tokens.
- Les tokens sont stockés dans SQLite, **chiffrés en AES-256-GCM** avec une clé lue dans l'env (`TOKEN_ENCRYPTION_KEY`, 32 octets en base64). Si elle manque au démarrage, on refuse de démarrer et on affiche la commande pour en générer une.
- Plusieurs comptes sont possibles, y compris plusieurs Gmail.

`.env.example` :
```
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
MS_CLIENT_ID=
MS_CLIENT_SECRET=
TOKEN_ENCRYPTION_KEY=      # openssl rand -base64 32
BASE_URL=http://localhost:3000
DATA_DIR=/data
```

### 4.2 Gmail

| Scope | Usage | Classe Google |
|---|---|---|
| `gmail.readonly` | Sync des métadonnées (M1, lecture seule) | restricted |
| `gmail.modify` | Corbeille, archivage, lu/non-lu, labels | restricted |
| `gmail.send` | Désabonnement par `mailto:` | sensitive |
| `gmail.settings.basic` | *(plus tard)* Créer des filtres « archiver automatiquement » | sensitive |

On demande les scopes de façon **incrémentale** (`include_granted_scopes=true`) : `readonly` au départ, puis `modify` et `send` quand l'utilisateur active les actions. Le scope `https://mail.google.com/` (suppression définitive) n'est **pas** demandé.

**Point d'attention sur les statuts de l'app OAuth Google :**
- En statut **Testing**, les refresh tokens **expirent au bout de 7 jours**, ce qui oblige à se reconnecter chaque semaine.
- Pour un usage perso, il est recommandé de **passer l'app en « In production » sans vérification**. Google affiche alors l'écran « Application non validée » au consentement (on clique sur *Paramètres avancés → Continuer*), mais les tokens n'expirent plus. Comme ça reste sous le seuil de 100 utilisateurs, aucun audit de sécurité n'est exigé.
- À documenter clairement dans `docs/setup-google.md`.

### 4.3 Outlook / Microsoft 365

- App enregistrée dans **Microsoft Entra ID** (portail Azure). Type de compte : *« comptes de n'importe quel annuaire + comptes Microsoft personnels »*, ce qui donne le tenant `common`. Ça couvre outlook.com, hotmail et live.
- Il faut un tenant Azure, qu'un compte Azure gratuit suffit à fournir. À vérifier au moment du setup.
- Endpoint : `microsoft.AzureADEndpoint("common")` de `x/oauth2`.
- Scopes délégués : `User.Read`, `Mail.ReadWrite`, `Mail.Send`, `offline_access`, et *(plus tard)* `MailboxSettings.ReadWrite` pour les règles.

---

## 5. Abstraction des providers

Tout le code métier (sync, analyse, actions) ne connaît que cette interface :

```go
package provider

type Kind string

const (
    Gmail   Kind = "gmail"
    Outlook Kind = "outlook"
)

type MailProvider interface {
    Kind() Kind

    // Sync : les messages sont poussés par lots dans le callback,
    // ce qui permet d'écrire en base au fil de l'eau et de suivre la progression.
    FullSync(ctx context.Context, onBatch func([]MessageMeta) error, onProgress func(done, total int)) (Cursor, error)
    IncrementalSync(ctx context.Context, cur Cursor, onChange func([]Change) error) (Cursor, error)

    // Actions de masse (ids côté provider)
    Trash(ctx context.Context, ids []string) (ActionResult, error)
    Untrash(ctx context.Context, ids []string) (ActionResult, error)
    Archive(ctx context.Context, ids []string) (ActionResult, error)
    MarkRead(ctx context.Context, ids []string, read bool) (ActionResult, error)

    // Désabonnement par mail
    SendMail(ctx context.Context, to, subject, body string) error
}

type MessageMeta struct {
    ProviderID string
    ThreadID   string
    From       Address
    Subject    string
    Date       time.Time
    SizeBytes  int64
    IsRead     bool
    Location   Location // inbox | archive | sent | other
    Category   string   // Gmail: CATEGORY_PROMOTIONS… / Outlook: focused|other
    Headers    ListHeaders
}

type ListHeaders struct {
    ListID              string
    ListUnsubscribe     string
    ListUnsubscribePost string // "List-Unsubscribe=One-Click"
    Precedence          string
    AuthResults         string // Authentication-Results (DKIM/SPF)
}

type Cursor string // historyId (Gmail) ou JSON {folderId: deltaLink} (Outlook)

type ActionResult struct {
    OK     []string
    Failed map[string]error
}
```

### 5.1 Périmètre synchronisé

- **Toute la boîte**, **sauf Spam et Corbeille**.
- Les **mails envoyés** sont synchronisés mais **exclus du tableau des expéditeurs**. Ils servent seulement au signal « j'ai déjà écrit à cette personne » (voir §7).
- Ordre de grandeur visé : environ 10 000 mails, soit **quelques minutes** de première sync (voir les quotas ci-dessous).

### 5.2 Implémentation Gmail

| Besoin | Endpoint | Notes |
|---|---|---|
| Lister les ids | `users.messages.list` (`maxResults=500`, `includeSpamTrash=false`) | Pagination via `pageToken`. |
| Métadonnées | `users.messages.get` `format=metadata`, `metadataHeaders=From,Subject,Date,List-Id,List-Unsubscribe,List-Unsubscribe-Post,Precedence,Authentication-Results` | `sizeEstimate`, `labelIds` et `historyId` sont fournis. |
| Incrémental | `users.history.list?startHistoryId=…` | Si le `historyId` est trop vieux (erreur 404), on relance une full sync. |
| Corbeille | `users.messages.trash` / `untrash` | Un appel par message. |
| Archiver, lu/non-lu | `users.messages.batchModify` | Jusqu'à 1 000 ids par appel, en retirant `INBOX` ou `UNREAD`. |
| Mailto | `users.messages.send` | Message RFC 2822 encodé en base64url. |

**Concurrence et quotas :**
- ⚠️ Le client Go de Google **ne gère pas les requêtes batch HTTP**. On utilise donc un **pool de workers** (environ 10 goroutines) avec un `rate.Limiter` partagé.
- Quota : 15 000 unités par minute et par utilisateur, et un `messages.get` coûte 5 unités. On vise donc **environ 40 mails/s** au maximum. Pour 10 000 mails, ça fait **environ 4 à 5 minutes** de première sync.
- Backoff exponentiel avec jitter sur les erreurs 429 et 403 `rateLimitExceeded` / `userRateLimitExceeded`.
- La sync peut **reprendre** après une interruption : on ne re-télécharge que les ids absents de la base.

### 5.3 Implémentation Outlook (Graph, client REST maison)

| Besoin | Endpoint | Notes |
|---|---|---|
| Dossiers | `GET /me/mailFolders` (récursif via `childFolders`) | On exclut `junkemail`, `deleteditems` et `drafts`. |
| Lister et récupérer les métadonnées | `GET /me/mailFolders/{id}/messages?$select=…&$top=…` | Champs : `from, subject, receivedDateTime, isRead, parentFolderId, inferenceClassification, internetMessageHeaders, unsubscribeEnabled, unsubscribeData`. |
| Incrémental | `GET /me/mailFolders/{id}/messages/delta` | Un `deltaLink` par dossier. |
| Corbeille | `POST /me/messages/{id}/move` vers `deleteditems` | Pas de `permanentDelete`. |
| Archiver | `move` vers `archive` | |
| Lu/non-lu | `PATCH /me/messages/{id}` `{isRead}` | |
| Regroupement | **JSON batching** `POST /$batch` | 20 requêtes par batch au maximum. Facile à faire à la main. |
| Désabo mailto | `POST /me/messages/{id}/unsubscribe` ou `/me/sendMail` | L'action `unsubscribe` de Graph envoie elle-même le mail au `mailto:` du header. |

**Limites :** 10 000 requêtes par 10 minutes et par boîte, et **4 requêtes concurrentes au maximum** par boîte (on utilise un sémaphore de taille 4). On respecte l'en-tête `Retry-After` sur les 429.

> 🔎 **À valider pendant le POC :** est-ce que `internetMessageHeaders` peut être lu avec `$select` sur une *liste* de messages, ou seulement sur un message unitaire ? Si ce n'est pas possible, on s'appuie sur `unsubscribeEnabled` / `unsubscribeData`, que Graph remplit à partir de `List-Unsubscribe`.

---

## 6. Modèle de données (SQLite)

Migrations goose dans `internal/store/migrations/`, requêtes sqlc dans `internal/store/queries/`.

```sql
CREATE TABLE accounts (
  id            INTEGER PRIMARY KEY,
  provider      TEXT NOT NULL,          -- gmail | outlook
  email         TEXT NOT NULL,
  token_blob    BLOB NOT NULL,          -- oauth2.Token JSON chiffré (AES-GCM)
  scopes        TEXT NOT NULL,
  created_at    DATETIME NOT NULL,
  UNIQUE (provider, email)
);

CREATE TABLE sync_state (
  account_id     INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  cursor         TEXT,                  -- historyId | JSON des deltaLinks
  status         TEXT NOT NULL,         -- idle | running | error
  progress       INTEGER, total INTEGER,
  last_error     TEXT,
  last_synced_at DATETIME,
  PRIMARY KEY (account_id)
);

CREATE TABLE senders (
  id                 INTEGER PRIMARY KEY,
  account_id         INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  address            TEXT NOT NULL,     -- normalisé en minuscules
  display_name       TEXT,
  domain             TEXT NOT NULL,
  list_id            TEXT,
  unsubscribe_http   TEXT,              -- URL https extraite (mail le plus récent)
  unsubscribe_mailto TEXT,
  one_click          BOOLEAN NOT NULL DEFAULT 0,
  newsletter_score   REAL NOT NULL DEFAULT 0,
  is_newsletter      BOOLEAN NOT NULL DEFAULT 0,
  user_override      TEXT,              -- NULL | newsletter | not_newsletter
  status             TEXT NOT NULL DEFAULT 'active', -- active | unsubscribed | kept | ignored
  unsubscribed_at    DATETIME,
  UNIQUE (account_id, address)
);

CREATE TABLE messages (
  id           INTEGER PRIMARY KEY,
  account_id   INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  provider_id  TEXT NOT NULL,
  thread_id    TEXT,
  sender_id    INTEGER REFERENCES senders(id),
  subject      TEXT,
  date         DATETIME NOT NULL,
  size_bytes   INTEGER,
  is_read      BOOLEAN NOT NULL,
  location     TEXT NOT NULL,           -- inbox | archive | sent | trash | other
  category     TEXT,
  auth_fail    BOOLEAN NOT NULL DEFAULT 0, -- DKIM/SPF en échec
  UNIQUE (account_id, provider_id)
);
CREATE INDEX idx_messages_sender ON messages(account_id, sender_id);
CREATE INDEX idx_messages_date   ON messages(account_id, date);

CREATE TABLE actions_log (
  id           INTEGER PRIMARY KEY,
  account_id   INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  type         TEXT NOT NULL,           -- trash | untrash | archive | mark_read | unsubscribe
  target       TEXT NOT NULL,           -- JSON : critères ou sender_ids
  message_ids  TEXT,                    -- JSON : ids provider, pour l'undo
  status       TEXT NOT NULL,           -- pending | running | ok | partial | error
  detail       TEXT,
  created_at   DATETIME NOT NULL,
  undone_at    DATETIME
);
```

- Pragmas au démarrage : `journal_mode=WAL`, `foreign_keys=ON`, `busy_timeout=5000`.
- Les statistiques par expéditeur (nombre, taille totale, % de non-lus, dernier mail) sont calculées par des requêtes `GROUP BY` sur `messages`. À 10 000 lignes, c'est instantané.

---

## 7. Détection des newsletters

On calcule un score par expéditeur à partir de ses mails :

| Signal | Poids |
|---|---|
| En-tête `List-Unsubscribe` présent | +++ (quasi décisif) |
| En-tête `List-Id` présent | ++ |
| `Precedence: bulk` / `list` | + |
| Gmail `CATEGORY_PROMOTIONS` / `CATEGORY_UPDATES` / `CATEGORY_SOCIAL` | + |
| Outlook `inferenceClassification = other` | + |
| Adresse de type `noreply@`, `newsletter@`, `news@`, `info@`, `marketing@` | + |
| Volume régulier (plus de 3 mails par mois) | + |
| Je lui ai déjà écrit (présent dans les mails envoyés) | −− (probablement une vraie personne) |

Au-dessus d'un seuil, l'expéditeur est classé newsletter. L'utilisateur peut corriger à la main (`user_override`), et sa correction l'emporte toujours sur le score.

### 7.1 Parsing de `List-Unsubscribe` (RFC 2369)

Exemple : `List-Unsubscribe: <mailto:unsub@x.com?subject=unsubscribe>, <https://x.com/u/abc>`

- On extrait toutes les URI entre `<>`, en gérant les headers repliés sur plusieurs lignes et les espaces.
- On garde la première URL `https:` et la première `mailto:` (avec ses paramètres `subject` et `body`), parsées avec `net/url`.
- On ignore les URL en `http:` non chiffré, ou on les signale comme risquées.
- On prend le header du **mail le plus récent** de l'expéditeur, car les tokens de désabo changent souvent.

Ce module (`internal/analysis/listunsub.go`) est une fonction pure : c'est la priorité n°1 pour les tests table-driven.

---

## 8. Désabonnement

Par ordre de préférence :

| Méthode | Condition | Mise en œuvre | Automatique ? |
|---|---|---|---|
| **One-click** (RFC 8058) | `List-Unsubscribe-Post: List-Unsubscribe=One-Click` **et** URL `https:` | `POST` vers l'URL, corps `List-Unsubscribe=One-Click`, `Content-Type: application/x-www-form-urlencoded`, timeout de 10 s, pas de cookies | ✅ oui |
| **Mailto** | URI `mailto:` présente | Envoi d'un mail via l'API du provider (subject/body depuis l'URI, sinon « unsubscribe ») | ✅ oui, après confirmation |
| **Lien web** | URL `https:` seule | **Ouvrir dans un nouvel onglet**. L'utilisateur finit la démarche lui-même. | ❌ manuel |
| Aucun | Pas d'en-tête | Proposer à la place « tout mettre à la corbeille » (ou, plus tard, « créer un filtre ») | ❌ |

**Garde-fous :**
- On ne fait **jamais** de `GET` automatique sur un lien de désabonnement. Ça peut confirmer à un spammeur que l'adresse est active, ou déclencher des actions non voulues.
- On **bloque le désabonnement automatique** quand `Authentication-Results` montre un échec DKIM/SPF (`auth_fail`), avec un avertissement : « expéditeur non authentifié, probable spam ».
- Le client HTTP du one-click limite les redirections (3 au maximum) et refuse les IP privées ou locales, pour éviter qu'un mail piégé fasse appeler une adresse du réseau local (SSRF).
- Après un désabo, l'expéditeur passe en `unsubscribed`. Si de nouveaux mails arrivent plus de 7 jours après, on lève un badge « désabonnement ignoré ».
- On propose de **mettre à la corbeille les anciens mails** de l'expéditeur dans la foulée (case à cocher).

---

## 9. Fonctionnalités et écrans

### 9.1 Connexion / comptes
- Liste des comptes connectés, avec bouton « Ajouter Gmail » / « Ajouter Outlook ».
- Statut de sync (barre de progression en direct via SSE, dernière sync, erreurs), et boutons « Resynchroniser » / « Déconnecter ».
- La sync complète démarre automatiquement après la connexion d'un compte. Une sync incrémentale tourne ensuite au chargement de l'appli et toutes les 15 minutes tant qu'elle est ouverte.

### 9.2 Tableau de bord « Expéditeurs » (écran principal)
- Tableau : expéditeur, domaine, nombre de mails, % de non-lus, taille totale, dernier mail, badge newsletter, badge de méthode de désabo.
- Tri sur toutes les colonnes. Le tri par défaut est le nombre de mails, décroissant.
- Filtres : compte, période, dossier (inbox / archive), newsletter oui/non, « jamais ouverts » (100 % de non-lus).
- Recherche texte (adresse ou nom).
- Regroupement possible **par domaine**, pour traiter `*@news.amazon.fr` d'un seul coup.
- Sélection multiple, puis barre d'actions : **Corbeille · Archiver · Marquer lu · Se désabonner · Garder**.

### 9.3 Vue « Newsletters »
- Même tableau, pré-filtré sur `is_newsletter`, avec des onglets *Actives / Désabonnées / Gardées*.
- Le bouton principal de chaque ligne est **Se désabonner**, avec un libellé qui dit ce qui va se passer (« 1 clic », « par mail », « ouvre le site »).
- Action groupée : « se désabonner de la sélection » (méthodes automatiques uniquement), avec un récap des cas restants à traiter à la main.

### 9.4 Nettoyage par critères
- Un petit constructeur de règle : *plus vieux que X* · *plus gros que Y Mo* · *catégorie* · *déjà lu* · *expéditeur/domaine*.
- Aperçu : nombre de mails concernés et 10 exemples (expéditeur, sujet, date), puis une action.

### 9.5 Historique
- Liste des actions passées, avec un bouton **Annuler** pour les mises à la corbeille et les archivages (untrash, ou retour en inbox).
- Rappel : Gmail vide la corbeille au bout de 30 jours, l'undo n'est donc possible que dans ce délai.

---

## 10. API interne (backend → front)

```
GET    /api/accounts
GET    /auth/{provider}/login                   → redirige vers OAuth
GET    /auth/{provider}/callback
DELETE /api/accounts/{id}                       → révoque le token et purge les données

POST   /api/accounts/{id}/sync                  { "mode": "full" | "incremental" }
GET    /api/events                              (SSE : progression des syncs et des actions)

GET    /api/senders?account=&from=&to=&newsletter=&q=&sort=&order=&groupBy=domain&page=&pageSize=
GET    /api/senders/{id}/messages?limit=20      (aperçu)
PATCH  /api/senders/{id}                        { "status": "kept", "override": "not_newsletter" }

POST   /api/actions/preview                     { criteria } → { count, samples[] }
POST   /api/actions                             { type, criteria | senderIds } → 202 { actionId }
POST   /api/actions/{id}/undo
GET    /api/actions

POST   /api/senders/{id}/unsubscribe            → { method, status, openUrl? }
```

- Les actions longues tournent **dans une goroutine** suivie par un petit gestionnaire de jobs (une seule action à la fois par compte). Leur progression remonte au front via SSE.
- Les structs de requête et de réponse vivent dans `internal/server/dto.go`. **tygo** génère `web/src/api/types.ts` à partir d'elles (`make gen`).

---

## 11. Sécurité et vie privée

- Port publié uniquement sur `127.0.0.1` (voir le compose). En mode binaire sans Docker, l'écoute par défaut est `127.0.0.1:3000`.
- Protection CSRF : un header custom (`X-Requested-With`) est obligatoire sur les requêtes qui modifient des données, on vérifie `Origin`, et les cookies sont en `SameSite=Strict`.
- Tokens chiffrés au repos. `.env` et `data/` sont dans `.gitignore`, et la CI lance gitleaks pour vérifier qu'aucun secret n'est commité.
- Seulement des métadonnées en base, aucun corps de mail.
- « Déconnecter un compte » révoque le token chez le provider **et** efface toutes les données de ce compte (`ON DELETE CASCADE`).
- Logs sans adresses mail ni sujets au niveau `INFO` (le niveau `DEBUG` est opt-in).
- Conteneur `distroless` en utilisateur `nonroot`, système de fichiers en lecture seule sauf `/data`.

---

## 12. Roadmap

| Jalon | Contenu | Critère de fin |
|---|---|---|
| **M0 – Setup** | Squelette Go + React, embed du front, SQLite (goose + sqlc), Dockerfile + compose, Makefile, CI GitHub Actions (golangci-lint, `go test`, build front, build image), `.env.example`, `docs/setup-google.md` | `docker compose up` sert la page d'accueil sur `localhost:3000` |
| **M1 – Gmail lecture seule** | OAuth Gmail (`readonly`), full sync avec pool de workers et SSE, tableau Expéditeurs | Je vois mes 50 plus gros expéditeurs sur mes 10 000 mails |
| **M2 – Actions Gmail** | Scope `modify`, corbeille / archive / lu, aperçu et confirmation, historique et undo, sync incrémentale | Je vide un expéditeur entier et j'annule |
| **M3 – Newsletters** | Score newsletter, parsing de List-Unsubscribe, désabo one-click, mailto et lien, garde-fous | Je me désabonne de 10 newsletters depuis l'outil |
| **M4 – Outlook** | Client Graph (auth, sync delta, actions, désabo) | Même parcours que Gmail sur un compte outlook.com |
| **M5 – Confort** | Nettoyage par critères, regroupement par domaine, image publiée sur GHCR, README avec captures | Release v1.0 publique |
| *Plus tard* | Sync et nettoyage du **dossier spam**, filtres et règles auto (« archiver les prochains »), suivi des désabos ignorés, support IMAP générique, classification assistée par LLM (optionnelle) | — |

---

## 13. Décisions

| Sujet | Décision |
|---|---|
| Front | React + Vite + TypeScript ✅ |
| Back | Go ✅ |
| Périmètre de sync | Toute la boîte (environ 10 000 mails) ✅ |
| Spam | Exclu pour l'instant, prévu plus tard ✅ |
| Docker | Dès le M0 ✅ |
| Licence | MIT (proposée) |

### Questions encore ouvertes
- Graph : peut-on lire `internetMessageHeaders` dans les listes de messages ? (à vérifier pendant le POC du M4)

---

## 14. Références

- Gmail API : https://developers.google.com/gmail/api/reference/rest
- Quotas Gmail : https://developers.google.com/gmail/api/reference/quota
- Client Go Gmail : https://pkg.go.dev/google.golang.org/api/gmail/v1
- x/oauth2 : https://pkg.go.dev/golang.org/x/oauth2
- Scopes Google et vérification : https://developers.google.com/identity/protocols/oauth2/production-readiness/restricted-scope-verification
- Microsoft Graph, ressource message : https://learn.microsoft.com/graph/api/resources/message
- Graph, limites de throttling : https://learn.microsoft.com/graph/throttling-limits
- Graph JSON batching : https://learn.microsoft.com/graph/json-batching
- sqlc : https://docs.sqlc.dev — goose : https://github.com/pressly/goose — tygo : https://github.com/gzuidhof/tygo
- RFC 2369 (List-* headers) : https://www.rfc-editor.org/rfc/rfc2369
- RFC 8058 (One-Click Unsubscribe) : https://www.rfc-editor.org/rfc/rfc8058
