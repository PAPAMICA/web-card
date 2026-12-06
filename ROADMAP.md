# Roadmap WebCard V2

## Fait

- Site legacy dans `legacy/` + démo `/legacy/`
- API Go, PostgreSQL, migrations (`001`, `002` plans)
- Auth lien magique, sessions, orgs, invitations, admin
- **Thème Classique** : CSS legacy embarqué + `/{uuid}/card.css` (couleurs/assets sans `style=` dans l’app)
- Éditeur : champs contact, **réseaux sociaux** (catalogue legacy), **écran d’accueil** (preview, fond, zoom), partage/directions
- QR : formes, **dégradé**, **logo central**, export PNG/SVG
- Signatures : **3 modèles**, préremplissage via `?card=<uuid>`, copier / télécharger HTML
- **Plans / quotas** en base (free, starter, business, enterprise) — enforcement à la création de fiche, admin assignation plan
- Import `webcard import-legacy`, routes publiques UUID, vCard, docker, CI manuelle, tests Go + Vitest
- **Apple Wallet** (`.pkpass` signé) et **Google Wallet** (JWT Save to Wallet), thèmes/couleurs éditeur, boutons conditionnels

## Reste / améliorations

- Revue Google Wallet en production (`reviewStatus` classe générique)
- Parité pixel-perfect Classique (animations FAB legacy, socialShareKit complet)
- Éditeur : crop avatar, zoom avatar_extra, slug public
- QR : marge / correction d’erreur exposées dans l’UI
- Signatures : bannière upload, plus de modèles Outlook testés
- Paiement et facturation (hors scope actuel)
- **Déploiement** : import des 9 cartes prod, Traefik (par l’équipe ops)

## Hors périmètre agent

- Import production des cartes clients
- Configuration Traefik en prod