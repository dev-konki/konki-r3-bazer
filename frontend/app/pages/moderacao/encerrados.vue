<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Encerrados' })
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Encerrados</h1>
    <p class="mt-2 text-base-content/70">Todas as decisões, da mais nova à mais antiga. Ficam guardadas por 2 anos.</p>
    <ListaCasos lista="encerrados" vazio="Nenhum caso encerrado." />
  </div>
</template>
