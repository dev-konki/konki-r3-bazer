<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Minhas lojas' })
const { uso, plano } = useDados()
const { eu, avisosDaLoja, naoLidas, minhasLojas, acessoA } = useAcesso()
/** Já cadastradas, mas sem par nas lojas fictícias que as telas do painel ainda usam. */
const semPainel = computed(() => eu.value?.lojas.filter(l => !minhasLojas.value.some(m => m.slug === l.slug)) ?? [])
</script>

<template>
  <div>
    <h1 class="text-3xl">Minhas lojas</h1>
    <p v-if="!eu?.lojas.length" class="cartao mt-6 p-8 text-nevoa">Você ainda não faz parte de nenhuma loja. Peça o acesso a quem é dono dela.</p>
    <ul class="mt-6 space-y-4">
      <li v-for="l in minhasLojas" :key="l.id" class="cartao p-5">
        <div class="flex flex-wrap items-center gap-4">
          <LojaMarca :loja="l" />
          <div class="min-w-0 flex-1">
            <h2 class="text-xl">{{ l.nome }}</h2>
            <p class="text-sm text-nevoa">{{ l.cidade }}, {{ l.uf }} · {{ acessoA(l.id)?.cargo }}</p>
          </div>
          <NuxtLink v-if="avisosDaLoja(l).length + naoLidas(l.id)" :to="`/painel/${l.id}/avisos`" class="flex min-h-11 items-center underline underline-offset-4">{{ contar(avisosDaLoja(l).length + naoLidas(l.id), 'aviso', 'avisos') }}</NuxtLink>
          <NuxtLink :to="`/painel/${l.id}/produtos`" class="botao-leve">Abrir loja</NuxtLink>
        </div>
        <div class="mt-5 grid gap-5 sm:grid-cols-2">
          <MedidorUso rotulo="Produtos publicados" :usado="uso(l).publicados" :limite="uso(l).limiteProdutos" />
          <MedidorUso rotulo="Usuários da equipe" :usado="uso(l).usuarios" :limite="uso(l).limiteUsuarios" />
        </div>
        <p class="mt-4 flex flex-wrap items-center gap-3 text-sm">Plano {{ plano(l.licenca.planoId)?.nome }} <SeloLicenca :licenca="l.licenca" /></p>
      </li>
      <li v-for="l in semPainel" :key="l.id" class="cartao p-5">
        <h2 class="text-xl">{{ l.nome }}</h2>
        <p class="text-sm text-nevoa">{{ l.cargo }}</p>
        <p class="mt-3">A loja está cadastrada. O painel dela ainda está sendo preparado.</p>
      </li>
    </ul>
  </div>
</template>
