<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { get } from 'svelte/store';
  import { claims } from '$lib/stores/session';
  import { me } from '$lib/api/endpoints';

  let exam = $state<any>(null);
  let answers = $state<Record<number, number>>({});
  let loading = $state(true); let submitting = $state(false); let err = $state(''); let ok = $state('');

  const id = $derived($page.params.id ?? '');

  onMount(async () => {
    if (get(claims).role !== 'student') { loading = false; return; }
    try { const res:any = await me.exam(id); exam = res.data ?? res; }
    catch(e:any){ err = e?.data?.errors || e?.message || 'Gagal memuat ujian'; }
    finally { loading=false; }
  });

  function pick(qid:number, oid:number){ answers[qid]=oid; answers = { ...answers }; }

  async function submit() {
    if(!exam) return;
    err=''; ok='';
    const payload = { answers: (exam.questions||[]).map((q:any)=>({ exam_question_id:q.id_exam_question, option_question_id: answers[q.id_exam_question] })) };
    if (payload.answers.some((a:any)=>!a.option_question_id)) { err='Semua soal wajib dijawab.'; return; }
    submitting=true;
    try { const res:any = await me.submit(id, payload); ok = `Jawaban terkirim. Skor: ${res.data?.score ?? '-'}`; }
    catch(e:any){ err = e?.data?.errors || e?.message || 'Gagal submit'; }
    finally { submitting=false; }
  }
</script>

<div class="page">
  {#if loading}<div class="card pad"><div class="skeleton" style="height:260px"></div></div>
  {:else if err && !exam}<div class="alert error">{err}</div>
  {:else if exam}
    <div class="page-head">
      <div>
        <h1>{exam.name_exams}</h1>
        <p>{exam.subject?.name_subject ?? ''} • {exam.date} • {exam.start_lesson}-{exam.end_lesson}</p>
      </div>
      <a class="btn" href={'/me/exams/' + id + '/result'}>Lihat Hasil</a>
    </div>

    {#if err}<div class="alert error">{err}</div>{/if}
    {#if ok}<div class="alert ok">{ok}</div>{/if}

    <div class="stack">
      {#each exam.questions || [] as q, i}
        <div class="card pad">
          <div class="row spread"><strong>Soal {i+1}</strong></div>
          <p style="margin:.75rem 0 1rem">{q.question}</p>
          <div class="stack" style="gap:.5rem">
            {#each q.options || [] as opt}
              <label class="option" class:selected={answers[q.id_exam_question]===opt.id_option_question}>
                <input type="radio" name={'q'+q.id_exam_question} checked={answers[q.id_exam_question]===opt.id_option_question} onchange={() => pick(q.id_exam_question, opt.id_option_question)} />
                <span><strong>{opt.option}.</strong> {opt.description_option}</span>
              </label>
            {/each}
          </div>
        </div>
      {/each}
    </div>
    {#if (exam.questions||[]).length > 0}
      <div class="row"><button class="btn primary" disabled={submitting} onclick={submit}>{submitting ? 'Mengirim...' : 'Kirim Jawaban'}</button></div>
    {:else}
      <div class="empty">Belum ada soal untuk ujian ini.</div>
    {/if}
  {/if}
</div>

<style>
  .option{display:flex;gap:.75rem;align-items:flex-start;padding:.8rem .9rem;border:1px solid var(--line);border-radius:10px;cursor:pointer;transition:all .18s var(--ease);background:#fff}
  .option:hover{border-color:#93ada5;background:#fbfdfc;transform:translateY(-1px)}
  .option.selected{border-color:var(--accent);background:var(--accent-2);box-shadow:0 0 0 3px rgba(31,122,107,.08)}
  .option input{margin-top:.2rem}
</style>
