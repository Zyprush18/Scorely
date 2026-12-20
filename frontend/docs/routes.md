# Routes

Peta route awal (SvelteKit). Semua route protected harus cek session + role.

## Public
- `/login` — login.
- `/register` — register student (profil lengkap).

## Student (role: student)
- `/me/profile` — lihat/update profil.
- `/me/exams` — daftar exam kelas (`status`, `is_submitted`).
- `/me/exams/[id]` — detail exam + soal (tanpa kunci).
- `/me/exams/[id]/result` — hasil.

## Teacher (role: teacher)
- `/teacher/exams` — daftar exam milik teacher.
- `/teacher/exams/new` — buat exam.
- `/teacher/exams/[id]` — detail/edit exam.
- `/teacher/exams/[id]/questions` — CRUD soal+opsi.
- `/teacher/exams/[id]/results` — rekap nilai.

## Admin (role: admin)
- `/admin` — dashboard ringkas.
- `/admin/users` — CRUD user.
- `/admin/roles` — CRUD role.
- `/admin/majors` `/admin/levels` `/admin/classes` `/admin/subjects` — master data.
- `/admin/teachers` `/admin/students` — data person.
- `/admin/exams` — list exam + rekap.

## Guard
- Belum login akses protected -> redirect `/login`.
- Role tidak sesuai -> halaman 403.
- Session expired/401 -> clear token -> `/login`.
