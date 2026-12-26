<script setup lang="ts">
useHead({ title: 'Termos de uso' })
const { dados } = useDados()
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl">Termos de uso</h1>
    <p class="mt-4 max-w-prose whitespace-pre-line">{{ dados.configuracoes.termos }}</p>
  </div>
</template>
