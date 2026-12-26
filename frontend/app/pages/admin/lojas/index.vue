<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Lojas' })
const rota = useRoute()
const { dados, plano, empresa } = useDados()
const { mudarSituacao } = useAcoes()
const busca = ref('')
const situacao = ref(String(rota.query.situacao ?? ''))
const planoId = ref('')
const lojas = computed(() => dados.value.lojas.filter(l =>
  semAcento(`${l.nome} ${l.cidade} ${empresa(l.empresaId)?.nome} ${empresa(l.empresaId)?.dono}`).includes(semAcento(busca.value.trim()))
  && (!situacao.value || l.situacao === situacao.value) && (!planoId.value || l.licenca.planoId === planoId.value)))
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Lojas</h1>
      <NuxtLink to="/admin/lojas/nova" class="botao">Cadastrar loja</NuxtLink>
    </div>
    <div class="mt-6 grid gap-3 sm:grid-cols-[1fr_12rem_10rem]">
      <input v-model="busca" type="search" class="campo" placeholder="Loja, empresa, dono ou cidade" aria-label="Buscar lojas">
      <select v-model="situacao" class="campo" aria-label="Situação"><option value="">Todas as situações</option><option v-for="(n, s) in nomesSituacaoLoja" :key="s" :value="s">{{ n }}</option></select>
      <select v-model="planoId" class="campo" aria-label="Plano"><option value="">Todos os planos</option><option v-for="p in dados.planos" :key="p.id" :value="p.id">{{ p.nome }}</option></select>
    </div>
    <ul v-if="lojas.length" class="cartao mt-4 divide-y divide-linha">
      <li v-for="l in lojas" :key="l.id" class="flex flex-wrap items-center gap-x-6 gap-y-3 p-5">
        <LojaMarca :loja="l" />
        <div class="min-w-48 flex-1">
          <NuxtLink :to="`/admin/lojas/${l.id}`" class="font-medium underline underline-offset-4">{{ l.nome }}</NuxtLink>
          <p class="text-sm text-nevoa">{{ empresa(l.empresaId)?.nome }} · {{ l.cidade }}, {{ l.uf }}</p>
          <p class="text-sm" :class="l.situacao !== 'ativa' && 'font-medium text-alerta'">{{ nomesSituacaoLoja[l.situacao] }}</p>
        </div>
        <div class="text-sm"><p>Plano {{ plano(l.licenca.planoId)?.nome }}</p><SeloLicenca :licenca="l.licenca" class="mt-1" /></div>
        <div v-if="l.situacao === 'pendente'" class="flex gap-2">
          <button class="botao" @click="mudarSituacao(l, 'ativa')">Aprovar</button>
          <button class="botao-leve" @click="mudarSituacao(l, 'reprovada')">Reprovar</button>
        </div>
      </li>
    </ul>
    <p v-else class="cartao mt-4 p-8 text-nevoa">Nenhuma loja com esses filtros.</p>
  </div>
</template>
