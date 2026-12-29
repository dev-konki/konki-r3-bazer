<script setup lang="ts">
useHead({ title: 'Lojas' })
const { data, error, refresh } = await useFetch<LojaNaLista[]>('/api/vitrine/lojas')
const f = reactive({ q: '', segmento: '', bairro: '' })
/** "Centro" e "centro" são um só. */
const unicos = (l: string[]) => [...new Map(l.filter(Boolean).map(x => [x.toLowerCase(), x])).values()].sort((a, b) => a.localeCompare(b, 'pt-BR'))
const segmentos = computed(() => unicos((data.value ?? []).map(l => l.segmento)))
const bairros = computed(() => unicos((data.value ?? []).map(l => l.bairro)))
const lojas = computed(() => (data.value ?? []).filter(l =>
  semAcento(l.nome).includes(semAcento(f.q.trim()))
  && (!f.segmento || l.segmento === f.segmento)
  && (!f.bairro || l.bairro.toLowerCase() === f.bairro.toLowerCase())))
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl">Lojas</h1>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-4">Não deu para carregar as lojas. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <p v-else-if="!data?.length" class="cartao mt-4 p-8">Ainda não há lojas na vitrine.</p>
    <template v-else>
      <div class="mt-4 grid gap-3 sm:grid-cols-3">
        <label class="text-sm font-medium">Nome <input v-model="f.q" type="search" class="input w-full mt-1"></label>
        <label v-if="segmentos.length" class="text-sm font-medium">Segmento
          <select v-model="f.segmento" class="select w-full mt-1"><option value="">Todos</option><option v-for="s in segmentos" :key="s">{{ s }}</option></select>
        </label>
        <label v-if="bairros.length" class="text-sm font-medium">Bairro
          <select v-model="f.bairro" class="select w-full mt-1"><option value="">Todos</option><option v-for="b in bairros" :key="b">{{ b }}</option></select>
        </label>
      </div>
      <p class="mt-4" aria-live="polite">{{ contar(lojas.length, 'loja', 'lojas') }}</p>
      <div v-if="lojas.length" class="mt-4 grid gap-4 md:grid-cols-2">
        <CartaoLoja v-for="l in lojas" :key="l.slug" :loja="l" />
      </div>
      <p v-else class="cartao mt-4 p-8">Nenhuma loja com esses filtros. Tente outro nome, segmento ou bairro.</p>
    </template>
  </div>
</template>
