<script setup lang="ts">
useHead({ title: 'Lojas' })
const { lojasVisiveis } = useDados()
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl">Lojas</h1>
    <div class="mt-6 grid gap-4 md:grid-cols-2">
      <LojaCartao v-for="l in lojasVisiveis" :key="l.id" :loja="l" />
    </div>
  </div>
</template>
