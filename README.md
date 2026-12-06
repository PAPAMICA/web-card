# WebCard V2 (web-card.fr)

Cartes de visite web partageables, espace client sur invitation, QR et signatures e-mail.

## Architecture

| Composant | Technologie |
|-----------|-------------|
| API | Go (chi), pgx, migrations SQL dans `migrations/` |
| Front | React, TypeScript, Vite, Tailwind |
| Base | PostgreSQL |
| Legacy | `legacy/` (ancien site statique, référence + démo `/legacy/`) |

## Développement local

### Prérequis

- Go ≥ 1.26
- Node.js 22+
- PostgreSQL 16

### Variables d'environnement

Copier `.env.example` vers `.env` et renseigner au minimum :

- `DATABASE_URL`
- `SESSION_SECRET` (32 caractères minimum)
- `ADMIN_EMAIL` (bootstrap super-admin Mickaël)
- `PUBLIC_BASE_URL` (ex. `http://localhost:8080`)

SMTP optionnel : sans SMTP, les liens magiques et invitations sont journalisés sur stderr.

### Base et migrations

```bash
createdb webcard
export $(grep -v '^#' .env | xargs)
```

### Frontend

```bash
cd frontend && npm ci && npm run build
```

### API

```bash
go run ./cmd/webcard
```

L’application sert le build front (`WEB_DIST=./frontend/dist`), l’API sous `/api`, et les cartes publiques sous `/<uuid>/`.

### Plans et quotas

Chaque organisation a un `plan_id` (`free`, `starter`, `business`, `enterprise`) avec `max_cards`. La création de fiche est refusée si le quota est atteint. Le super-admin peut changer le plan via l’admin UI ou `PATCH /api/admin/orgs/{id}/plan`.

### Thème Classique

Les fiches `legacy` (libellé **Classique**) réutilisent `legacy/css/styles.css` et une feuille dynamique `/{uuid}/card.css` pour couleurs et images — rendu aligné sur l’ancienne carte pour les imports.

### Import des cartes legacy

Structure attendue : un dossier par UUID avec `json_data.js` et images.

```bash
go run ./cmd/webcard import-legacy ./chemin/vers/clients
```

Les fiches sont créées dans l’organisation **Importé** (même `public_id` / UUID), de façon idempotente. Rapport JSON sur stdout.

Test sur le template du dépôt :

```bash
mkdir -p /tmp/import-demo/$(uuidgen)
cp legacy/json_data.js /tmp/import-demo/*/
go run ./cmd/webcard import-legacy /tmp/import-demo
```

### Tests

```bash
# Go (préférer ce chemin ; évite node_modules du front)
go test ./internal/... ./cmd/...
# Équivalent complet si racine sans modules parasites :
# TEST_DATABASE_URL=... go test $(go list ./... | grep -v frontend/node_modules)

cd frontend && npm test -- --run
```

## Docker Compose

```bash
cp .env.example .env
# Renseigner POSTGRES_PASSWORD et SESSION_SECRET (openssl rand -hex 32)
docker compose --env-file .env up --build
```

Service `app` : port 8080, volume `uploads` pour les médias.

## Déploiement derrière Traefik

Exemple de labels (à adapter) :

- Router HTTP(S) vers le service `app:8080`
- `PUBLIC_BASE_URL=https://web-card.fr`
- Variables d’env via secrets (jamais commitées)
- Volume persistant pour `UPLOAD_DIR`

Les URLs historiques `https://web-card.fr/<uuid>/`, `.../vcard.vcf` et `.../json_data.js` sont gérées par l’API.

## Sécurité

- CSP stricte côté application (pas de `style=` inline ; polices système embarquées).
- Les signatures e-mail exportées peuvent contenir des styles inline (HTML export uniquement).
- Cookies de session `HttpOnly`, `Secure` si `PUBLIC_BASE_URL` en https.

## Licence / crédits

Projet Genevois Informatique — évolution du dépôt [web-card](https://github.com/PAPAMICA/web-card).

Voir `ROADMAP.md` pour l’état d’avancement.