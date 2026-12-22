<script lang="ts">
  import { onMount } from 'svelte';
  import CrudPage from '$lib/components/ui/CrudPage.svelte';
  import { admin } from '$lib/api/endpoints';
  const api = admin.users;
  let rows=$state<any[]>([]); let loading=$state(true); let error=$state(''); let saving=$state(false);
  let form=$state<any>({"email":"","password":"","role_id":""});
  const columns=[{"key":"id_user","label":"ID"},{"key":"email","label":"Email"},{"key":"role_id","label":"Role ID"}];
  const fields=[{"key":"email","label":"Email","type":"email"},{"key":"password","label":"Password","type":"password"},{"key":"role_id","label":"Role ID","type":"number"}];
  function reset(){ form = { id:'', email:'',password:'',role_id:'' }; }
  async function load(){ loading=true; error=''; try{ const res:any = await api.list(); rows = res.data ?? []; } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal memuat'; } finally{loading=false;} }
  onMount(load);
  function onNew(){ reset(); }
  function onEdit(row:any){ form = { id:String(row.id_user), email: row.email ?? '',password: row.password ?? '',role_id: row.role_id ?? '' }; window.scrollTo({top:0,behavior:'smooth'}); }
  async function onSave(e:SubmitEvent){ e.preventDefault(); saving=true; error=''; try{
    const payload:any = {email:form.email,password:form.password,role_id:Number(form.role_id)};
    if(form.id) await api.update(form.id, payload); else await api.create(payload);
    reset(); await load();
  } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal menyimpan'; } finally{saving=false;} }
  async function onDelete(row:any){ if(!confirm('Hapus data ini?')) return; try{ await api.remove(String(row.id_user)); await load(); } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal hapus'; } }
</script>
<CrudPage title="Users" description="Kelola user." {columns} {rows} {loading} {error} {fields} bind:form={form} {saving} {onNew} {onEdit} {onSave} {onDelete} />
