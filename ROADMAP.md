# Roadmap WebCard V2

## Fait (PR #1)

- Site legacy dans `legacy/` + démo `/legacy/`
- API Go, PostgreSQL, migrations (`001`–`003`)
- Auth lien magique, sessions, orgs, invitations, admin, plans / quotas
- Thème Classique, éditeur, QR, signatures, routes publiques UUID, vCard
- **Apple / Google Wallet** (boutons conditionnels, éditeur)
- Docker, CI, tests Go + Vitest, CSP stricte (pas de `style=` dans l’app React)

## Fait (PR #2 — Phase 2 parité HiHello)

| Zone | Fonctionnalité | Statut |
|------|----------------|--------|
| A Partage | QR (existant), **slug** `/card/{slug}`, liens email/SMS/WhatsApp, **widget iframe** (`/embed`, `frame-ancestors *`), **multi-fiches** (profil perso/pro + propriétaire), **polices** (pile locale), **vidéo** (URL / YouTube), page **NFC**, fonds virtuels **PNG 1920×1080** | Livré |
| B Leads | Formulaire public + **consentement RGPD**, carnet org (notes/tags), **export CSV**, **webhook HMAC** `lead.created` | Livré |
| C Analytics | Événements vues, vCard, Wallet, leads ; **tableau de bord org** (`/app/org`) | Livré |
| D Marque | **Brand JSON** org (logo, couleurs, police, mentions), **campagnes bannière** (API), **import CSV** masse, **annuaire** recherchable | Livré (bannière : API + données signature ; upload image à enrichir) |
| E Fonds VC | PNG 1920×1080 thèmes `brand` / `dark` / `minimal`, QR optionnel | Livré |
| F Plus tard | OCR cartes papier, CRM HubSpot/Salesforce, SSO Google/Microsoft + sync annuaire, déploiement auto signatures Gmail/Outlook | **ROADMAP uniquement** |

### Parité vs [HiHello pricing](https://www.hihello.com/pricing) (sans paiement)

| HiHello | WebCard V2 |
|---------|------------|
| Cartes digitales illimitées (selon plan) | Quotas par plan (free → enterprise), enforcement création |
| Partage QR / lien / email / SMS | Oui + WhatsApp + slug |
| Plusieurs cartes par utilisateur | Oui (`profile` personal/pro, `owner_user_id`) |
| Widget embed | iframe + snippet dans l’éditeur |
| Capture leads + CRM sync | Formulaire + carnet + webhook ; CRM natif → F |
| Analytics | Dashboard org 30 j |
| Brand kit / templates org | `organizations.brand` + propagation `json_data` |
| Champs personnalisés | Champs contact + réseaux (pas encore champs custom arbitraires) |
| Virtual backgrounds | PNG API |
| NFC | Doc + URL slug |
| Paper card scan | F |
| SSO / directory sync | F |
| Email signature deployment | Générateur HTML manuel ; auto-deploy → F |

## Reste / améliorations

- Revue Google Wallet production, parité pixel-perfect Classique
- Export carnet **vCard** multi-contacts, édition notes/tags dans l’UI
- UI campagnes bannière (upload image, planification visuelle)
- Champs personnalisés dynamiques type HiHello
- Paiement / facturation (hors scope)
- Import 9 cartes prod, Traefik (ops)