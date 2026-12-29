<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Escolher os produtos que ficam' })
const { acesso, pode } = useAcesso()
const { avisar } = useAviso()
const api = useApi()
const loja = acesso.value!
const caminho = `/lojas/${loja.id}/vitrine/revisao`
const { data, error, refresh } = await useFetch<RevisaoVitrine>(`/api${caminho}`, { immediate: pode('produtos.publicar') })
const ficam = ref<string[]>([])
watch(data, (d) => { ficam.value = d?.produtos.filter(p => p.fica).map(p => p.id) ?? [] }, { immediate: true })
const cheio = computed(() => ficam.value.length >= (data.value?.limite ?? 0))

const ocupado = ref(false)
async function salvar() {
  ocupado.value = true
  const certo = await api(caminho, { method: 'PUT', body: { licencaId: data.value!.licencaId, ids: ficam.value } }) !== undefined
  ocupado.value = false
  if (!certo) return
  avisar('Escolha salva')
  await navigateTo(`/painel/${loja.slug}/produtos`)
}
</script>

<template>
  <div>
    <NuxtLink :to="`/painel/${loja.slug}/produtos`" class="link link-primary">Voltar aos produtos</NuxtLink>
    <h1 class="mt-3 text-2xl sm:text-3xl">Escolher os produtos que ficam</h1>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <p v-else-if="!data?.necessaria" class="cartao mt-6 p-5 sm:p-8 text-base-content/70">Não há nada para escolher: os produtos na vitrine cabem no plano.</p>
    <form v-else @submit.prevent="salvar">
      <p class="mt-2 max-w-prose">Em {{ formatarData(data.inicio) }} começa o plano {{ data.plano }}, com {{ contar(data.limite, 'produto', 'produtos') }} na vitrine. Os outros voltam a ser rascunho, sem perder nada.</p>
      <p class="mt-2 max-w-prose text-base-content/70">{{ data.escolheu ? 'Você já escolheu, e pode trocar até lá.' : 'Já marcamos os publicados mais recentemente. São eles que ficam se você não escolher.' }}</p>
      <p class="sticky top-0 z-10 mt-4 bg-base-200 py-3 font-medium" role="status">{{ ficam.length }} de {{ data.limite }} escolhidos<span v-if="cheio" class="font-normal text-base-content/70">. Para trocar, desmarque um.</span></p>
      <ul class="cartao divide-y divide-base-300">
        <li v-for="p in data.produtos" :key="p.id">
          <label class="flex items-center gap-4 p-4 has-disabled:opacity-60">
            <input v-model="ficam" type="checkbox" :value="p.id" :disabled="cheio && !ficam.includes(p.id)" class="checkbox checkbox-primary checkbox-sm">
            <img :src="urlImagem(p.foto, 400)" alt="" loading="lazy" class="aspect-4/5 w-14 rounded bg-base-300 object-cover">
            <span class="min-w-0 flex-1 break-words"><span class="font-medium">{{ p.nome }}</span><span class="block text-sm text-base-content/70">Publicado ou renovado em {{ formatarData(p.publicadoEm) }}</span></span>
          </label>
        </li>
      </ul>
      <button class="btn btn-primary mt-6" :disabled="ocupado || !ficam.length">Salvar escolha</button>
    </form>
  </div>
</template>
