<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Início' })
const { eu, acesso, pode } = useAcesso()
const loja = acesso.value!
const base = `/painel/${loja.slug}`
const [{ data: avisos }, { data: lojas, error, refresh }, { data: numeros }] = await Promise.all([
  useAvisosDaLoja(),
  useFetch<UsoDaLoja[]>('/api/eu/lojas'),
  useFetch<EstatisticasDaLoja>(`/api/lojas/${loja.id}/estatisticas`, { query: { dias: 7 }, immediate: pode('relatorios.ver') }),
])
const uso = computed(() => lojas.value?.find(l => l.id === loja.id))
const primeiroNome = computed(() => eu.value?.nome.split(' ')[0])
const semana = computed(() => {
  const n = numeros.value?.agora
  return n ? [{ nome: 'Visitas à loja', valor: n.visitasLoja }, { nome: 'Visitas aos produtos', valor: n.visitasProdutos }, { nome: 'Toques no WhatsApp', valor: n.whatsapp }, { nome: 'Outros contatos', valor: n.contatos }] : []
})
const atalhos = ([
  { nome: 'Cadastrar produto', para: `${base}/produtos/novo`, icone: 'mais', permissao: 'produtos.editar' },
  { nome: 'Criar promoção', para: `${base}/promocoes`, icone: 'porcento', permissao: 'descontos.gerenciar' },
  { nome: 'Montar coleção', para: `${base}/colecoes`, icone: 'grade', permissao: 'produtos.editar' },
  { nome: 'Editar a loja', para: `${base}/dados`, icone: 'loja', permissao: 'loja.editar' },
] as const).filter(a => pode(a.permissao))
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div class="min-w-0">
        <h1 class="text-2xl sm:text-3xl">Olá, {{ primeiroNome }}</h1>
        <p v-if="uso" class="mt-1 flex items-center gap-2 text-sm"><span class="status" :class="uso.naVitrine ? 'status-success' : 'status-error'" aria-hidden="true" /> {{ uso.naVitrine ? 'A loja está no ar' : 'A loja não aparece para os clientes' }}</p>
      </div>
      <a v-if="uso?.naVitrine" :href="`/lojas/${loja.slug}`" target="_blank" rel="noopener" class="btn">Ver a loja</a>
    </div>

    <section v-if="avisos.length" class="mt-6">
      <div class="flex items-baseline justify-between gap-4">
        <h2 class="text-lg">Pede a sua atenção</h2>
        <NuxtLink v-if="avisos.length > 3" :to="`${base}/avisos`" class="link flex min-h-11 items-center text-sm">Ver os {{ avisos.length }}</NuxtLink>
      </div>
      <ListaAvisos :avisos="avisos.slice(0, 3)" :loja="loja.slug" class="mt-3" />
    </section>

    <section v-if="atalhos.length" class="mt-8">
      <h2 class="text-lg">Fazer agora</h2>
      <AtalhosPainel :itens="atalhos" class="mt-3" />
    </section>

    <section v-if="semana.length" class="mt-8">
      <div class="flex items-baseline justify-between gap-4">
        <h2 class="text-lg">Últimos 7 dias</h2>
        <NuxtLink :to="`${base}/estatisticas`" class="link flex min-h-11 items-center text-sm">Ver estatísticas</NuxtLink>
      </div>
      <Numeros :itens="semana" class="mt-3" />
    </section>

    <section class="mt-8">
      <h2 class="text-lg">Uso do plano</h2>
      <Alerta v-if="error" tipo="erro" role="alert" class="mt-3">Não deu para carregar o uso. <button class="link min-h-11" @click="refresh()">Tentar de novo</button></Alerta>
      <div v-else-if="uso" class="cartao mt-3 p-4 sm:p-5">
        <p v-if="uso.atual" class="mb-4 flex flex-wrap items-center gap-3">Plano {{ uso.atual.plano }} <SeloLicenca :licenca="{ ...uso.atual, suspensa: false }" /></p>
        <LojaUso :loja="uso" />
      </div>
    </section>
  </div>
</template>
