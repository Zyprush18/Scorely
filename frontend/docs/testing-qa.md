# Testing & QA

## Otomatis
- `npm run check` — Svelte/TS check.
- `npm run build` — build lulus.
- Unit test (Vitest) untuk util/API mapper saat ditambah.
- E2E (Playwright) untuk flow kritikal saat UI siap.

## Flow Kritis (manual/e2e)
- Register student -> login -> profile.
- Student: list exam -> detail -> submit (sekali) -> result.
- Teacher: buat exam -> tambah soal/opsi -> lihat results.
- Admin: CRUD master data.
- 401 refresh token / logout.

## QA UI
- Mobile (360px), tablet, desktop.
- Keyboard only.
- Reduced-motion mode.
- Loading/empty/error/429/409 states.
- Cek console error/network.
