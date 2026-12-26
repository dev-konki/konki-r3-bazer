<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Estatísticas' })
const loja = useLojaDoPainel()
const { produtosDaLoja } = useDados()
const produtos = computed(() => produtosDaLoja(loja.id))
const soma = (m: keyof Metricas) => produtos.value.reduce((s, p) => s + p.metricas[m], 0)
const ranking = (m: keyof Metricas) => [...produtos.value].sort((a, b) => b.metricas[m] - a.metricas[m]).slice(0, 5)
  .filter(p => p.metricas[m]).map(p => ({ nome: p.nome, valor: p.metricas[m], para: `/painel/${loja.id}/produtos/${p.id}` }))
const cupons = computed(() => loja.cupons.filter(c => c.usos).map(c => ({ nome: c.codigo, valor: c.usos })).sort((a, b) => b.valor - a.valor).slice(0, 5))
const semanas = computed(() => [0.08, 0.1, 0.09, 0.12, 0.13, 0.14, 0.16, 0.18]
  .map((f, i) => ({ nome: `S${i + 1}`, valor: Math.round(loja.metricas.visitas * f) })))
</script>

<template>
  <div>
    <h1 class="text-3xl">Estatísticas</h1>
    <p class="mt-1 text-nevoa">Números de exemplo, somados ao que você clicar no protótipo.</p>
    <Numeros
      class="mt-6" :itens="[
        { nome: 'Visitas à loja', valor: loja.metricas.visitas }, { nome: 'Visitas aos produtos', valor: soma('visitas') },
        { nome: 'Cliques no WhatsApp', valor: loja.metricas.whatsapp }, { nome: 'Cliques em links', valor: loja.metricas.links },
      ]"
    />
    <GraficoColunas titulo="Visitas à loja nas últimas 8 semanas" medida="Visitas" :pontos="semanas" class="mt-6" />
    <div class="mt-6 grid gap-6 md:grid-cols-2">
      <ListaBarras titulo="Produtos mais vistos" :itens="ranking('visitas')" />
      <ListaBarras titulo="Mais cliques no WhatsApp" :itens="ranking('whatsapp')" />
      <ListaBarras titulo="Mais compartilhados" :itens="ranking('compartilhamentos')" />
      <ListaBarras titulo="Mais cliques em links" :itens="ranking('links')" />
      <ListaBarras v-if="cupons.length" titulo="Cupons mais usados" :itens="cupons" />
    </div>
  </div>
</template>
