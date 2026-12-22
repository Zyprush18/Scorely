<script lang="ts">
  import { onMount } from 'svelte';
  import CrudPage from '$lib/components/ui/CrudPage.svelte';
  import { admin } from '$lib/api/endpoints';
  const api = admin.teachers;
  let rows=$state<any[]>([]); let loading=$state(true); let error=$state(''); let saving=$state(false);
  let form=$state<any>({id:'',name:'',nip:'',phone:'',address:'',user_id:''});
  const columns=[{key:'id_teacher',label:'ID'},{key:'name',label:'Nama'},{key:'nip',label:'NIP'},{key:'user_id',label:'User ID'}];
  const fields=[{key:'name',label:'Nama'},{key:'nip',label:'NIP'},{key:'phone',label:'Phone'},{key:'address',label:'Alamat',type:'textarea',full:true},{key:'user_id',label:'User ID',type:'number'}];
  function reset(){ form={id:'',name:'',nip:'',phone:'',address:'',user_id:''}; }
  async function load(){ loading=true; error=''; try{ const res:any = await api.list(); rows=res.data??[]; } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal memuat'; } finally{loading=false;} }
  onMount(load);
  function onNew(){ reset(); }
  function onEdit(row:any){ form={id:String(row.id_teacher),name:row.name??'',nip:row.nip??'',phone:String(row.phone??''),address:row.address??'',user_id:String(row.user_id??'')}; window.scrollTo({top:0,behavior:'smooth'}); }
  async function onSave(e:SubmitEvent){ e.preventDefault(); saving=true; error=''; try{
    const payload={name:form.name,nip:form.nip,phone:form.phone,address:form.address,user_id:Number(form.user_id)};
    if(form.id) await api.update(form.id,payload); else await api.create(payload);
    reset(); await load();
  } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal menyimpan'; } finally{saving=false;} }
  async function onDelete(row:any){ if(!confirm('Hapus data ini?')) return; try{ await api.remove(String(row.id_teacher)); await load(); } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal hapus'; } }
</script>
<CrudPage title="Teachers" description="Kelola data guru." {columns} {rows} {loading} {error} {fields} bind:form={form} {saving} {onNew} {onEdit} {onSave} {onDelete} />
