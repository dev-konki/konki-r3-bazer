<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Moderação' })
const { acesso } = useAcesso()
const { avisar } = useAviso()
const { refresh: atualizarAvisos } = useAvisosDaLoja()
const api = useApi()
const loja = acesso.value!
const caminho = `/lojas/${loja.id}/moderacao`
const { data: casos, error, refresh } = await useFetch<CasoDaLoja[]>(`/api${caminho}`)

const situacao = (c: CasoDaLoja) => c.situacao === 'encerrado' ? decisoesModeracao[c.decisao!] : c.situacao === 'loja' ? `Responda até ${formatarData(c.prazo)}` : 'Em análise pela moderação'
const textos = ref<Record<string, string>>({})
const ocupado = ref(false)
async function responder(c: CasoDaLoja) {
  ocupado.value = true
  if (await api(`${caminho}/${c.id}/resposta`, { method: 'POST', body: { texto: textos.value[c.id] ?? '' } }) !== undefined) {
    avisar('Resposta enviada. A moderação vai analisar.')
    textos.value[c.id] = ''
  }
  await Promise.all([refresh(), atualizarAvisos()])
  ocupado.value = false
}
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Moderação</h1>
    <p class="mt-2 text-base-content/70">O que a equipe da plataforma pediu ou decidiu sobre a sua loja.</p>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <ul v-else-if="casos?.length" class="mt-6 space-y-4">
      <li v-for="c in casos" :key="c.id" class="cartao p-4 sm:p-5" :class="c.pode === 'responder' && 'border-l-4 border-l-error'">
        <p class="text-sm text-base-content/70">Caso nº {{ c.numero }}</p>
        <h2 class="text-lg break-words">{{ c.produto || 'Página da loja' }}</h2>
        <p>{{ motivosModeracao[c.motivo] }} · <strong>{{ situacao(c) }}</strong></p>
        <NuxtLink v-if="c.produtoId" :to="`/painel/${loja.slug}/produtos/${c.produtoId}`" class="flex min-h-11 w-fit items-center link link-primary">Abrir o produto</NuxtLink>
        <p v-else-if="c.alvo === 'produto'" class="mt-1 text-sm text-base-content/70">Este produto foi excluído.</p>
        <ol class="mt-2 divide-y divide-base-300 border-t border-base-300">
          <li v-for="(f, i) in c.conversas" :key="i" class="py-3">
            <p class="font-medium">{{ falasDaLoja[f.tipo] }}</p>
            <p v-if="f.texto" class="mt-1 break-words whitespace-pre-line">{{ f.texto }}</p>
            <p class="text-sm text-base-content/70">{{ formatarMomento(f.quando) }}</p>
          </li>
        </ol>
        <form v-if="c.pode" class="border-t border-base-300 pt-4" @submit.prevent="responder(c)">
          <label class="block font-medium">{{ c.pode === 'responder' ? 'O que foi corrigido, ou por que você discorda' : 'Não concorda? Explique o motivo' }}
            <textarea v-model="textos[c.id]" required maxlength="1000" rows="3" class="textarea w-full mt-1" />
          </label>
          <p v-if="c.pode === 'contestar'" class="mt-1 text-sm text-base-content/70">A decisão pode ser contestada uma vez.</p>
          <button class="btn btn-primary mt-3" :disabled="ocupado">{{ c.pode === 'responder' ? 'Responder' : 'Contestar' }}</button>
        </form>
      </li>
    </ul>
    <p v-else class="cartao mt-6 p-5 sm:p-8 text-base-content/70">Nada por aqui. Se a moderação pedir algo, a loja recebe um aviso.</p>
  </div>
</template>
