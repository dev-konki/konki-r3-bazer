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
  semAcento(`${l.nome} ${l.empresa.nome} ${l.empresa.dono.nome} ${l.empresa.dono.email}`).includes(semAcento(busca.value.trim()))
  && (filtros[situacao.value]?.(l) ?? true)))
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-2xl sm:text-3xl">Lojas</h1>
      <NuxtLink to="/admin/lojas/nova" class="btn btn-primary">Cadastrar loja</NuxtLink>
    </div>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar as lojas. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <template v-else>
      <input v-model="busca" type="search" class="input mt-6 w-full" placeholder="Loja, empresa ou dono" aria-label="Buscar lojas">
      <Abas v-model="situacao" rotulo="Situação" :opcoes="{ '': 'Todas', 'vitrine': 'Na vitrine', 'licenca': 'Sem licença vigente', 'desativada': 'Desativadas', 'escondida': 'Escondidas pela loja', 'convite': 'Dono ainda não entrou' }" class="mt-3" />
      <ul v-if="achadas.length" class="cartao mt-4 divide-y divide-base-300">
        <li v-for="l in achadas" :key="l.id">
          <NuxtLink :to="`/admin/lojas/${l.id}`" class="flex min-h-16 items-center gap-4 px-4 py-3 hover:bg-base-200 sm:px-5">
            <span class="min-w-0 flex-1 sm:grid sm:grid-cols-2 sm:items-center sm:gap-6">
              <span class="block min-w-0"><span class="block font-medium break-words">{{ l.nome }}</span><span class="block text-sm break-words text-base-content/70">{{ l.empresa.nome }}</span></span>
              <span class="block text-sm max-sm:mt-1">
                <span class="flex items-center gap-2"><span class="status shrink-0" :class="l.naVitrine ? 'status-success' : 'status-error'" aria-hidden="true" /> <span :class="!l.naVitrine && 'font-semibold'">{{ situacaoLoja(l) }}</span></span>
                <span class="block text-base-content/70">{{ l.empresa.dono.nome }}{{ l.empresa.dono.convitePendente ? ', ainda não entrou' : '' }}</span>
              </span>
            </span>
            <Icone nome="seta" />
          </NuxtLink>
        </li>
      </ul>
      <p v-else class="cartao mt-4 p-5 sm:p-8 text-base-content/70">{{ lojas?.length ? 'Nenhuma loja com esses filtros.' : 'Nenhuma loja cadastrada ainda.' }}</p>
    </template>
  </div>
</template>
