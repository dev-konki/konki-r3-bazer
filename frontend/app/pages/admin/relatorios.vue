<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Relatórios' })
const { dados, uso, temRecurso, loja } = useDados()
const meses = 8
const ano = new Date()
/** Total acumulado no fim de cada mês, a partir da idade dos cadastros. */
function crescimento(idades: number[]) {
  return Array.from({ length: meses }, (_, i) => {
    const atras = meses - 1 - i
    const nome = new Date(ano.getFullYear(), ano.getMonth() - atras, 1).toLocaleDateString('pt-BR', { month: 'short' }).replace('.', '')
    return { nome, valor: idades.filter(d => d >= atras * 30).length }
  })
}
const soma = (m: keyof Metricas) => dados.value.lojas.reduce((s, l) => s + l.metricas[m], 0)
const topo = <T extends { nome: string, valor: number }>(l: T[]) => l.filter(x => x.valor).sort((a, b) => b.valor - a.valor).slice(0, 5)
const lojas = (v: (l: Loja) => number) => topo(dados.value.lojas.map(l => ({ nome: l.nome, valor: v(l), para: `/admin/lojas?busca=${encodeURIComponent(l.nome)}` })))
</script>

<template>
  <div>
    <h1 class="text-3xl">Relatórios</h1>
    <p class="mt-1 text-nevoa">Números de exemplo, somados ao que você clicar no protótipo.</p>
    <Numeros
      class="mt-6" :itens="[
        { nome: 'Visitas às lojas', valor: soma('visitas') }, { nome: 'Cliques no WhatsApp', valor: soma('whatsapp') },
        { nome: 'Cliques em outros contatos', valor: soma('links') }, { nome: 'Compartilhamentos', valor: soma('compartilhamentos') },
      ]"
    />
    <div class="mt-6 grid gap-6 md:grid-cols-2">
      <GraficoColunas titulo="Lojas cadastradas, total por mês" medida="Lojas" :pontos="crescimento(dados.lojas.map(l => l.criadaHaDias))" />
      <GraficoColunas titulo="Produtos cadastrados, total por mês" medida="Produtos" :pontos="crescimento(dados.produtos.map(p => p.criadoHaDias))" />
      <ListaBarras titulo="Lojas mais acessadas" :itens="lojas(l => l.metricas.visitas)" />
      <ListaBarras titulo="Produtos mais acessados" :itens="topo(dados.produtos.map(p => ({ nome: `${p.nome}, ${loja(p.lojaId)?.nome}`, valor: p.metricas.visitas })))" />
      <ListaBarras titulo="Cliques em contatos por loja" :itens="lojas(l => l.metricas.whatsapp + l.metricas.links)" />
      <ListaBarras titulo="Armazenamento por loja" :itens="lojas(l => uso(l).armazenamento)" sufixo=" MB" />
      <ListaBarras titulo="Produtos publicados por plano" :itens="dados.planos.map(p => ({ nome: p.nome, valor: dados.lojas.filter(l => l.licenca.planoId === p.id).reduce((s, l) => s + uso(l).publicados, 0) }))" />
      <ListaBarras titulo="Lojas com cada funcionalidade" :itens="topo(dados.recursos.map(r => ({ nome: r.nome, valor: dados.lojas.filter(l => temRecurso(l, r.id)).length })))" />
    </div>
  </div>
</template>
