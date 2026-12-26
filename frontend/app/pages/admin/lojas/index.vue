<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Lojas' })
const { data: lojas, error, refresh } = await useFetch<LojaGerida[]>('/api/admin/lojas')
const busca = ref(String(useRoute().query.busca ?? ''))
const situacao = ref('')
const filtros: Record<string, (l: LojaGerida) => boolean> = {
  vitrine: l => l.naVitrine,
  licenca: l => !l.licenciada,
  desativada: l => !l.ativa,
  escondida: l => !l.exibir,
  convite: l => l.empresa.dono.convitePendente,
}
const achadas = computed(() => (lojas.value ?? []).filter(l =>
  semAcento(`${l.nome} ${l.cidade} ${l.empresa.nome} ${l.empresa.dono.nome} ${l.empresa.dono.email}`).includes(semAcento(busca.value.trim()))
  && (filtros[situacao.value]?.(l) ?? true)))
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Lojas</h1>
      <NuxtLink to="/admin/lojas/nova" class="botao">Cadastrar loja</NuxtLink>
    </div>
    <p v-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar as lojas. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-else>
      <div class="mt-6 grid gap-3 sm:grid-cols-[1fr_16rem]">
        <input v-model="busca" type="search" class="campo" placeholder="Loja, empresa, dono ou cidade" aria-label="Buscar lojas">
        <select v-model="situacao" class="campo" aria-label="Situação">
          <option value="">Todas as situações</option>
          <option value="vitrine">Na vitrine</option>
          <option value="licenca">Sem licença vigente</option>
          <option value="desativada">Desativadas</option>
          <option value="escondida">Escondidas pela loja</option>
          <option value="convite">Dono ainda não entrou</option>
        </select>
      </div>
      <ul v-if="achadas.length" class="cartao mt-4 divide-y divide-linha">
        <li v-for="l in achadas" :key="l.id" class="flex flex-wrap items-center justify-between gap-x-6 gap-y-1 p-5">
          <div class="min-w-48 flex-1">
            <NuxtLink :to="`/admin/lojas/${l.id}`" class="font-medium underline underline-offset-4">{{ l.nome }}</NuxtLink>
            <p class="text-sm text-nevoa">{{ l.empresa.nome }} · {{ l.cidade }}, {{ l.uf }}</p>
          </div>
          <div class="text-sm">
            <p :class="!l.naVitrine && 'font-medium text-alerta'">{{ situacaoLoja(l) }}</p>
            <p class="text-nevoa">{{ l.empresa.dono.nome }}{{ l.empresa.dono.convitePendente ? ', ainda não entrou' : '' }}</p>
          </div>
        </li>
      </ul>
      <p v-else class="cartao mt-4 p-8 text-nevoa">{{ lojas?.length ? 'Nenhuma loja com esses filtros.' : 'Nenhuma loja cadastrada ainda.' }}</p>
    </template>
  </div>
</template>
