<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Minhas lojas' })
const { dados, uso, plano } = useDados()
const { avisosDaLoja, naoLidas } = useAcesso()
const empresa = computed(() => dados.value.empresas.find(e => e.id === 'e1'))
const lojas = computed(() => dados.value.lojas.filter(l => l.empresaId === empresa.value?.id))
</script>

<template>
  <div>
    <h1 class="text-3xl">Minhas lojas</h1>
    <p class="mt-1 text-nevoa">{{ empresa?.nome }}</p>
    <ul class="mt-6 space-y-4">
      <li v-for="l in lojas" :key="l.id" class="cartao p-5">
        <div class="flex flex-wrap items-center gap-4">
          <LojaMarca :loja="l" />
          <div class="min-w-0 flex-1">
            <h2 class="text-xl">{{ l.nome }}</h2>
            <p class="text-sm text-nevoa">{{ l.cidade }}, {{ l.uf }}</p>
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
    </ul>
  </div>
</template>
