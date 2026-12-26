<script setup lang="ts">
useHead({ title: 'Política de privacidade' })
const { dados } = useDados()
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl">Política de privacidade</h1>
    <p class="mt-4 max-w-prose whitespace-pre-line">{{ dados.configuracoes.privacidade }}</p>
  </div>
</template>
