<script lang="ts">
  import { onMount } from 'svelte';
  import CrudPage from '$lib/components/ui/CrudPage.svelte';
  import { admin } from '$lib/api/endpoints';
  const api = admin.levels;
  let rows=$state<any[]>([]); let loading=$state(true); let error=$state(''); let saving=$state(false);
  let form=$state<any>({"name_level":""});
  const columns=[{"key":"id_level","label":"ID"},{"key":"name_level","label":"Level"}];
  const fields=[{"key":"name_level","label":"Nama Level"}];
  function reset(){ form = { id:'', name_level:'' }; }
  async function load(){ loading=true; error=''; try{ const res:any = await api.list(); rows = res.data ?? []; } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal memuat'; } finally{loading=false;} }
  onMount(load);
  function onNew(){ reset(); }
  function onEdit(row:any){ form = { id:String(row.id_level), name_level: row.name_level ?? '' }; window.scrollTo({top:0,behavior:'smooth'}); }
  async function onSave(e:SubmitEvent){ e.preventDefault(); saving=true; error=''; try{
    const payload:any = {name_level:form.name_level};
    if(form.id) await api.update(form.id, payload); else await api.create(payload);
    reset(); await load();
  } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal menyimpan'; } finally{saving=false;} }
  async function onDelete(row:any){ if(!confirm('Hapus data ini?')) return; try{ await api.remove(String(row.id_level)); await load(); } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal hapus'; } }
</script>
<CrudPage title="Levels" description="Kelola level kelas." {columns} {rows} {loading} {error} {fields} bind:form={form} {saving} {onNew} {onEdit} {onSave} {onDelete} />
