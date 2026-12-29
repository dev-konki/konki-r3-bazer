<script setup lang="ts">
const descricao = 'As campanhas que estão no ar, com peças de várias lojas da cidade.'
useSeoMeta({ title: 'Campanhas', description: descricao, ogDescription: descricao })
const { data, error, refresh } = await useFetch<{ campanhas: FaixaPublica[] }>('/api/vitrine/campanhas')
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl">Campanhas</h1>
    <p class="mt-2 text-base-content/70">Peças de várias lojas, reunidas por um tempo.</p>
    <Alerta v-if="error" tipo="erro" role="alert" class="mt-6">Não deu para carregar as campanhas. <button class="link link-primary min-h-11" @click="refresh()">Tentar de novo</button></Alerta>
    <div v-else-if="data?.campanhas.length" class="mt-6 space-y-4">
      <FaixaCampanha v-for="c in data.campanhas" :key="c.slug" :campanha="c" :para="`/campanhas/${c.slug}`" />
    </div>
    <div v-else class="cartao mt-6 p-5 sm:p-8">
      <h2 class="text-xl">Nenhuma campanha no ar</h2>
      <p class="mt-1 text-base-content/70">Enquanto a próxima não chega, veja o que as lojas têm na vitrine.</p>
      <NuxtLink to="/buscar" class="btn btn-primary mt-5">Ver produtos</NuxtLink>
    </div>
  </div>
</template>
