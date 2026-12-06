# WebCard (web-card.fr)

Cartes de visite numériques offertes gratuitement par **Genevois Informatique** à ses clients, sur invitation.
Une seule application Go sert le site vitrine, l’espace utilisateur, l’espace super-admin, l’API et les cartes publiques.

- Site vitrine FR/EN : accueil, fonctionnalités, galerie de thèmes, FAQ, contact, demande d’accès, mentions légales, CGU, confidentialité.
- Espace utilisateur (`/app`) : tableau de bord, cartes multiples, éditeur avec aperçu en direct, thèmes, QR codes personnalisables (PNG/SVG), signatures e-mail (Gmail, Outlook, Apple Mail), Wallet, vCard, fonds virtuels, NFC, intégration iframe, statistiques, contacts reçus (RGPD, export CSV/vCard), annuaire, compte, organisation (membres, rôles, invitations, modèle de marque, webhook signé).
- Espace super-admin (`/admin`) : utilisateurs, organisations, cartes (édition, désactivation, transfert, restauration), invitations, demandes d’accès, messages, statistiques, journal d’audit, test SMTP, état des cartes historiques.
- Aucun plan, aucun paiement, aucune restriction de fonctionnalités : chaque utilisateur invité a accès à tout.

Les notes d’exploitation détaillées (migrations, variables, mise à jour depuis la prod, checklist) sont dans [`DEPLOY-NOTES.md`](DEPLOY-NOTES.md).

## Architecture

| Composant | Technologie |
|-----------|-------------|
| Serveur | Go 1.26, chi, pgx (`cmd/webcard`, `internal/…`) |
| Base | PostgreSQL 16, migrations SQL forward-only dans `migrations/` (appliquées au démarrage) |
| Front | React 19, React Router 7, Vite, Tailwind 4, i18next (`frontend/`) |
| Déploiement | Docker Compose (app + postgres 16) derrière Traefik |

```
cmd/webcard            point d’entrée (serveur, sous-commande import-legacy)
internal/httpapi       routes HTTP : site, auth, API utilisateur/admin, cartes publiques
internal/store         accès base (cartes, orgs, invitations, leads, audit…)
internal/importlegacy  import des anciennes cartes statiques (json_data.js + images)
internal/legacyjson    lecture/rendu du format historique json_data.js
internal/vcard         génération vCard (copie à l’identique de la vCard historique tant qu’elle n’est pas modifiée)
internal/upload        validation des images (PNG/JPEG/WebP/GIF uniquement, ré-encodage, pas de SVG/HTML)
internal/webhook       webhooks HMAC-SHA256, protection SSRF
internal/middleware    CSP, en-têtes de sécurité, same-origin (CSRF), limites de débit, IP réelle derrière proxy
internal/qrstyle       moteur QR unique (PNG/SVG) : couleurs et dégradés des modules, yeux, logo, contrôle de contraste
internal/palette       couleurs dominantes du logo (palette proposée)
internal/logos         choix du logo clair ou sombre selon la luminance du fond
internal/signature     signatures e-mail (11 mises en page, HTML en tableaux, images en URL absolues)
frontend/src/site      site vitrine        frontend/src/app    espace utilisateur
frontend/src/admin     espace super-admin  frontend/src/card   rendu des cartes publiques
```

### Ordre des routes

Les routes statiques (`/assets`, `/app`, `/admin`, `/api`, `/auth`, pages du site, fichiers publics, `/proxy.pac`, `/sign.html`) sont toujours prioritaires.
`/{publicID}` n’accepte qu’un identifiant de carte valide (UUID, les deux identifiants historiques de 37 caractères, `template`) ; tout le reste répond 404.

### Cartes historiques

