# Design (UI/UX Blueprint)

> Status: draft awal. **Konfirmasi sebelum implementasi UI halaman.**

## Arah Visual
- Tone: clean, akademik-modern, percaya diri, anti "AI slop".
- Mobile-first, desktop tetap lega.
- Prioritas: kejelasan data ujian/nilai, aksi utama jelas.

## Token Awal (diusulkan)
- Color: netral hangat + aksen teal/biru-hijau (1 aksen utama).
- Surface: light default.
- Typography: sans geometris/humanist untuk UI; angka/tabular untuk skor.
- Radius: 10-14px; spacing 4/8/12/16/24/32.
- Shadow: rendah, fungsional.

## Layout
- Public: centered card/form.
- App: top bar + sidebar (desktop) / bottom nav atau drawer (mobile).
- Content: max-width 1200, card/table hybrid.

## Komponen Kunci
- Nav: top bar + mobile drawer.
- Card: bordered flat (default), media/list-card sesuai konteks.
- Modal: centered dialog; drawer untuk detail/filter mobile.
- Table: minimal bordered, sticky header, horizontal scroll mobile.
- Form: label atas, helper/error inline, tombol primary/secondary/ghost.
- States: skeleton loading, empty state informatif, error retry, toast sukses/gagal.

## Motion (Wajib: Lenis + GSAP + Motion)
### Global
- Lenis: smooth scroll seluruh halaman scrollable.
- Sinkron ScrollTrigger: `lenis.on('scroll', ScrollTrigger.update)` + ticker/raf.

### Route/Page
- Motion: transisi route fade + y(8-16px) / scale(0.98-1), 180-280ms.
- Exit animation wajib untuk modal/drawer/toast/page.

### Hero/Section (landing/dashboard)
- GSAP: hero text stagger (line/word), CTA fade-up.
- GSAP ScrollTrigger: reveal section (opacity 0->1, y 24->0), stagger list/card.
- Parallax ringan background/shape; pin section seperlunya.

### Interaksi
- Motion: hover/tap button/card, focus ring, accordion/expand row.
- Motion: form error shake halus, submit loading, skeleton->content crossfade.
- Toast/banner: slide+fade.

### Reduced Motion
- Jika `prefers-reduced-motion: reduce`: nonaktifkan Lenis/parallax/stagger berat; pakai fade singkat/instan.

## Checklist Sebelum Build UI
Konfirmasi: palette final, font, layout nav, style card/modal/table, tone copy, kebutuhan bahasa/id-en.
