# API Integration

## Base
- `PUBLIC_API_BASE_URL` (default `http://localhost:8000`).
- Semua request JSON: `Content-Type: application/json`.
- Protected: `Authorization: Bearer <access_token>`.

## Auth
- `POST /api/register` — body: email,password,name,nisn,gender,address,phone,class_id.
- `POST /api/login` — body: email,password. Response `data.token`.
- `POST /api/logout`.

## Refresh Token
Backend dapat merotasi access token saat request protected:
- baca header response `X-New-Refresh-Token` (ekspos CORS).
- jika ada, replace token lokal lalu lanjut.

## Endpoint Mapping
- Profile: `GET /api/me/profile`, `PUT /api/me/profile/update`.
- Student exams: `GET /api/me/exam`, `GET /api/me/exam/{id}`, `POST /api/me/exam/{id}/submit`, `GET /api/me/exam/{id}/result`.
- Teacher exams: `GET /api/teacher/exam`, CRUD `/api/exam/...`.
- Admin master: `/api/role|user|major|level|class|subject|teacher|student...`.
- Questions: `/api/exam/{id_exam}/examquestion...`.
- Results: `GET /api/exam/{id}/results`.

## Error Handling
- 400/422: tampilkan pesan validasi (`errors`/field).
- 401: session invalid -> login.
- 403: akses ditolak.
- 404: data tidak ada.
- 409: konflik (duplicate/submit ganda).
- 429: rate limit (tampilkan tunggu/coba lagi).
- 5xx: pesan umum + retry.

## Konvensi Client
- Satu wrapper fetch (`lib/api/client.ts`).
- Modul endpoint per domain (`lib/api/auth.ts`, `exam.ts`, dst).
- Jangan log token/secret.
