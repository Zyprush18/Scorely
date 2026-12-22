<script lang="ts">
  import { onMount } from 'svelte';
  import { admin } from '$lib/api/endpoints';
  let stats = $state({users:0,students:0,teachers:0,exams:0}); let loading=$state(true);
  onMount(async()=>{ try{
    const [u,s,t,e] = await Promise.all([admin.users.list('?perpage=1'), admin.students.list('?perpage=1'), admin.teachers.list('?perpage=1'), admin.exams.list('?perpage=1')]);
    stats = { users:(u as any).pagination?.total_data ?? (u as any).data?.length ?? 0, students:(s as any).pagination?.total_data ?? (s as any).data?.length ?? 0, teachers:(t as any).pagination?.total_data ?? (t as any).data?.length ?? 0, exams:(e as any).pagination?.total_data ?? (e as any).data?.length ?? 0 };
  } catch{} finally{loading=false;} });
  const cards = $derived([{label:'Users',value:stats.users,href:'/admin/users'},{label:'Students',value:stats.students,href:'/admin/students'},{label:'Teachers',value:stats.teachers,href:'/admin/teachers'},{label:'Exams',value:stats.exams,href:'/admin/exams'}]);
</script>
<div class="page">
  <div class="page-head"><div><h1>Dashboard Admin</h1><p>Ringkasan data Scorely.</p></div></div>
  <div class="grid cards">
    {#each cards as c}
      <a class="card pad interactive" href={c.href}>
        <p class="muted">{c.label}</p>
        <h2 style="font-size:2rem;margin-top:.35rem">{loading ? '…' : c.value}</h2>
      </a>
    {/each}
  </div>
</div>
