# Fichiers legacy statiques (hors dépôt)

Ne pas committer ici `proxy.pac` ni `sign.html` de production.

En déploiement, monter un volume sur `/app/legacy-static` contenant au minimum :

- `proxy.pac` — servi sur `/proxy.pac` (`application/x-ns-proxy-autoconfig`)
- `sign.html` — servi sur `/sign.html` (CSP dédiée côté API)

Exemple Docker Compose :

```yaml
volumes:
  - ./deploy/legacy-static:/app/legacy-static:ro
```