<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Resumo' })
const { dados, lojasVisiveis, uso } = useDados()
const { notificacoesDe } = useAcesso()
const pendentes = computed(() => dados.value.lojas.filter(l => l.situacao === 'pendente'))
const vencendo = computed(() => dados.value.lojas.filter(l => l.situacao === 'ativa' && l.licenca.diasRestantes <= 30).sort((a, b) => a.licenca.diasRestantes - b.licenca.diasRestantes))
const porPlano = computed(() => dados.value.planos.map(p => ({ nome: p.nome, valor: dados.value.lojas.filter(l => l.licenca.planoId === p.id).length, para: '/admin/licencas' })))
const cheias = computed(() => dados.value.lojas.map(l => ({ nome: l.nome, valor: Math.round(uso(l).publicados / Math.max(1, uso(l).limiteProdutos) * 100), para: `/admin/lojas/${l.id}` })).sort((a, b) => b.valor - a.valor))
const novas = computed(() => notificacoesDe('admin').filter(n => !n.lida))
</script>

<template>
  <div>
    <h1 class="text-3xl">Resumo</h1>
    <Numeros
      class="mt-6" :itens="[
        { nome: 'Lojas cadastradas', valor: dados.lojas.length, para: '/admin/lojas' }, { nome: 'Lojas na vitrine', valor: lojasVisiveis.length },
        { nome: 'Aguardando aprovação', valor: pendentes.length, para: '/admin/lojas?situacao=pendente' }, { nome: 'Produtos', valor: dados.produtos.length, para: '/admin/produtos' },
        { nome: 'Consumidores', valor: dados.consumidores.length, para: '/admin/usuarios' }, { nome: 'Denúncias abertas', valor: dados.denuncias.filter(d => d.situacao === 'aberta').length, para: '/admin/moderacao' },
        { nome: 'Atendimentos abertos', valor: dados.chamados.filter(c => c.situacao === 'aberto').length, para: '/admin/suporte' }, { nome: 'Licenças a vencer em 30 dias', valor: vencendo.length, para: '/admin/licencas' },
      ]"
    />
    <section v-if="novas.length" class="mt-8">
      <h2 class="text-xl">Avisos</h2>
      <ul class="cartao mt-3 divide-y divide-linha">
        <li v-for="n in novas" :key="n.id" class="flex items-center justify-between gap-4 px-5 py-3">
          <div><p class="font-medium">{{ n.titulo }}</p><p class="text-sm text-nevoa">{{ n.texto }} {{ n.quando }}</p></div>
          <button class="min-h-11 shrink-0 text-sm text-anil underline underline-offset-4" @click="n.lida = true">Marcar como lido</button>
        </li>
      </ul>
    </section>
    <div class="mt-6 grid gap-6 md:grid-cols-2">
      <ListaBarras titulo="Lojas por plano" :itens="porPlano" />
      <ListaBarras titulo="Uso do limite de produtos" :itens="cheias" sufixo="%" />
    </div>
  </div>
</template>
