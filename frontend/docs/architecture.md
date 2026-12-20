# Architecture

## Tujuan
Frontend SvelteKit untuk operasional ujian sekolah Scorely (admin/teacher/student).

## Stack
- SvelteKit + Svelte 5 + TypeScript.
- Fetch native via wrapper `src/lib/api/client.ts`.
- Motion stack: Lenis + GSAP(ScrollTrigger) + Motion.

## Layer
```text
src/routes      -> page/layout, load data, guard navigasi
src/lib/api     -> HTTP client, endpoint modules, auth header/refresh
src/lib/types   -> DTO/request/response types
src/lib/components -> UI reusable
src/lib/stores  -> state global seperlunya (session/ui)
```

## Auth Flow
1. Login ke `POST /api/login` -> simpan access token (memory + storage yang aman sesuai keputusan implementasi).
2. Request protected kirim `Authorization: Bearer <token>`.
3. Jika backend kirim `X-New-Refresh-Token`, client ganti token aktif.
4. 401/invalid session -> clear session, redirect `/login`.
5. Logout panggil `POST /api/logout`.

## Role & Area
- Public: `/login`, `/register`.
- Student: `/me/profile`, `/me/exams`, `/me/exams/[id]`, `/me/exams/[id]/result`.
- Teacher: `/teacher/exams`, `/teacher/exams/[id]/questions`, `/teacher/exams/[id]/results`.
- Admin: `/admin/*` (master data, users, exams recap).

## Prinsip
- Mobile-first, accessible, predictable states.
- API error dipetakan ke pesan UI (validation/conflict/not found/rate limit).
- Jangan duplikasi logic fetch; pusatkan di `lib/api`.
