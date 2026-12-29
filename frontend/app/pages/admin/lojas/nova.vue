<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Cadastrar loja' })
const { avisar } = useAviso()
const api = useApi()
const { data: empresas, error, refresh } = await useFetch<EmpresaGerida[]>('/api/admin/empresas')
const form = reactive({ empresaId: '', empresa: '', dono: '', email: '', nome: '', slug: '', whatsapp: '', endereco: '' })
const slug = computed(() => criarSlug(form.slug || form.nome))
const ocupado = ref(false)

async function salvar() {
  const { empresaId, empresa, dono, email, ...loja } = form
  ocupado.value = true
  const r = await api<DonoConvidado>('/admin/lojas', {
    method: 'POST',
    body: { ...loja, slug: slug.value, ...(empresaId === 'nova' ? { empresa: { nome: empresa, dono: { nome: dono, email } } } : { empresaId }) },
  })
  ocupado.value = false
  if (!r) return
  avisar(`${form.nome} cadastrada. ${textoConvite(r)}`)
  return navigateTo(`/admin/lojas/${r.id}`)
}
</script>

<template>
  <form @submit.prevent="salvar">
    <NuxtLink to="/admin/lojas" class="link link-primary">Voltar às lojas</NuxtLink>
    <h1 class="mt-3 text-2xl sm:text-3xl">Cadastrar loja</h1>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar as empresas. <button type="button" class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <section class="cartao mt-6 grid gap-4 p-4 sm:p-5 sm:grid-cols-2">
      <h2 class="text-lg sm:col-span-2">Empresa</h2>
      <label class="font-medium sm:col-span-2">Empresa da loja
        <select v-model="form.empresaId" required class="select w-full mt-1">
          <option value="" disabled>Escolha</option>
          <option value="nova">Nova empresa</option>
          <option v-for="e in empresas" :key="e.id" :value="e.id">{{ e.nome }}, de {{ e.dono.nome }}</option>
        </select>
      </label>
      <template v-if="form.empresaId === 'nova'">
        <label class="font-medium sm:col-span-2">Nome da empresa <input v-model="form.empresa" required maxlength="100" class="input w-full mt-1"></label>
        <label class="font-medium">Nome do dono <input v-model="form.dono" required maxlength="100" class="input w-full mt-1"></label>
        <label class="font-medium">E-mail do dono <input v-model="form.email" type="email" required maxlength="200" class="input w-full mt-1"></label>
        <p class="text-sm text-base-content/70 sm:col-span-2">O dono recebe um convite por e-mail para criar a senha. Se já tiver conta, a loja aparece no painel dele.</p>
      </template>
    </section>
    <section class="cartao mt-6 grid gap-4 p-4 sm:p-5 sm:grid-cols-6">
      <h2 class="text-lg sm:col-span-6">Loja</h2>
      <label class="font-medium sm:col-span-6">Nome <input v-model="form.nome" required maxlength="100" class="input w-full mt-1"></label>
      <label class="font-medium sm:col-span-6">Endereço da página
        <input v-model="form.slug" maxlength="100" :placeholder="criarSlug(form.nome) || 'nome-da-loja'" class="input w-full mt-1">
        <span class="mt-1 block text-sm font-normal text-base-content/70">/lojas/{{ slug || 'nome-da-loja' }}</span>
      </label>
      <label class="font-medium sm:col-span-6">WhatsApp, com DDD <input v-model="form.whatsapp" type="tel" required placeholder="(11) 98888-7777" class="input w-full mt-1"></label>
      <label class="font-medium sm:col-span-6">Endereço <input v-model="form.endereco" maxlength="200" class="input w-full mt-1"></label>
    </section>
    <p class="mt-4 text-base-content/70">A loja só aparece na vitrine depois de ter uma licença.</p>
    <button class="btn btn-primary mt-4" :disabled="ocupado">Cadastrar loja</button>
  </form>
</template>
