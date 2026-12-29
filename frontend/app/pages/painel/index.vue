<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Minhas lojas' })
const { acessoA, secoesDe } = useAcesso()
const { data: lojas, error, refresh } = await useFetch<UsoDaLoja[]>('/api/eu/lojas')
const entrada = (slug: string) => secoesDe(slug)[0]?.itens[0]?.para
// Com uma loja só, não há o que escolher.
if (lojas.value?.length === 1) await navigateTo(entrada(lojas.value[0]!.slug), { replace: true })
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Minhas lojas</h1>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar as lojas. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <p v-else-if="!lojas?.length" class="cartao mt-6 p-5 sm:p-8 text-base-content/70">Você ainda não faz parte de nenhuma loja. Peça o acesso a quem é dono dela.</p>
    <ul v-else class="mt-6 space-y-4">
      <li v-for="l in lojas" :key="l.id" class="cartao p-4 sm:p-5">
        <div class="flex flex-wrap items-center justify-between gap-4">
          <LojaMarca :loja="{ nome: l.nome, cor: l.cor, logo: l.logo ? urlImagem(l.logo, 400) : undefined }" />
          <div class="min-w-0 flex-1">
            <h2 class="text-xl">{{ l.nome }}</h2>
            <p class="text-sm text-base-content/70">{{ acessoA(l.slug)?.cargo }}</p>
          </div>
          <NuxtLink v-if="entrada(l.slug)" :to="entrada(l.slug)" class="btn" :aria-label="`Abrir ${l.nome}`">Abrir loja</NuxtLink>
        </div>
        <LojaUso :loja="l" class="mt-5" />
        <p v-if="l.atual" class="mt-4 flex flex-wrap items-center gap-3 text-sm">Plano {{ l.atual.plano }} <SeloLicenca :licenca="{ ...l.atual, suspensa: false }" /></p>
      </li>
    </ul>
  </div>
</template>
