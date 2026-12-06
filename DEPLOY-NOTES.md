# Notes de déploiement — WebCard v3

Ce document décrit la mise à jour de la production actuelle (`main @71a830c`, base déjà migrée et cartes historiques importées) vers la v3, ainsi que la configuration complète.

## 1. Ce qui change

- Le front est entièrement réécrit (site vitrine, espace utilisateur, admin). Il est servi par le binaire Go depuis `WEB_DIST`.
- Les plans et quotas sont abandonnés : WebCard est gratuit pour tous les clients invités. La table `plans` et la colonne `organizations.plan_id` restent en base (rien n’est supprimé) mais ne sont plus lues.
- Le site public devient une vitrine sans tarifs ; les demandes d’accès et messages de contact arrivent dans l’admin (et par e-mail à `NOTIFY_EMAIL` si le SMTP est configuré).
- Les cartes historiques sont éditables comme les autres. Leur vCard d’origine reste servie telle quelle tant que les coordonnées ne sont pas modifiées.

## 2. Migrations

Les migrations SQL de `migrations/` sont appliquées automatiquement au démarrage (une transaction par fichier, suivi dans `schema_migrations`). Elles sont **forward-only** : aucune suppression de table, de colonne ou de donnée.

Nouvelle migration : `006_platform_v3.sql`.

| Objet | Changement |
|-------|------------|
| `org_role` | ajoute la valeur `member` (rôles : `owner`, `editor`, `member`) |
| `contact_cards.theme` | passe de l’enum à `TEXT` (valeurs conservées) ; défaut `legacy` |
| `contact_cards` | ajoute `label`, `source` (`app`, `legacy_import`, `csv_import`), `logo_path`, `banner_path`, `disabled_at`, `deleted_at` ; les cartes importées par `import-legacy` (vCard d’origine conservée, `template` ou identifiant non UUID) sont marquées `legacy_import` |
| `users` | ajoute `locale`, `disabled_at`, `last_login_at` |
| `organizations` | ajoute `disabled_at` |
| `invitations` | ajoute `revoked_at`, `accepted_by` ; l’index d’unicité des invitations en attente est recréé pour ignorer les invitations révoquées (seul un index est remplacé, aucune donnée) |
| `lead_submissions` | ajoute `consent_version`, `locale` |
| `org_contacts` | ajoute `card_id`, rempli depuis `lead_submissions` |
| `org_webhooks` | ajoute `updated_at` ; nouvelle table `webhook_deliveries` (historique des envois) |
| nouvelles tables | `access_requests`, `contact_messages`, `audit_log` |
| `sessions` | ajoute `user_agent`, `ip` (liste des sessions dans le compte) |
| `analytics_events` | index `(card_id, created_at)` |

`webcard import-legacy` reste compatible : même format d’entrée, mêmes identifiants publics, idempotent. Il applique désormais les migrations avant d’importer.

Un test automatisé (`internal/store`) crée une base au schéma exact de `71a830c`, y insère des données (dont les cartes historiques), applique `006` et vérifie que tout est conservé et servi à l’identique.

## 3. Variables d’environnement

Nouvelles variables (toutes optionnelles, valeurs par défaut sûres) :

