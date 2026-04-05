# Frontend (React + Vite)

```bash
npm install
npm run dev
```

Uses Vite dev proxy: `/api` → `http://localhost:8080`. Optional `VITE_API_BASE_URL` in `.env` (see `.env.example`). Production build is static assets; [`Dockerfile`](./Dockerfile) serves via nginx and proxies `/api` to a backend host named `backend`.

See [`../docs/api.md`](../docs/api.md) for API shapes.
