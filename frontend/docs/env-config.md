# Env & Config

## Env
Salin `.env.example` ke `.env` (jangan commit `.env`).

```env
PUBLIC_API_BASE_URL=http://localhost:8000
```

## Aturan
- `PUBLIC_` hanya untuk nilai non-secret yang boleh di client.
- Jangan taruh secret server/JWT di frontend env.
- Config runtime dibaca via `import.meta.env`.
