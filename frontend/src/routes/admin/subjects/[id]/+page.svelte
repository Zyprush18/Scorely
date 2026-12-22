<script lang="ts">
  import { page } from '$app/stores';
  import { admin } from '$lib/api/endpoints';
  import { goto } from '$app/navigation';

  const subjectId = $derived(Number($page.params.id ?? ''));
  let subject = $state<any>(null);
  let rows = $state<any[]>([]);
  let loading = $state(true);
  let err = $state('');

  async function load() {
    loading = true; err = '';
    // 1. Muat subject terlebih dahulu
    try {
      const s: any = await admin.subjects.show(String(subjectId));
      subject = s.data ?? s ?? null;
      if (!subject || !subject.id_subject) { err = 'Subject tidak ditemukan'; loading = false; return; }
    } catch (e: any) {
      err = e?.data?.errors || e?.message || 'Gagal memuat subject';
      loading = false;
      return;
    }

    // 2. Muat exam terpisah (gagal tidak memblokir detail subject)
    try {
      const res: any = await admin.exams.list();
      const all = res.data ?? [];
      rows = all.filter((r: any) => r.subject?.id_subject === subjectId);
    } catch (e: any) {
      rows = [];
    } finally { loading = false; }
  }

  $effect(() => {
    if (!subjectId) { goto('/admin/subjects'); return; }
    load();
  });
</script>

<div class="page">
  <div class="page-head">
    <div>
      <h1>Detail Subject</h1>
      <p class="muted">Mata pelajaran dan ujian yang dibuat guru.</p>
    </div>
    <a class="btn" href="/admin/subjects">Kembali</a>
  </div>
  {#if err}<div class="alert error">{err}</div>{/if}
  {#if loading}<div class="pad"><div class="skeleton" style="height:160px"></div></div>{/if}
  {#if subject}
    <div class="card pad">
      <div class="row spread">
        <div>
          <h2 style="margin:0">{subject.name_subject}</h2>
          <p class="muted" style="margin:.2rem 0 0">Semester: {subject.semester}</p>
        </div>
        <a class="btn primary" href="/admin/exams">Lihat semua ujian</a>
      </div>
    </div>
    <div class="card">
      <div class="pad"><strong style="font-size:1rem">Daftar Ujian</strong></div>
      {#if !rows.length}<div class="empty" style="margin:1rem">Belum ada ujian untuk subject ini.</div>
      {:else}
        <div class="table-wrap" style="border:0">
          <table>
            <thead><tr><th>Nama</th><th>Tanggal</th><th>Jam</th><th>Kelas</th><th>Aksi</th></tr></thead>
            <tbody>
              {#each rows as r (r.id_exam)}
                <tr>
                  <td>{r.name_exam || r.name_exams || '-'}</td>
                  <td>{(r.date || '').slice(0, 10)}</td>
                  <td>{r.start_lesson} - {r.end_lesson}</td>
                  <td>{r.class_id}</td>
                  <td class="row"><a class="btn sm" href={'/admin/exams/' + r.id_exam + '/questions'}>Lihat Soal</a></td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .page-head { display:flex; gap:1rem; justify-content:space-between; align-items:flex-start; flex-wrap:wrap }
  .page-head h1 { margin:0; font-size:clamp(1.4rem,2vw,1.9rem); letter-spacing:-.02em }
  .page-head p { margin:.25rem 0 0; color:var(--muted) }
</style>
