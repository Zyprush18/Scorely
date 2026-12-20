# Accessibility

- Semantik HTML dulu (button/link/form/nav/main).
- Semua aksi bisa keyboard (Tab/Enter/Space/Escape).
- Focus visible jelas.
- Label untuk input; error terhubung (`aria-describedby`).
- Kontras warna cukup.
- Target sentuh >= 44x44px.
- Dialog/drawer: trap focus, close Esc, restore focus.
- Toast/status penting: `aria-live` bila perlu.
- `prefers-reduced-motion` dipatuhi.
- Gambar bermakna punya `alt`.