Les cartes de l’ancien site statique sont importées en base avec **le même identifiant public** et leur vCard d’origine. Elles restent servies aux mêmes URL (`/<id>/`, `/<id>/vcard.vcf`, `/<id>/json_data.js`, `/<id>/img/…`) et sont modifiables dans l’espace utilisateur et l’admin.
Tant que les coordonnées ne sont pas modifiées, la vCard servie est l’originale octet pour octet ; l’admin peut la restaurer.

```bash
webcard import-legacy -org "Clients historiques" /chemin/vers/dossiers-uuid
```

L’import est idempotent (les cartes déjà présentes sont ignorées) et applique les migrations au préalable.

## Développement local

Prérequis : Go ≥ 1.26, Node.js 22+, PostgreSQL 16.

```bash
cp .env.example .env            # renseigner DATABASE_URL, SESSION_SECRET (≥ 32 caractères), ADMIN_EMAIL
createdb webcard
cd frontend && npm ci && npm run build && cd ..
set -a; . ./.env; set +a
go run ./cmd/webcard            # http://localhost:8080
```

Sans SMTP, les liens de connexion et d’invitation sont écrits dans les logs (`SMTP non configuré : lien … affiché dans les logs`).
Le compte `ADMIN_EMAIL` est créé (ou promu) super-admin au démarrage.

Pour travailler sur le front avec rechargement à chaud : `cd frontend && npm run dev` (port 5173, proxifie `/api`, `/auth`, `/brand` vers `:8080`).

### Tests

```bash
createdb webcard_test
TEST_DATABASE_URL='postgres://webcard:webcard@localhost:5432/webcard_test?sslmode=disable' go test ./internal/... ./cmd/...
go vet ./...
cd frontend && npm run lint && npm test -- --run && npm run build
```

Test de bout en bout (navigateur) de l’aperçu de signature et des fonds visio : `e2e/signature-preview.mjs` (instructions en tête du fichier).

Les tests Go couvrent l’authentification (lien magique en deux étapes, sessions, invitations), les permissions (rôles d’organisation, super-admin), les routes publiques historiques et la parité vCard, l’upload, les leads (consentement, CSV sans injection de formules), les webhooks (SSRF, signature) et la migration d’une base au schéma de `main @71a830c` avec données.
Les tests front vérifient l’absence d’attributs `style=` et de ressources externes, et la parité des dictionnaires FR/EN.

## Configuration

Toute la configuration passe par l’environnement. Voir [`.env.example`](.env.example) ; tableau complet dans `DEPLOY-NOTES.md`.

