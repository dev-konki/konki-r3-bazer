<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Relatórios' })
const dias = ref(30)
const { data, error, status, refresh } = await useFetch<RelatorioDaPlataforma>('/api/admin/relatorios', { query: { dias } })
const hoje = computed(() => {
  const h = data.value!.hoje
  return [
    { nome: 'Lojas cadastradas', valor: h.lojas, para: '/admin/lojas' }, { nome: 'Lojas na vitrine', valor: h.lojasNaVitrine },
    { nome: 'Produtos na vitrine', valor: h.produtosNaVitrine }, { nome: 'Clientes com conta', valor: h.clientes, para: '/admin/clientes' },
    { nome: 'Licenças a vencer em 30 dias, sem renovação', valor: h.vencendo, para: '/admin/licencas' }, { nome: 'Receita contratada por mês', valor: formatarPreco(h.receitaCentavos) },
  ]
})
const nomeDoMes = new Intl.DateTimeFormat('pt-BR', { month: 'short', timeZone: 'UTC' })
const meses = (qual: 'lojas' | 'produtos' | 'clientes') => data.value!.meses.map(m => ({
  nome: `${nomeDoMes.format(new Date(`${m.mes}-01T00:00:00Z`)).replace('.', '')}/${m.mes.slice(2, 4)}`, valor: m[qual],
}))
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Relatórios</h1>
    <template v-if="data">
      <h2 class="mt-6 text-xl">Hoje</h2>
      <Numeros class="mt-3 sm:grid-cols-3!" :itens="hoje" />
      <p class="mt-2 text-sm text-base-content/70">A receita soma o preço contratado das licenças em vigor, dividido por mês. O que já foi recebido está em <NuxtLink to="/admin/faturas" class="link link-primary">Faturas</NuxtLink>.</p>
      <ListaBarras titulo="Lojas por plano" :itens="contados(data.planos)" class="mt-6" />
    </template>
    <h2 class="mt-10 text-xl">Acessos</h2>
    <p class="mt-1 text-base-content/70">De todas as lojas. A mesma pessoa pode contar mais de uma vez. Lojistas e administradores não contam.</p>
    <AcessosNoPeriodo
      v-model:dias="dias" todas :dados="data" :erro="!!error" :carregando="status === 'pending'"
      vazio="Ainda não há visitas contadas. A contagem começa quando alguém abrir a página de uma loja ou de um produto." @tentar="refresh()"
    >
      <template v-if="data">
        <ListaBarras titulo="Lojas mais visitadas, com os produtos" :itens="contados(data.visitadas)" />
        <ListaBarras titulo="Lojas com mais toques em contatos" :itens="contados(data.contatadas)" />
        <ListaBarras titulo="Produtos mais vistos" :itens="contados(data.produtos)" />
        <ListaBarras titulo="Cupons da plataforma mais usados" :itens="contados(data.cupons)" />
      </template>
    </AcessosNoPeriodo>
    <template v-if="data">
      <h2 class="mt-10 text-xl">Crescimento em 12 meses</h2>
      <p class="mt-1 text-base-content/70">Total no fim de cada mês. O que já foi excluído não aparece, nem nos meses em que existia.</p>
      <div class="mt-4 grid gap-6 md:grid-cols-2">
        <GraficoColunas titulo="Lojas cadastradas" medida="Lojas" :pontos="meses('lojas')" />
        <GraficoColunas titulo="Produtos cadastrados" medida="Produtos" :pontos="meses('produtos')" />
        <GraficoColunas titulo="Clientes com conta" medida="Clientes" :pontos="meses('clientes')" />
      </div>
    </template>
  </div>
</template>
