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
mkdir -p deploy/legacy-static
# Y placer proxy.pac et sign.html (voir legacy-static/README.md) avant le premier up
docker compose --env-file .env up --build
```

Service `app` : port 8080, volume `uploads` pour les médias.

Fichiers legacy ops (`proxy.pac`, `sign.html`) : ne pas les committer ; monter un volume lecture seule sur `/app/legacy-static` (voir `legacy-static/README.md` et variable `LEGACY_STATIC_HOST_PATH` dans `docker-compose.yml`, défaut `./deploy/legacy-static`).

## Déploiement derrière Traefik

Exemple de labels (à adapter) :

- Router HTTP(S) vers le service `app:8080`
- `PUBLIC_BASE_URL=https://web-card.fr`
- Variables d’env via secrets (jamais commitées)
- Volume persistant pour `UPLOAD_DIR`

Les URLs historiques `https://web-card.fr/<uuid>/`, `.../vcard.vcf` et `.../json_data.js` sont gérées par l’API.

## Apple Wallet et Google Wallet

Les boutons **Ajouter à Apple Wallet** / **Google Wallet** n’apparaissent que si la configuration serveur est complète (`GET /api/wallet/capabilities`).

### Apple Wallet

1. Rejoindre le [Apple Developer Program](https://developer.apple.com/programs/).
2. Créer un identifiant **Pass Type ID** (Certificates, Identifiers & Profiles → Identifiers → Pass Type IDs).
3. Générer un certificat **Pass Type ID** (télécharger le `.cer`, convertir en PEM).
4. Exporter la clé privée (`.p12` ou `.key`) et noter le mot de passe.
5. Télécharger le certificat intermédiaire **Apple WWDR** (G4) sur [Apple PKI](https://www.apple.com/certificateauthority/).
6. Monter les fichiers sur le serveur et renseigner `APPLE_PASS_TYPE_ID`, `APPLE_TEAM_ID`, `APPLE_PASS_CERT_PATH`, `APPLE_PASS_KEY_PATH`, `APPLE_PASS_KEY_PASSWORD`, `APPLE_WWDR_CERT_PATH`.

Téléchargement public : `https://<domaine>/<uuid>/wallet.pkpass` (pass générique, QR vers la carte web).

### Google Wallet

1. Créer un projet [Google Cloud](https://console.cloud.google.com/) et activer l’API **Google Wallet**.
2. Dans la [Google Pay & Wallet Console](https://pay.google.com/business/console/), créer un émetteur et noter l’**Issuer ID**.
3. Créer un compte de service (IAM) avec accès Wallet, télécharger la clé JSON.
4. Renseigner `GOOGLE_WALLET_ISSUER_ID` et `GOOGLE_WALLET_SA_KEY_PATH`.

Lien « Enregistrer » : `GET /api` → `/<uuid>/wallet/google` renvoie `{ "url": "https://pay.google.com/gp/v/save/..." }`.

### Personnalisation

Dans l’éditeur de fiche : thème du pass (classique, moderne, minimal, sombre) et couleurs fond / texte / labels, avec aperçu.

## Phase 2 — parité HiHello (sans paiement)

Migration `004_phase2_hihello.sql` : analytics, leads, carnet org, webhooks, marque org, bannières, métadonnées fiche (profil perso/pro, slug, police, vidéo).

| Besoin | Où |
|--------|-----|
| Lien personnalisé | Slug dans l’éditeur → `/card/{slug}` |
| Partage email / SMS / WhatsApp / widget | Panneau **Partage** dans l’éditeur (`GET /api/cards/{id}/share`) |
| NFC | `/app/nfc` |
| Leads RGPD | Formulaire sur la carte publique → `POST /api/public/cards/{uuid}/leads` |
| Carnet + export | `/app/org` → export CSV |
| Webhook signé | `PUT /api/orgs/{id}/webhook` — en-tête `X-WebCard-Signature: sha256=…` (HMAC-SHA256 du corps) |
| Analytics org | `/app/org` (30 derniers jours) |
| Marque + import CSV + annuaire | `/app/org` |
| Fond virtuel Zoom/Teams | Lien **Fond virtuel** dans l’éditeur ou `GET /api/cards/{id}/virtual-background.png?theme=brand&qr=1` |

Voir `ROADMAP.md` pour le tableau de parité HiHello et la section **F** (hors code).

## Sécurité

- CSP stricte côté application (pas de `style=` inline ; polices système embarquées).
- Les signatures e-mail exportées peuvent contenir des styles inline (HTML export uniquement).
- Cookies de session `HttpOnly`, `Secure` si `PUBLIC_BASE_URL` en https.

## Licence / crédits

Projet Genevois Informatique — évolution du dépôt [web-card](https://github.com/PAPAMICA/web-card).

Voir `ROADMAP.md` pour l’état d’avancement.