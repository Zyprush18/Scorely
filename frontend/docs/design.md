# Design (UI/UX Blueprint)

## Status
Locked untuk implementasi awal (bisa diiterasi).

## Keputusan
- Arah: **Clean akademik** (light, tenang, profesional).
- Warna: netral hangat + aksen teal `#1f7a6b` (aksen tunggal).
- Font: Plus Jakarta Sans (UI), numerik tabular untuk skor bila perlu.
- Density/radius: lega, radius 12px, shadow rendah.
- Layout: **Sidebar + topbar** (desktop), mobile drawer.
- Komponen: **Bordered clean** (card flat bordered, modal centered, table minimal sticky header, form label-atas + inline error).
- Motion: **Subtle & crisp**. Wajib stack **Lenis + GSAP(ScrollTrigger) + Motion**.
- i18n: belum (Indonesia).

## Interaksi (Wajib, tidak flat)
- Button: hover lift + shadow halus, active press (`scale` kecil), focus ring jelas, loading/disabled.
- Input/select/textarea: hover border, focus ring accent, error state jelas.
- Card/link clickable: hover translate kecil + border/shadow berubah.
- Row/menu item: hover background/shift halus.
- Modal/drawer/toast: enter/exit animation.
- Semua interaksi punya state: hover/focus/active/disabled/loading/empty/error/success.

## Motion Spec
- Lenis: smooth scroll global, sinkron dengan ScrollTrigger.
- GSAP: reveal section/card stagger (fade + y 16-24px), hero/heading stagger ringan, optional parallax sangat halus.
- Motion: transisi route (`opacity+y`), micro-interaction press/hover, mount/unmount komponen overlay.
- Durasi: 180-280ms micro, 450-600ms reveal. Easing: `cubic-bezier(.22,1,.36,1)`.
- `prefers-reduced-motion: reduce`: matikan Lenis/parallax/stagger; transisi minimal/fade.

## Aksesibilitas
- Kontras cukup, focus visible, keyboard penuh.
- Target sentuh >= 44x44px, input font >= 16px.
- Label/error/aria untuk form & dialog.

## Halaman Awal
- Public: login, register.
- Student: profil, list exam, detail/submit, result.
- Teacher: exam CRUD, soal+opsi, hasil.
- Admin: dashboard + master data CRUD.