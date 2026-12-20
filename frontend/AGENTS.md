# AGENTS.md (Frontend Scorely)

## Scope
Frontend SvelteKit untuk Scorely API (`backend/`). Prioritas: UX jelas, aman, ringan, mobile-first.

## Skills / MCP
- Load `svelte-core-bestpractices` + `svelte-code-writer` saat edit `.svelte`/`.svelte.ts/.svelte.js`.
- Gunakan Svelte MCP (`list-sections`, `get-documentation`, `svelte-autofixer`) saat kerja Svelte.
- Untuk UI web/motion: `web-ui-motion` + `impeccable` + `antislop-copywriting` bila relevan.

## Aturan Utama
- Svelte 5 + TypeScript. Jangan pakai pola Svelte lama bila ada idiom Svelte 5.
- Jangan baca/commit `.env`/secret. Pakai `.env.example`.
- API base URL dari `PUBLIC_API_BASE_URL`.
- Auth: Bearer access token; tangani refresh token baru dari header `X-New-Refresh-Token` (sesuai backend).
- Jangan hardcode secret/token. Tangani state loading/empty/error/success.
- Aksesibilitas wajib: label, keyboard nav, focus visible, `prefers-reduced-motion`.
- Mobile-first: target sentuh min 44x44px, input font >= 16px, aman safe-area.

## Motion Stack (Wajib)
Gunakan **Lenis + Motion + GSAP** untuk UI dengan animasi:
- Lenis: smooth scroll (sinkron dengan ScrollTrigger).
- GSAP + ScrollTrigger: hero/section reveal, parallax, pin, stagger.
- Motion (`motion`): transisi route/layout, modal/drawer/toast, micro-interaction, mount/unmount.
Hormati `prefers-reduced-motion`.

## Struktur
- `src/routes/` — halaman & layout.
- `src/lib/api/` — API client/wrapper.
- `src/lib/components/` — komponen UI.
- `src/lib/types/` — tipe DTO.
- `docs/` — dokumen desain/arsitektur.

## Verifikasi
- `npm run check`
- `npm run build`
- Review manual flow auth/exam sesuai role.
