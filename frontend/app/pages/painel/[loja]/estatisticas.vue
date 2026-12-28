<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Estatísticas' })
const { acesso, pode } = useAcesso()
const loja = acesso.value!
const periodos = [{ dias: 7, nome: '7 dias' }, { dias: 30, nome: '30 dias' }, { dias: 91, nome: '3 meses' }]
const dias = ref(30)
const { data, error, status, refresh } = await useFetch<EstatisticasDaLoja>(`/api/lojas/${loja.id}/estatisticas`, { query: { dias }, immediate: pode('relatorios.ver') })

const nomes: [keyof NumerosDaLoja, string][] = [
  ['visitasLoja', 'Visitas à página da loja'], ['visitasProdutos', 'Visitas aos produtos'], ['whatsapp', 'Toques no WhatsApp'],
  ['contatos', 'Toques em outros contatos'], ['compartilhamentos', 'Compartilhamentos'], ['cupons', 'Usos de cupons'],
]
const numeros = computed(() => data.value ? nomes.map(([n, nome]) => ({
  nome, valor: data.value!.agora[n], detalhe: data.value!.antes ? `antes: ${formatarNumero(data.value!.antes[n])}` : undefined,
})) : [])
/** Em 3 meses, uma coluna por semana. */
const porSemana = computed(() => (data.value?.porDia.length ?? 0) > 31)
const pontos = computed(() => {
  const { porDia, inicio } = data.value!
  const passo = porSemana.value ? 7 : 1
  return Array.from({ length: porDia.length / passo }, (_, i) => ({
    nome: formatarData(maisDias(inicio, i * passo)).slice(0, 5),
    valor: porDia.slice(i * passo, (i + 1) * passo).reduce((a, b) => a + b, 0),
  }))
})
const lista = (itens: ItemContado[]) => itens.map(i => ({ nome: i.nome, valor: i.quantos }))
</script>

<template>
  <div>
    <h1 class="text-3xl">Estatísticas</h1>
    <p class="mt-1 text-nevoa">Quantas vezes as páginas foram abertas e os contatos, tocados. A mesma pessoa pode contar mais de uma vez. Quem entrou como lojista não conta.</p>
    <div class="mt-5 flex flex-wrap gap-2" role="group" aria-label="Período">
      <button
        v-for="p in periodos" :key="p.dias" type="button" :aria-pressed="dias === p.dias"
        class="min-h-11 rounded border px-4" :class="dias === p.dias ? 'border-tinta bg-tinta text-white' : 'border-linha bg-white hover:border-tinta'" @click="dias = p.dias"
      >{{ p.nome }}</button>
    </div>
    <p v-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar as estatísticas. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <div v-else-if="data" :aria-busy="status === 'pending'" :class="status === 'pending' && 'opacity-60'">
      <p v-if="!data.desde" class="mt-6 rounded-md bg-etiqueta px-4 py-3">Ainda não há visitas contadas. A contagem começa quando alguém abrir a página da loja ou de um produto.</p>
      <p v-else-if="data.desde > data.inicio" class="mt-6 text-sm text-nevoa">As visitas são contadas desde {{ formatarData(data.desde) }}.</p>
      <p v-else-if="data.antes" class="mt-6 text-sm text-nevoa">"Antes" é o período de mesmo tamanho logo anterior.</p>
      <Numeros class="mt-3 sm:grid-cols-3!" :itens="numeros" />
      <GraficoColunas :titulo="porSemana ? 'Visitas por semana, à loja e aos produtos' : 'Visitas por dia, à loja e aos produtos'" medida="Visitas" :pontos="pontos" class="mt-6" />
      <div class="mt-6 grid gap-6 md:grid-cols-2">
        <ListaBarras titulo="Produtos mais vistos" :itens="lista(data.produtos.visita)" />
        <ListaBarras titulo="Mais toques no WhatsApp" :itens="lista(data.produtos.whatsapp)" />
        <ListaBarras titulo="Mais toques em outros contatos" :itens="lista(data.produtos.contato)" />
        <ListaBarras titulo="Mais compartilhados" :itens="lista(data.produtos.compartilhamento)" />
        <ListaBarras v-if="data.cupons.length" titulo="Cupons mais usados" :itens="lista(data.cupons)" />
      </div>
    </div>
  </div>
</template>
