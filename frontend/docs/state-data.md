# State & Data

## Prinsip
- Server data: fetch via API wrapper; jangan duplikasi sumber kebenaran.
- UI state lokal: komponen/Svelte state.
- Global state hanya untuk session/user + UI global (toast/theme).

## Session
- Simpan access token + user minimal (id/role) dengan strategi aman.
- Sediakan `auth` store/helper: `login`, `logout`, `setToken`, `getToken`.
- Saat `X-New-Refresh-Token` diterima: update token.

## Fetching
- Gunakan load function SvelteKit untuk data page awal bila cocok.
- Mutasi (create/update/delete/submit) via action/fetch client + refresh data.
- Tampilkan state: loading, empty, error+retry, success.

## Form
- Validasi client-side ringan (required/format) + tampilkan error server 422.
- Disable submit saat loading; cegah double submit.

## Exam Flow
- List exam: tampilkan `status` dan `is_submitted`.
- Detail: render soal/opsi; tanpa kunci jawaban.
- Submit: konfirmasi; handle 409 (sudah submit) sebagai state final.
- Result: tampilkan skor/ringkasan; tetap bisa dibuka setelah window selesai.
