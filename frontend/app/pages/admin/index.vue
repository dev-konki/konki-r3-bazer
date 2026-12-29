<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Administração' })
const [{ data: relatorio, error, refresh }, { data: faturas }, { data: pendencias }, { data: casos }] = await Promise.all([
  useFetch<RelatorioDaPlataforma>('/api/admin/relatorios', { query: { dias: 7 } }),
  useFetch<PaginaFaturas>('/api/admin/faturas', { query: { situacao: 'atrasadas' } }),
  useFetch<PendenciaDePagamento[]>('/api/admin/pagamentos/pendencias'),
  useContagensModeracao(() => true),
])
/** Só o que espera uma decisão. */
const tarefas = computed(() => [
  { quantos: pendencias.value?.length ?? 0, texto: ['pagamento online para decidir', 'pagamentos online para decidir'], para: '/admin/faturas' },
  { quantos: faturas.value?.resumo.atrasadas.quantas ?? 0, texto: ['fatura atrasada', 'faturas atrasadas'], para: '/admin/faturas?situacao=atrasadas' },
  { quantos: relatorio.value?.hoje.vencendo ?? 0, texto: ['licença vence em 30 dias, sem renovação', 'licenças vencem em 30 dias, sem renovação'], para: '/admin/licencas' },
  { quantos: casos.value.encaminhados, texto: ['caso encaminhado à administração', 'casos encaminhados à administração'], para: '/moderacao/encaminhados' },
  { quantos: casos.value.fila, texto: ['caso na fila da moderação', 'casos na fila da moderação'], para: '/moderacao/fila' },
  { quantos: casos.value.conferir, texto: ['produto para conferir', 'produtos para conferir'], para: '/moderacao/conferir' },
].filter(t => t.quantos))
const hoje = computed(() => {
  const h = relatorio.value!.hoje
  return [
    { nome: 'Lojas na vitrine', valor: h.lojasNaVitrine, detalhe: `de ${formatarNumero(h.lojas)}` }, { nome: 'Produtos na vitrine', valor: h.produtosNaVitrine },
    { nome: 'Clientes com conta', valor: h.clientes }, { nome: 'Receita por mês', valor: formatarPreco(h.receitaCentavos), detalhe: 'contratada' },
  ]
})
const atalhos = [
  { nome: 'Cadastrar loja', para: '/admin/lojas/nova', icone: 'mais' }, { nome: 'Faturas', para: '/admin/faturas', icone: 'fatura' },
  { nome: 'Campanhas', para: '/admin/campanhas', icone: 'campanha' }, { nome: 'Relatórios', para: '/admin/relatorios', icone: 'grafico' },
] as const
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Administração</h1>
    <section class="mt-6">
      <h2 class="text-lg">Para resolver</h2>
      <ul v-if="tarefas.length" class="cartao mt-3 divide-y divide-base-300">
        <li v-for="t in tarefas" :key="t.para">
          <NuxtLink :to="t.para" class="flex min-h-14 items-center gap-4 px-4 py-2 hover:bg-base-200">
            <span class="badge badge-warning min-w-9 font-semibold tabular-nums">{{ formatarNumero(t.quantos) }}</span>
            <span class="min-w-0 flex-1">{{ t.texto[t.quantos === 1 ? 0 : 1] }}</span>
            <Icone nome="seta" />
          </NuxtLink>
        </li>
      </ul>
      <p v-else class="cartao mt-3 p-5 text-base-content/70">Nada espera por você agora.</p>
    </section>
    <section class="mt-8">
      <h2 class="text-lg">Fazer agora</h2>
      <AtalhosPainel :itens="[...atalhos]" class="mt-3" />
    </section>
    <section class="mt-8">
      <h2 class="text-lg">Hoje</h2>
      <Alerta v-if="error" tipo="erro" role="alert" class="mt-3">Não deu para carregar os números. <button class="link min-h-11" @click="refresh()">Tentar de novo</button></Alerta>
      <Numeros v-else-if="relatorio" :itens="hoje" class="mt-3" />
    </section>
  </div>
</template>
