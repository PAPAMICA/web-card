# WebCard — frontend

Single-page application (React 19, React Router 7, Vite, Tailwind 4, i18next) served by the Go backend.
It contains the public showcase site (`src/site`), the public card renderer (`src/card`, `src/pages`),
the user space (`src/app`) and the super-admin space (`src/admin`).

```bash
npm ci
npm run dev     # http://localhost:5173, proxies /api, /auth, /brand to the Go server on :8080
npm run build   # type-check + production build into dist/ (served by the backend via WEB_DIST)
npm run lint    # oxlint
npm test -- --run
```

Rules enforced by `src/test/source.test.ts`:

- strict CSP: no `style=` attributes, no external resources; dynamic values go through CSS custom
  properties set with `useCssVars`;
- every UI string lives in `src/i18n/fr.ts` and `src/i18n/en.ts`, which must keep identical keys.
