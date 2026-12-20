# Styling & Motion

## Styling
- Mobile-first, CSS modern/Tailwind (saat diadopsi) dengan token konsisten.
- Hindari UI generik; gunakan spacing/typography kontras jelas.
- Gunakan `dvh` untuk layout full-height, safe-area inset.

## Motion Stack (Wajib)
Gunakan **Lenis + GSAP + Motion**.

### Lenis (Smooth Scroll)
- Inisialisasi sekali di layout client.
- Sinkron dengan ScrollTrigger:
  - `lenis.on('scroll', ScrollTrigger.update)`
  - `gsap.ticker.add((t) => lenis.raf(t * 1000))`
  - `gsap.ticker.lagSmoothing(0)`
- Hentikan/destroy saat unmount.

### GSAP + ScrollTrigger
- Hero intro: timeline stagger.
- Section reveal: fade+translate on enter.
- Parallax: background/shape subtle.
- Pin: section penting saja (jangan berlebihan).
- Batch/stagger untuk list/card.

### Motion
- Route transition: fade + y/scale kecil.
- Modal/drawer/toast: enter/exit animation.
- Button/card micro-interaction.
- Expand/collapse, skeleton/content swap.

## Reduced Motion
```css
@media (prefers-reduced-motion: reduce) { /* disable non-essential motion */ }
```
- Matikan Lenis smooth/parallax/pin.
- Gunakan opacity singkat atau tanpa animasi.

## Performa
- Animate `transform`/`opacity` saja.
- Hindari layout thrash.
- Lazy-load animasi berat.
