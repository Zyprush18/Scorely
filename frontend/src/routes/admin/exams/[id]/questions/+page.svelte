<script lang="ts">
  import { page } from '$app/stores';
  import { admin } from '$lib/api/endpoints';

  const examId = $derived($page.params.id ?? '');
  let exam = $state<any>(null);
  let rows = $state<any[]>([]);
  let loading = $state(true);
  let err = $state('');

  async function load() {
    loading = true; err = '';
    try {
      const eRes: any = await admin.exams.exam(examId);
      exam = eRes.data ?? eRes ?? null;
      if (!exam || !exam.id_exam) { err = 'Exam tidak ditemukan'; loading = false; return; }

      const qRes: any = await admin.exams.questions(examId);
      rows = qRes.data ?? [];
    } catch (e: any) {
      err = e?.data?.errors || e?.message || 'Gagal memuat detail exam';
    } finally { loading = false; }
  }

  $effect(() => {
    if (!examId) return;
    load();
  });
</script>

<div class="page">
  <div class="page-head">
    <div>
      <h1>Soal Ujian (Read-only)</h1>
      <p class="muted">{exam?.name_exam || 'Exam #' + examId} — hanya melihat soal dan jawaban benar.</p>
    </div>
    <a class="btn" href="/admin/exams">Kembali</a>
  </div>
  {#if err}<div class="alert error">{err}</div>{/if}
  {#if loading}
    <div class="pad"><div class="skeleton" style="height:180px"></div></div>
  {:else if !exam}
    <div class="empty">Exam tidak ditemukan.</div>
  {:else if !rows.length}
    <div class="card pad">
      <p>Exam <strong>{exam.name_exam}</strong> belum punya soal.</p>
      <a class="btn" href="/admin/exams">Kembali</a>
    </div>
  {:else}
    <div class="stack">
      {#each rows as row, idx (row.id_exam_question)}
        <div class="card pad">
          <div class="row spread">
            <strong>Soal {idx + 1}</strong>
          </div>
          <p style="margin:.75rem 0">{row.question}</p>
          <div class="stack" style="gap:.4rem">
            {#each row.options || [] as o (o.id_option_question)}
              <div class={['answer', o.is_correct && 'correct']}>
                <strong>{o.option}.</strong> {o.description_option}
                {#if o.is_correct}<span class="badge ok">Benar</span>{/if}
              </div>
            {/each}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .answer { display:flex; align-items:center; justify-content:space-between; gap:.5rem; padding:.65rem .8rem; border:1px solid var(--line); border-radius:10px; background:#fff }
  .answer.correct { background:var(--accent-2); border-color:#b9d9d2; color:var(--accent-ink) }
</style>
