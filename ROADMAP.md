# Roadmap WebCard

WebCard est offert gratuitement aux clients de Genevois Informatique, sur invitation. Pas de plans, pas de paiement, pas de restriction de fonctionnalités.

## Livré (v3)

- Site vitrine FR/EN : accueil, fonctionnalités, thèmes, FAQ, contact, demande d’accès, pages légales, SEO (titres, descriptions, `hreflang`, sitemap, robots, images Open Graph).
- Espace utilisateur : tableau de bord, cartes multiples (profil pro/perso, propriétaire), éditeur avec aperçu mobile/bureau, 6 thèmes dont le thème historique, QR codes personnalisables (PNG/SVG), signatures e-mail (4 mises en page, copie riche Gmail/Outlook/Apple Mail), Wallet Apple/Google (masqué si non configuré), vCard, fonds virtuels, NFC (Web NFC + guide), intégration iframe, statistiques par carte et par organisation, contacts reçus avec consentement RGPD (notes, tags, export CSV protégé et vCard), annuaire, compte (sessions, export des données).
- Organisation : membres et rôles (propriétaire, éditeur, membre), invitations, modèle de marque avec verrous et application aux cartes, webhook HMAC avec historique, import CSV.
- Admin : utilisateurs, organisations, cartes (édition, désactivation, transfert, restauration, restauration de la vCard d’origine), invitations, demandes d’accès (approbation → invitation), messages, statistiques, journal d’audit, système et test SMTP, état des cartes historiques et fichiers `proxy.pac` / `sign.html`.
- Sécurité : CSP stricte sans style inline ni ressource externe, lien magique en deux étapes, contrôle d’origine, limites de débit, uploads ré-encodés, webhooks anti-SSRF, `TRUSTED_PROXIES`.

## Pistes

- Champs personnalisés libres sur les cartes.
- Campagnes de bannières dans les signatures (interface dédiée).
- Synchronisation CRM native (HubSpot, Salesforce) au-delà du webhook.
- SSO Google / Microsoft et synchronisation d’annuaire.
- Déploiement automatique des signatures (Google Workspace, Microsoft 365).
- Numérisation de cartes papier (OCR).
