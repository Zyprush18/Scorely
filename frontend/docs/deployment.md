# Deployment

## Build
```bash
npm install
npm run build
npm run preview
```

## Adapter
- Default: `@sveltejs/adapter-auto`.
- Pilih adapter sesuai target (Node/Vercel/Static) sebelum produksi.

## Checklist
- `PUBLIC_API_BASE_URL` mengarah ke backend benar.
- CORS backend mengizinkan origin frontend.
- HTTPS di produksi.
- Route fallback SPA/SSR sesuai adapter.
