<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Em andamento' })
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Em andamento</h1>
    <p class="mt-2 text-base-content/70">O que cada pessoa da equipe está tratando.</p>
    <ListaCasos lista="andamento" vazio="Nenhum caso em andamento." />
  </div>
</template>
