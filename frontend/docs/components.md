# Components

## Konvensi
- Svelte 5 runes (`$props`, `$state`, `$derived`, `$effect`) seperlunya.
- Komponen kecil, satu tanggung jawab.
- Props eksplisit, typed.

## Struktur Disarankan
```text
src/lib/components/
  ui/          # button,input,modal,drawer,table,toast,badge,skeleton
  layout/      # app-shell, navbar, sidebar
  forms/       # form controls
  exam/        # exam card, question item, timer/status
```

## UI Primitives (prioritas)
- Button (primary/secondary/ghost/danger, loading)
- Input/Select/Textarea + error text
- Card
- Modal + Drawer
- Table + pagination
- Toast/Alert
- Skeleton/EmptyState

## Aturan
- Semua interaktif keyboard-accessible.
- Icon button punya label/`aria-label`.
- Jangan animasi berlebihan; gunakan Motion untuk state transition.