| Variable | Défaut | Description |
|----------|--------|-------------|
| `TRUSTED_PROXIES` | vide | Liste de CIDR/IP (séparés par des virgules) dont on accepte `X-Forwarded-For`. **À renseigner derrière Traefik**, sinon toutes les requêtes semblent venir de Traefik et les limites de débit s’appliquent globalement. Exemple : sous-réseau du réseau Docker `traefik` (`docker network inspect traefik -f '{{(index .IPAM.Config 0).Subnet}}'`). |
| `NOTIFY_EMAIL` | `ADMIN_EMAIL` | Reçoit les demandes d’accès et les messages du formulaire de contact. |
| `SMTP_TLS` | `starttls` | `starttls` (587), `tls` (465, TLS implicite) ou `none` (relais local). |
| `INVITATION_TTL` | `168h` | Validité des invitations. |
| `RATE_LIMIT_FORMS_PER_HOUR` | `5` | Formulaires contact / demande d’accès, par IP. |
| `RATE_LIMIT_LEADS_PER_HOUR` | `10` | Formulaire « laisser mes coordonnées » des cartes publiques, par IP. |
| `MAX_UPLOAD_BYTES` | `5242880` | Taille maximale d’une image. |
| `MAX_CSV_IMPORT_ROWS` | `500` | Lignes maximum par import CSV. |
| `API_MAX_BODY_BYTES` | `1048576` | Taille maximale d’un corps JSON. |
| `FRAME_ANCESTORS_EMBED` | `*` | Valeur `frame-ancestors` de `/<id>/embed`. |
| `LEGAL_COMPANY` | `Genevois Informatique` | Pages légales : raison sociale. |
| `LEGAL_ADDRESS`, `LEGAL_EMAIL`, `LEGAL_PHONE`, `LEGAL_REGISTRY`, `LEGAL_DIRECTOR`, `LEGAL_HOST` | vide | Pages légales : adresse, contact, immatriculation, directeur de publication, hébergeur. |
| `SERVE_LEGACY_DEMO` | `false` | Sert l’ancien site statique de démonstration sous `/legacy/` (désactivé en prod). |

Variables existantes inchangées : `HTTP_ADDR`, `PUBLIC_BASE_URL`, `DATABASE_URL`, `SESSION_SECRET`, `ADMIN_EMAIL`, `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`, `SMTP_FROM_NAME`, `SESSION_TTL`, `MAGIC_LINK_TTL`, `RATE_LIMIT_AUTH_PER_MIN`, `UPLOAD_DIR`, `MIGRATIONS_DIR`, `WEB_DIST`, `LEGACY_ROOT`, `LEGACY_STATIC_ROOT`, `APPLE_*`, `GOOGLE_WALLET_*`.

Les erreurs d’envoi SMTP sont journalisées (`level=ERROR msg="échec d'envoi SMTP" kind=… to=… err=…`) et visibles dans l’admin via **Système → Tester l’envoi**.

### Webhooks : changement de signature

La signature couvre désormais l’horodatage : `X-WebCard-Signature: sha256=<hex(HMAC-SHA256(secret, X-WebCard-Timestamp + "." + corps brut))>`. Les récepteurs existants qui vérifiaient `HMAC(secret, corps)` doivent être adaptés, et peuvent refuser les horodatages de plus de 5 minutes.

## 4. Mise à jour de la production (depuis `71a830c`)

1. **Sauvegarder** la base et les médias :
   ```bash
   docker compose exec -T db pg_dump -U webcard -Fc webcard > webcard-$(date +%F).dump
   docker run --rm -v web-card_uploads:/u -v "$PWD":/b alpine tar czf /b/uploads-$(date +%F).tgz -C /u .
   ```
   (adapter le nom du volume : `docker volume ls | grep uploads`).
2. **Récupérer le code** : `git fetch && git checkout main && git pull` (après fusion de la PR).
3. **Compléter `.env`** : au minimum `TRUSTED_PROXIES`, et de préférence `NOTIFY_EMAIL`, `SMTP_TLS` si le port est 465, et les `LEGAL_*`. Vérifier que `deploy/legacy-static/` contient toujours `proxy.pac` et `sign.html`.
4. **Reconstruire et redémarrer** :
   ```bash
   docker compose build app
   docker compose up -d app
   docker compose logs -f app   # attendre "WebCard écoute sur :8080" ; la migration 006 s’applique avant
   ```
5. **Vérifier** (remplacer `<id>` par les identifiants des cartes clientes) :
   ```bash
   curl -fsS https://web-card.fr/healthz
   curl -fsSI https://web-card.fr/template/ | head -1
   curl -fsS  https://web-card.fr/<id>/vcard.vcf | head -3
   curl -fsSI https://web-card.fr/proxy.pac | grep -i content-type   # application/x-ns-proxy-autoconfig
   curl -fsSI https://web-card.fr/sign.html | head -1
   ```
   Puis, connecté en super-admin : **Admin → Cartes historiques** doit lister les 9 cartes (dont les deux identifiants de 37 caractères et `template`) avec vCard d’origine intacte, et les fichiers `proxy.pac` / `sign.html` présents.