| Variable | Défaut | Rôle |
|----------|--------|------|
| `DATABASE_URL` | — | Connexion PostgreSQL (obligatoire) |
| `SESSION_SECRET` | — | Secret ≥ 32 caractères (obligatoire) |
| `PUBLIC_BASE_URL` | `http://localhost:8080` | URL publique (liens, QR, cookies `Secure` en https, contrôle d’origine) |
| `ADMIN_EMAIL` | — | Super-admin initial |
| `NOTIFY_EMAIL` | `ADMIN_EMAIL` | Destinataire des demandes d’accès et messages de contact |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`, `SMTP_FROM_NAME` | | Envoi des e-mails |
| `SMTP_TLS` | `starttls` | `starttls`, `tls` (port 465) ou `none` |
| `TRUSTED_PROXIES` | vide | CIDR/IP des proxys de confiance (Traefik) pour lire `X-Forwarded-For` |
| `SESSION_TTL`, `MAGIC_LINK_TTL`, `INVITATION_TTL` | `336h`, `15m`, `168h` | Durées de validité |
| `RATE_LIMIT_AUTH_PER_MIN`, `RATE_LIMIT_FORMS_PER_HOUR`, `RATE_LIMIT_LEADS_PER_HOUR` | `5`, `5`, `10` | Limites par IP |
| `MAX_UPLOAD_BYTES`, `MAX_CSV_IMPORT_ROWS`, `API_MAX_BODY_BYTES` | 5 Mo, `500`, 1 Mo | Limites techniques globales |
| `LEGAL_COMPANY`, `LEGAL_ADDRESS`, `LEGAL_EMAIL`, `LEGAL_PHONE`, `LEGAL_REGISTRY`, `LEGAL_DIRECTOR`, `LEGAL_HOST` | | Informations des pages légales |
| `UPLOAD_DIR`, `WEB_DIST`, `MIGRATIONS_DIR`, `LEGACY_STATIC_ROOT`, `LEGACY_ROOT` | | Chemins |
| `SERVE_LEGACY_DEMO` | `false` | Sert l’ancien site de démonstration sous `/legacy/` |
| `FRAME_ANCESTORS_EMBED` | `*` | Sites autorisés à intégrer `/<id>/embed` |
| `APPLE_*`, `GOOGLE_WALLET_*` | | Wallet (optionnel, masqué si incomplet) |

## Sécurité

- CSP stricte sur l’application : `script-src 'self'`, `style-src 'self'`, aucune ressource externe, polices auto-hébergées, aucun attribut `style=` (les valeurs dynamiques passent par des variables CSS posées via le CSSOM).
- Aperçu de signature dans une iframe `sandbox` avec une CSP dédiée ; le HTML de signature exporté contient des styles inline (exigence des clients mail), jamais exécuté dans l’application.
- Lien magique : la page de destination demande un clic (POST) avant de consommer le jeton, ce qui neutralise les pré-chargeurs de liens des messageries.
- Contrôle d’origine sur toutes les requêtes API non idempotentes, cookies `HttpOnly` + `SameSite=Lax` (+ `Secure` en https).
- Uploads ré-encodés, SVG/HTML refusés, jamais de listing de répertoire.
- Webhooks signés : `X-WebCard-Signature: sha256=<hex(HMAC-SHA256(secret, timestamp + "." + corps))>`, où `timestamp` est la valeur de `X-WebCard-Timestamp` (secondes Unix). Le récepteur recalcule la signature sur le corps brut et refuse les horodatages de plus de 5 minutes (anti-rejeu) ; implémentation de référence : `webhook.Verify`. Adresses privées/locales refusées (SSRF), y compris après résolution DNS.
- Vérifications de rôle côté serveur pour chaque route utilisateur et admin ; actions sensibles tracées dans le journal d’audit.

## Docker Compose

```bash
cp .env.example .env     # POSTGRES_PASSWORD, SESSION_SECRET (openssl rand -hex 32), PUBLIC_BASE_URL, ADMIN_EMAIL, SMTP…
mkdir -p deploy/legacy-static   # y placer proxy.pac et sign.html (voir legacy-static/README.md)
docker compose up -d --build
```

Le service `app` écoute sur 8080 dans les réseaux `internal` et `traefik` (externe). Les médias sont dans le volume `uploads`.
Mise en production et mise à jour depuis la version actuelle : voir [`DEPLOY-NOTES.md`](DEPLOY-NOTES.md).

## Wallet

Les boutons Apple Wallet / Google Wallet n’apparaissent (carte publique et espace utilisateur) que si la configuration correspondante est complète.

- **Apple** : Pass Type ID et certificat (Apple Developer Program), clé privée, certificat intermédiaire WWDR G4 → `APPLE_PASS_TYPE_ID`, `APPLE_TEAM_ID`, `APPLE_PASS_CERT_PATH`, `APPLE_PASS_KEY_PATH`, `APPLE_PASS_KEY_PASSWORD`, `APPLE_WWDR_CERT_PATH`. Pass servi sur `/<id>/wallet.pkpass`.
- **Google** : API Google Wallet activée, émetteur (Issuer ID) et clé JSON de compte de service → `GOOGLE_WALLET_ISSUER_ID`, `GOOGLE_WALLET_SA_KEY_PATH`. Lien sur `/<id>/wallet/google`.

## Licence / crédits

Projet Genevois Informatique, évolution du dépôt [web-card](https://github.com/PAPAMICA/web-card).
