<script lang="ts">
  let { title, description, columns, rows, loading, error, fields, form = $bindable(), onSave, onDelete, onEdit, onNew, onRowClick = null as ((row:any)=>void)|null, rowHref = null as ((row:any)=>string)|null, saving=false } = $props();
</script>
<div class="page">
  <div class="page-head">
    <div><h1>{title}</h1><p>{description}</p></div>
    <button class="btn primary" type="button" onclick={onNew}>Tambah</button>
  </div>
  {#if error}<div class="alert error">{error}</div>{/if}
  <div class="card pad">
    <form class="grid" style="grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:1rem;align-items:end" onsubmit={onSave}>
      {#each fields as f (f.key)}
        <div class="field" style={f.full ? 'grid-column:1/-1' : ''}>
          <label for={f.key}>{f.label}</label>
          {#if f.type === 'textarea'}
            <textarea id={f.key} bind:value={form[f.key]} required={f.required ?? false}></textarea>
          {:else if f.type === 'select'}
            <select id={f.key} bind:value={form[f.key]} required={f.required ?? false}>
              <option value="">Pilih...</option>
              {#each (f.options || []) as o (o.value)}<option value={o.value}>{o.label}</option>{/each}
            </select>
          {:else}
            <input id={f.key} type={f.type || 'text'} bind:value={form[f.key]} required={f.required ?? false} />
          {/if}
        </div>
      {/each}
      <div><button class="btn primary" disabled={saving}>{saving ? 'Menyimpan...' : (form.id ? 'Update' : 'Simpan')}</button></div>
    </form>
  </div>
  <div class="card">
    {#if loading}
      <div class="pad"><div class="skeleton" style="height:180px"></div></div>
    {:else if !rows?.length}
      <div class="empty" style="margin:1rem">Belum ada data.</div>
    {:else}
      <div class="table-wrap" style="border:0;border-radius:var(--radius)">
        <table>
          <thead><tr>{#each columns as c (c.key)}<th>{c.label}</th>{/each}<th>Aksi</th></tr></thead>
          <tbody>
            {#each rows as row, i (row.id_role ?? row.id_user ?? row.id_major ?? row.id_level ?? row.id_class ?? row.id_subject ?? row.id_student ?? row.id_teacher ?? row.id_exam ?? i)}
              <tr>
                {#each columns as c (c.key)}<td>{row[c.key] ?? '-'}</td>{/each}
                <td class="row">
                  {#if rowHref}
                    <a class="btn sm" href={rowHref(row)}>Detail</a>
                  {:else if onRowClick}
                    <button class="btn sm" type="button" onclick={() => onRowClick(row)}>Detail</button>
                  {/if}
                  <button class="btn sm" type="button" onclick={() => onEdit(row)}>Edit</button>
                  <button class="btn sm danger" type="button" onclick={() => onDelete(row)}>Hapus</button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </div>
</div>