6. Si une ancienne fiche n’avait pas encore été importée : `docker compose exec app /app/webcard import-legacy -org "Clients historiques" /chemin/monté` (idempotent).

### Retour arrière

La migration n’efface rien, mais la colonne `contact_cards.theme` passe en `TEXT` et de nouvelles valeurs (`member`, nouveaux thèmes) peuvent être écrites par la v3. Pour revenir à `71a830c`, restaurer le dump de l’étape 1 (`pg_restore --clean -d webcard`) puis redéployer l’ancienne image.

## 5. Traefik

Exemple de labels pour le service `app` (à adapter au nom du resolver et du domaine) :

```yaml
labels:
  - traefik.enable=true
  - traefik.docker.network=traefik
  - traefik.http.routers.webcard.rule=Host(`web-card.fr`)
  - traefik.http.routers.webcard.entrypoints=websecure
  - traefik.http.routers.webcard.tls.certresolver=letsencrypt
  - traefik.http.services.webcard.loadbalancer.server.port=8080
```

Les en-têtes de sécurité (CSP, HSTS en https, `X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`) sont posés par l’application ; inutile de les dupliquer dans Traefik.

### Méthodes HTTP bloquées par le proxy (correctif 2026-12)

En production, le proxy frontal renvoie `403` (corps vide, sans les en-têtes de l’application) à **toute** requête `PUT`, `PATCH` ou `DELETE`, quel que soit le chemin. C’est probablement un middleware, un WAF ou un filtre de méthodes hérité de l’ancien site statique et resté attaché au routeur. L’enregistrement d’une carte échouait donc avec « Vous n’avez pas les droits nécessaires », pour tous les comptes.

Vérification depuis n’importe quel poste (l’application répond `401` JSON, le proxy `403` vide) :

```bash
curl -s -o /dev/null -w '%{http_code}\n' -X PUT https://web-card.fr/api/me   # 403 = bloqué par le proxy, 401 = OK
```

Depuis ce correctif, le front envoie les modifications en `POST` avec l’en-tête `X-HTTP-Method-Override: PUT|PATCH|DELETE`, que l’application accepte uniquement sous `/api/` (le contrôle d’origine CSRF et les droits s’appliquent comme avant). L’application fonctionne donc même derrière ce filtre. Retirer le filtre du routeur `webcard` reste recommandé (clients API, outils tiers). Une réponse `403` sans corps JSON s’affiche désormais « Requête bloquée par le serveur frontal (proxy) », distincte d’un refus de droits.

## 6. Checklist de recette

- [ ] Site vitrine FR et EN (`/`, `/en`), fonctionnalités, thèmes, FAQ, pages légales avec les bonnes informations `LEGAL_*`.
- [ ] Formulaire de contact et demande d’accès : message reçu dans l’admin (et e-mail si SMTP).
- [ ] Admin → Demandes d’accès → Approuver : l’invitation part, la personne se connecte via le lien.
- [ ] Connexion par lien magique (page intermédiaire avec bouton), déconnexion, liste des sessions.
- [ ] Création de carte, édition avec aperçu, enregistrement, publication, page publique, vCard.
- [ ] QR code : formes, couleurs, dégradé, logo, export PNG/SVG.
- [ ] Signature e-mail : copie dans Gmail / Outlook / Apple Mail.
- [ ] Wallet masqué si non configuré ; sinon boutons fonctionnels.
- [ ] Contacts reçus avec consentement, export CSV ouvert dans un tableur sans formule exécutée.
- [ ] Organisation : invitation d’un membre, changement de rôle, modèle de marque appliqué, webhook (test signé reçu).
- [ ] Admin : édition / désactivation / transfert d’une carte, désactivation d’un utilisateur, journal d’audit, test SMTP.
- [ ] Les 9 cartes historiques : mêmes URL, même vCard (adresses, téléphones, NOTE), `proxy.pac` et `sign.html` servis.

## 7. Mise à jour « palette, designs, invitations, QR, signatures, fonds visio » (2026-12)

