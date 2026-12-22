<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { teacher } from '$lib/api/endpoints';

  const examId = $derived($page.params.id ?? '');
  let rows = $state<any[]>([]);
  let loading = $state(true);
  let err = $state('');
  let saving = $state(false);
  let form = $state<any>({
    id: '',
    question: '',
    options: [
      { option: 'A', description_option: '', is_correct: true },
      { option: 'B', description_option: '', is_correct: false }
    ]
  });

  async function load() {
    loading = true; err = '';
    try { const res: any = await teacher.questions(examId); rows = res.data ?? []; }
    catch (e: any) { err = e?.data?.errors || e?.message || 'Gagal memuat soal'; }
    finally { loading = false; }
  }
  onMount(load);

  function reset() {
    form = { id: '', question: '', options: [
      { option: 'A', description_option: '', is_correct: true },
      { option: 'B', description_option: '', is_correct: false }
    ]};
  }
  function addOption() {
    const labels = ['A','B','C','D','E'];
    if (form.options.length >= 5) return;
    form.options = [...form.options, { option: labels[form.options.length], description_option: '', is_correct: false }];
  }
  function removeOption(i: number) {
    if (form.options.length <= 2) return;
    form.options = form.options.filter((_: any, idx: number) => idx !== i);
  }
  function setCorrect(i: number) {
    form.options = form.options.map((o: any, idx: number) => ({ ...o, is_correct: idx === i }));
  }
  function edit(row: any) {
    form = {
      id: String(row.id_exam_question),
      question: row.question || '',
      options: (row.options || []).map((o: any) => ({ option: o.option, description_option: o.description_option, is_correct: !!o.is_correct }))
    };
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }
  async function save(e: SubmitEvent) {
    e.preventDefault(); saving = true; err = '';
    try {
      const payload = { question: form.question, options: form.options };
      if (form.id) await teacher.updateQuestion(examId, form.id, payload);
      else await teacher.createQuestion(examId, payload);
      reset(); await load();
    } catch (e: any) { err = e?.data?.errors || e?.message || 'Gagal simpan soal'; }
    finally { saving = false; }
  }
  async function removeRow(row: any) {
    if (!confirm('Hapus soal ini?')) return;
    try { await teacher.deleteQuestion(examId, String(row.id_exam_question)); await load(); }
    catch (e: any) { err = e?.data?.errors || e?.message || 'Gagal hapus'; }
  }
</script>

<div class="page">
  <div class="page-head">
    <div><h1>Kelola Soal</h1><p>Exam #{examId}. Minimal 2 opsi, tepat 1 benar.</p></div>
    <a class="btn" href="/teacher/exams">Kembali</a>
  </div>
  {#if err}<div class="alert error">{err}</div>{/if}

  <div class="card pad">
    <form class="stack" onsubmit={save}>
      <div class="field"><label for="q">Pertanyaan</label><textarea id="q" bind:value={form.question} required></textarea></div>
      <div class="stack">
        <div class="row spread"><strong>Opsi Jawaban</strong><button class="btn sm" type="button" onclick={addOption} disabled={form.options.length>=5}>Tambah Opsi</button></div>
        {#each form.options as opt, i (i)}
          <div class="opt-row">
            <input class="opt-label" bind:value={opt.option} aria-label={'Label opsi ' + (i+1)} />
            <input class="opt-desc" bind:value={opt.description_option} placeholder="Deskripsi jawaban" aria-label={'Deskripsi opsi ' + (i+1)} />
            <label class="radio"><input type="radio" name="correct" checked={opt.is_correct} onchange={() => setCorrect(i)} /> Benar</label>
            <button class="btn sm danger" type="button" onclick={() => removeOption(i)}>Hapus</button>
          </div>
        {/each}
      </div>
      <div class="row"><button class="btn primary" disabled={saving}>{saving ? 'Menyimpan...' : (form.id ? 'Update Soal' : 'Simpan Soal')}</button>{#if form.id}<button class="btn" type="button" onclick={reset}>Batal</button>{/if}</div>
    </form>
  </div>

  <div class="stack">
    {#if loading}<div class="card pad"><div class="skeleton" style="height:120px"></div></div>
    {:else if !rows.length}<div class="empty">Belum ada soal.</div>
    {:else}
      {#each rows as row, idx (row.id_exam_question)}
        <div class="card pad">
          <div class="row spread"><strong>Soal {idx + 1}</strong><div class="row"><button class="btn sm" type="button" onclick={() => edit(row)}>Edit</button><button class="btn sm danger" type="button" onclick={() => removeRow(row)}>Hapus</button></div></div>
          <p style="margin:.75rem 0">{row.question}</p>
          <div class="stack" style="gap:.4rem">
            {#each row.options || [] as o}
              <div class="answer" class:correct={o.is_correct}><strong>{o.option}.</strong> {o.description_option} {o.is_correct ? '✓' : ''}</div>
            {/each}
          </div>
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
  .opt-row{display:grid;grid-template-columns:72px 1fr auto auto;gap:.6rem;align-items:center}
  .opt-label,.opt-desc{min-height:44px;padding:.7rem .85rem;border:1px solid var(--line-strong);border-radius:10px}
  .radio{display:flex;gap:.4rem;align-items:center;font-weight:600;white-space:nowrap}
  .answer{padding:.65rem .8rem;border:1px solid var(--line);border-radius:10px;background:#fff}
  .answer.correct{background:var(--accent-2);border-color:#b9d9d2;color:var(--accent-ink)}
  @media (max-width:800px){.opt-row{grid-template-columns:1fr 1fr;}.opt-desc{grid-column:1/-1}}
</style>
