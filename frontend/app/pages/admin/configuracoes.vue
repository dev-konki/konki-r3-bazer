<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Configurações' })
const { avisar } = useAviso()
const Prototipo = __PROTOTIPO__ ? defineAsyncComponent(() => import('~/components/ConfiguracoesPrototipo.vue')) : undefined
const api = useApi()
const { data: gerais, error: semGerais, refresh } = await useFetch<{ diasPublicacao: number, cidade: string, uf: string }>('/api/admin/configuracoes')
const ocupado = ref(false)
async function salvarGerais() {
  ocupado.value = true
  if (await api('/admin/configuracoes', { method: 'PUT', body: gerais.value! }) !== undefined) {
    await refresh()
    avisar('Configurações salvas')
  }
  ocupado.value = false
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Configurações</h1>
    <p v-if="semGerais" role="alert" class="cartao mt-6 p-8">Não deu para carregar. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <form v-else-if="gerais" class="cartao mt-6 grid gap-4 p-5 sm:grid-cols-[1fr_6rem]" @submit.prevent="salvarGerais">
      <label class="font-medium">Cidade atendida <input v-model="gerais.cidade" required maxlength="100" class="campo mt-1"></label>
      <label class="font-medium">UF <input v-model="gerais.uf" required maxlength="2" class="campo mt-1 uppercase"></label>
      <p class="-mt-2 text-sm text-nevoa sm:col-span-2">Vale para todas as lojas. O "Ver no mapa" usa a cidade para achar o endereço.</p>
      <label class="font-medium sm:col-span-2">Dias na vitrine <input v-model.number="gerais.diasPublicacao" type="number" min="15" max="365" required class="campo mt-1 block w-28!" aria-describedby="ajuda-dias"></label>
      <p id="ajuda-dias" class="-mt-2 text-sm text-nevoa sm:col-span-2">No fim do prazo, o produto sai da vitrine, e a loja pode renovar. Uma mudança vale para as próximas publicações e renovações.</p>
      <div><button class="botao" :disabled="ocupado">Salvar</button></div>
    </form>
    <component :is="Prototipo" v-if="Prototipo" />
  </div>
</template>