**Aucune nouvelle variable d’environnement.** `PUBLIC_BASE_URL` doit être l’URL publique réelle (`https://web-card.fr`) : les images des signatures e-mail sont des URL absolues construites à partir d’elle.

### Migrations (appliquées au démarrage, forward-only)

| Fichier | Changement |
|---------|------------|
| `008_designs_palette_invites.sql` | `contact_cards` : ajoute `accent_color` (défaut `''`), `qr_style` JSONB (défaut `{}`), `design_id` (nullable). Nouvelle table `card_designs` (designs partagés). `invitations` : ajoute `locale`. Nouvelle table `invitation_cards` (cartes pré-attribuées à une invitation). |
| `009_logo_dark_vbg.sql` | `contact_cards` : ajoute `logo_dark_path` (nullable) et `vbg_options` JSONB (défaut `{}`). `card_designs` : ajoute `logo_dark_path`. |

Uniquement des ajouts de colonnes nullables ou avec défaut et de nouvelles tables : aucune donnée existante n’est modifiée. Les 9 cartes historiques gardent leurs URL et une vCard identique octet pour octet (testé, y compris après l’ajout de deux logos).

### Changements visibles côté exploitation

- **Logo pour fond sombre** (optionnel, sur la carte et dans le modèle de marque) : utilisé automatiquement selon la luminance du fond (carte, signature, centre du QR, fonds visio, aperçus) ; à défaut, le logo normal. Le logo n’est jamais posé sur un fond coloré.
- **En-tête `Cross-Origin-Resource-Policy: cross-origin`** sur les images des cartes (`/<id>/assets/…`), du modèle de marque et les QR codes (auparavant `same-site`). Nécessaire pour l’aperçu de signature (iframe isolée) et pour l’affichage des images dans les webmails. Les types de contenu restent ceux des images ré-encodées (PNG/JPEG/WebP/GIF, jamais SVG/HTML).
- **Aperçu de signature** : document isolé (`sandbox allow-same-origin`, sans script) servi avec `img-src 'self' https: http: data:`, hauteur ajustée au contenu.
- **QR codes** : un seul moteur côté serveur (`/<id>/qr.png`, `/<id>/qr.svg`, `/api/cards/<id>/qr.{png,svg}`), style enregistré par carte et refusé (`400 qr_unreadable`) si le contraste est insuffisant. La dépendance front `qr-code-styling` est supprimée.
- **Fonds visio** : générés dans le navigateur (aucune ressource externe), avec le QR configuré pour la carte ; le choix de modèle et d’options est enregistré par carte.
- **Invitations** : e-mail HTML FR/EN (avec version texte, bouton, date d’expiration), renvoi, révocation ; le super-admin peut attribuer des cartes à un utilisateur existant ou à une nouvelle invitation (les cartes apparaissent à la première connexion). Actions tracées dans le journal d’audit.

Nouvelles routes API : `GET /api/cards/{id}/palette`, `PUT /api/cards/{id}/qr-style`, `GET /api/cards/{id}/qr.{png,svg}`, `PUT /api/cards/{id}/virtual-background`, `POST /api/cards/{id}/design/unlink`, `/api/designs` (CRUD + `POST /{id}/apply`), `POST /api/admin/cards/assign`, `POST|DELETE /api/orgs/{id}/brand/logo?variant=dark`. Toutes passent aussi par `POST` + `X-HTTP-Method-Override` (proxy).

### Déploiement

Identique à la section 4 (sauvegarde, `docker compose build app && docker compose up -d app`) ; les migrations 008 et 009 s’appliquent avant l’écoute. Vérifications supplémentaires :

```bash
curl -fsSI https://web-card.fr/<id>/qr.svg | grep -i -e content-type -e cross-origin-resource-policy
```

Recette : onglet Signature (photo, logo et icônes visibles dans l’aperçu clair et sombre, sans ascenseur interne), onglet Fonds visio (enregistrer, recharger la page, télécharger), Admin → Cartes → Attribuer.

Un script de bout en bout est fourni : `e2e/signature-preview.mjs` (voir l’en-tête du fichier).
