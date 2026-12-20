# Scorely

REST API manajemen ujian sekolah (Go, GORM, JWT, Redis).

## Fitur
- Auth JWT (access token) + refresh token rotation (Redis), auto-refresh via middleware.
- RBAC: `admin`, `teacher`, `student`.
- CRUD: role, user, major, level, class, subject, teacher, student, exam, exam question + options.
- Exam per kelas (`class_id`), soal pilihan ganda (2-5 opsi, 1 benar), submit sekali, rekap nilai.
- Multi-DB GORM: MySQL/PostgreSQL/SQLite/GaussDB.
- Validasi request, error response konsisten, logging file.
- Security: rate limit login/register, request body limit 1MB, CORS allowlist, timeout + graceful shutdown.
- Swagger/OpenAPI docs (`swaggo`).

## Tech Stack
- Go 1.26, `net/http` `ServeMux`
- GORM, Redis (`go-redis`)
- JWT (`golang-jwt/jwt/v5`)
- Validator (`go-playground/validator`)
- Swagger (`swaggo/swag`, `http-swagger`)

## Struktur (ringkas)
```text
cmd/main.go            # entrypoint
config/                # env, redis
database/              # koneksi DB + auto-migrate
routes/web.go          # routing + server
middleware/            # auth, security, recover
handlers/              # HTTP handlers
service/               # business logic
repository/            # data access (GORM)
models/                # entity/request/response
helper/                # helper, jwt, pagination, validation
docs/                  # swagger generated
```

## Konfigurasi Environment
Salin template env lalu isi nilai:
```bash
cp ".env example" .env
```

Contoh variabel (`.env`):
```env
APP_ENV=development
TRUSTED_PROXY=false
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173

DB_CONNECTION=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=scorely
DB_USERNAME=root
DB_PASSWORD=

JWT_SECRET_KEY=your-jwt-secret
REFRESH_SECRET_KEY=your-refresh-secret

REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
```

Catatan:
- Jangan commit `.env`/secret asli. Gunakan `.env.example` / `.env example` sebagai template.
- `TRUSTED_PROXY=true` hanya jika app di belakang reverse proxy tepercaya (untuk baca `X-Forwarded-For` rate limit).

## Menjalankan
Prasyarat: Go 1.26+, Database, Redis.

```bash
go mod tidy
go run ./cmd
```
Server default: `http://localhost:8000`.

## Swagger
- UI: `http://localhost:8000/swagger/index.html`
- Generate ulang docs:
```bash
swag init -g cmd/main.go -o docs
```

## Auth
- `POST /api/register` — register **student** (sekaligus isi profil). Field wajib: `email,password,name,nisn,gender,address,phone,class_id`.
- `POST /api/login` — login, mengembalikan access token (`token`). Refresh token disimpan di Redis.
- `POST /api/logout` — logout (butuh Bearer token).

Gunakan header:
```http
Authorization: Bearer <access_token>
```

Saat access token expired tapi refresh token valid, middleware merotasi token dan mengirim access token baru di response/header `X-New-Refresh-Token` (request asli tetap diproses).

## Endpoint Utama

### Public
| Method | Path | Deskripsi |
|---|---|---|
| POST | `/api/register` | Register student + profil |
| POST | `/api/login` | Login |

### Authenticated
| Method | Path | Role | Deskripsi |
|---|---|---|---|
| POST | `/api/logout` | admin,teacher,student | Logout |

### Role/User/Master (admin)
| Resource | Endpoint |
|---|---|
| Role | `GET /api/role`, `POST /api/role/add`, `GET/PUT/DELETE /api/role/{id}(/update|/delete)` |
| User | `GET /api/user`, `POST /api/user/add`, `GET/PUT/DELETE /api/user/{id}(/update|/delete)` |
| Major | `GET /api/major`, `POST /api/major/add`, `GET/PUT/DELETE /api/major/{id}(/update|/delete)` |
| Level | `GET /api/level`, `POST /api/level/add`, `GET/PUT/DELETE /api/level/{id}(/update|/delete)` |
| Class | `GET /api/class`, `POST /api/class/add`, `GET/PUT/DELETE /api/class/{id}(/update|/delete)` |
| Subject | `GET /api/subject`, `POST /api/subject/add`, `GET/PUT/DELETE /api/subject/{id}(/update|/delete)` |
| Teacher | `GET /api/teacher`, `POST /api/teacher/add`, `GET/PUT/DELETE /api/teacher/{id}(/update|/delete)` |
| Student (admin) | `GET /api/student`, `POST /api/student/add`, `GET/PUT/DELETE /api/student/{id}(/update|/delete)` |

### Profil Student (self)
| Method | Path | Role | Deskripsi |
|---|---|---|---|
| GET | `/api/me/profile` | student | Lihat profil sendiri |
| PUT | `/api/me/profile/update` | student | Update profil sendiri |

### Exam
| Method | Path | Role | Deskripsi |
|---|---|---|---|
| GET | `/api/exam` | admin | List semua exam |
| GET | `/api/teacher/exam` | teacher | List exam milik teacher (dari JWT) |
| POST | `/api/exam/{subject_id}/add` | admin,teacher | Buat exam (wajib `class_id`, jadwal valid) |
| GET | `/api/exam/{id}` | admin,teacher | Detail exam |
| PUT | `/api/exam/{id}/update` | admin,teacher | Update exam |
| DELETE | `/api/exam/{id}/delete` | admin,teacher | Hapus exam |
| GET | `/api/exam/{id}/results` | admin,teacher | Rekap nilai exam |

### Exam Question + Opsi
| Method | Path | Role | Deskripsi |
|---|---|---|---|
| GET | `/api/exam/{id_exam}/examquestion` | admin,teacher | List soal exam |
| POST | `/api/exam/{id_exam}/examquestion/add` | admin,teacher | Tambah soal + opsi |
| GET | `/api/exam/{id_exam}/examquestion/{id}` | admin,teacher | Detail soal |
| PUT | `/api/exam/{id_exam}/examquestion/{id}/update` | admin,teacher | Update soal + opsi |
| DELETE | `/api/exam/{id_exam}/examquestion/{id}/delete` | admin,teacher | Hapus soal |

Aturan soal: minimal 2, maksimal 5 opsi; opsi unik; tepat 1 `is_correct=true`.

### Student Exam (self)
| Method | Path | Role | Deskripsi |
|---|---|---|---|
| GET | `/api/me/exam` | student | List exam sesuai kelas student (`status`, `is_submitted`) |
| GET | `/api/me/exam/{id}` | student | Detail exam + soal (tanpa kunci jawaban) |
| POST | `/api/me/exam/{id}/submit` | student | Submit jawaban (sekali saja) |
| GET | `/api/me/exam/{id}/result` | student | Lihat hasil sendiri |

Aturan submit/nilai:
- Student hanya bisa akses exam kelasnya.
- Submit hanya saat window jadwal aktif (`date/start_lesson/end_lesson`).
- Submit dobel ditolak (`409`).
- Semua soal wajib dijawab; option harus milik soal terkait.
- Result tetap bisa diakses setelah exam berakhir.

## Format Response
```json
{
  "code": 200,
  "message": "Success",
  "data": {},
  "token": "",
  "errors": null,
  "pagination": {
    "page": 1,
    "total_data": 100,
    "perpage": 10,
    "total_page": 10,
    "prev": "",
    "next": "/api/role?page=2&perpage=10"
  }
}
```
Field `errors` berisi detail validasi/error. Field `code`/`pagination` muncul sesuai konteks.

## Catatan Keamanan/Operasional
- Rate limit: login (per email+IP dan per IP), register (per IP).
- Request body dibatasi 1MB.
- CORS origin dari env `CORS_ALLOWED_ORIGINS`.
- Server memakai timeout + graceful shutdown.
- GORM auto-migrate dijalankan saat startup.
